package identity

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"

	"github.com/GGermanBoldyrev/go-kino/internal/audit"
	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/pkg/randutil"
)

const codeLen = 6

type RegistrationConfig struct {
	CodeTTL        time.Duration
	ResendCooldown time.Duration
}

type RegistrationService struct {
	users    userReader
	writer   userWriter
	codes    verificationRepo
	outbox   outboxEnqueuer
	recorder audit.Recorder
	cfg      RegistrationConfig
}

func NewRegistrationService(
	users userReader,
	writer userWriter,
	codes verificationRepo,
	outbox outboxEnqueuer,
	recorder audit.Recorder,
	cfg RegistrationConfig,
) *RegistrationService {
	return &RegistrationService{
		users: users, writer: writer, codes: codes, outbox: outbox, recorder: recorder, cfg: cfg,
	}
}

func (s *RegistrationService) Register(ctx context.Context, in RegisterInput) (*VerificationStatus, error) {
	contact := domain.NormalizeContact(in.Contact)

	existing, err := s.users.GetByIdentifier(ctx, contact.Value)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	if existing != nil {
		if existing.IsVerified() {
			return nil, domain.Conflict("account_taken", "this email or phone is already registered")
		}
		return s.sendCode(ctx, contact)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("registration: hash password: %w", err)
	}

	create := CreateUserInput{
		PasswordHash:  string(hash),
		DataPolicy:    in.DataPolicy,
		Notifications: in.Notifications,
	}
	switch contact.Channel {
	case domain.ChannelEmail:
		create.Email = contact.Value
	case domain.ChannelPhone:
		create.Phone = contact.Value
	}

	user, err := s.writer.Create(ctx, create)
	if err != nil {
		return nil, err
	}
	s.recordUserCreated(ctx, user)

	return s.sendCode(ctx, contact)
}

func (s *RegistrationService) recordUserCreated(ctx context.Context, u *domain.User) {
	snapshot := map[string]any{
		"email":         u.Email,
		"phone":         u.Phone,
		"data_policy":   u.DataPolicyAcceptedAt != nil,
		"notifications": u.NotificationsOptInAt != nil,
	}
	if err := s.recorder.Record(ctx, audit.Entry{
		Entity:   "user",
		EntityID: u.ID,
		Event:    audit.EventCreated,
		Changes:  audit.Diff(nil, snapshot),
	}); err != nil {
		log.Warn().Err(err).Str("user_id", u.ID).Msg("registration: audit record failed")
	}
}

func (s *RegistrationService) VerifyCode(ctx context.Context, in VerifyInput) error {
	contact := domain.NormalizeContact(in.Contact)

	vc, err := s.codes.GetByDestination(ctx, contact.Value)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}

	if vc.IsExpired() {
		if err := s.codes.Delete(ctx, vc.ID); err != nil {
			log.Warn().Err(err).Msg("registration: failed to delete expired code")
		}
		return domain.Gone("code_expired", "code has expired, please request a new one")
	}

	if vc.IsBlocked() {
		return domain.RateLimited("code_blocked", "too many incorrect attempts, request a new code")
	}

	if subtle.ConstantTimeCompare([]byte(vc.Code), []byte(in.Code)) != 1 {
		if err := s.codes.IncrAttempts(ctx, vc.ID); err != nil {
			log.Error().Err(err).Msg("registration: failed to increment code attempts")
		}
		return domain.Invalid("code", "invalid code")
	}

	if err := s.writer.SetVerified(ctx, contact.Value); err != nil {
		return err
	}

	if err := s.codes.Delete(ctx, vc.ID); err != nil {
		log.Warn().Err(err).Msg("registration: failed to delete used code")
	}
	return nil
}

func (s *RegistrationService) ResendCode(ctx context.Context, c domain.Contact) (*VerificationStatus, error) {
	contact := domain.NormalizeContact(c)

	user, err := s.users.GetByIdentifier(ctx, contact.Value)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	if user != nil && !user.IsVerified() {
		status, sendErr := s.sendCode(ctx, contact)
		switch {
		case sendErr == nil:
			return status, nil
		case isRateLimited(sendErr):
		default:
			return nil, sendErr
		}
	}

	return s.syntheticStatus(), nil
}

func (s *RegistrationService) syntheticStatus() *VerificationStatus {
	now := time.Now()
	return &VerificationStatus{ResendAfter: now.Add(s.cfg.ResendCooldown), ExpiresAt: now.Add(s.cfg.CodeTTL)}
}

func isRateLimited(err error) bool {
	var de *domain.Error
	return errors.As(err, &de) && de.Kind == domain.KindRateLimited
}

func (s *RegistrationService) sendCode(ctx context.Context, contact domain.Contact) (*VerificationStatus, error) {
	code, err := randutil.NewRandomCode(codeLen)
	if err != nil {
		return nil, fmt.Errorf("registration: generate code: %w", err)
	}

	now := time.Now()
	expiresAt := now.Add(s.cfg.CodeTTL)
	resendAfter := now.Add(s.cfg.ResendCooldown)

	issued, err := s.codes.Upsert(ctx, contact.Value, code, expiresAt, resendAfter)
	if err != nil {
		return nil, err
	}
	if !issued {
		return nil, domain.RateLimited("resend_cooldown", "please wait before requesting a new code")
	}

	if err := s.outbox.Enqueue(ctx, contact, code); err != nil {
		return nil, err
	}

	return &VerificationStatus{ResendAfter: resendAfter, ExpiresAt: expiresAt}, nil
}
