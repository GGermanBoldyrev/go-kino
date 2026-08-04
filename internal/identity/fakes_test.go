package identity

import (
	"context"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/config"
	"github.com/GGermanBoldyrev/go-kino/internal/audit"
	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

var (
	_ userReader          = (*fakeUserStore)(nil)
	_ userWriter          = (*fakeUserStore)(nil)
	_ verificationRepo    = (*fakeVerificationRepo)(nil)
	_ refreshSessionRepo  = (*fakeRefreshRepo)(nil)
	_ outboxEnqueuer      = (*fakeOutbox)(nil)
	_ audit.Recorder      = (*fakeRecorder)(nil)
	_ codeSender          = (*fakeSender)(nil)
	_ authService         = (*fakeAuthService)(nil)
	_ registrationService = (*fakeRegistrationService)(nil)
	_ userService         = (*fakeUserService)(nil)
)

type fakeUserStore struct {
	byIdentifier map[string]*domain.User
	byID         map[string]*domain.User

	lookupErr      error
	createErr      error
	setVerifiedErr error

	created     []CreateUserInput
	setVerified []string
}

func newUserStore() *fakeUserStore {
	return &fakeUserStore{byIdentifier: map[string]*domain.User{}, byID: map[string]*domain.User{}}
}

func (s *fakeUserStore) seed(u *domain.User) *fakeUserStore {
	if u.Email != "" {
		s.byIdentifier[u.Email] = u
	}
	if u.Phone != "" {
		s.byIdentifier[u.Phone] = u
	}
	s.byID[u.ID] = u
	return s
}

func (s *fakeUserStore) GetByIdentifier(_ context.Context, value string) (*domain.User, error) {
	if s.lookupErr != nil {
		return nil, s.lookupErr
	}
	if u, ok := s.byIdentifier[value]; ok {
		return u, nil
	}
	return nil, domain.ErrNotFound
}

func (s *fakeUserStore) GetByID(_ context.Context, id string) (*domain.User, error) {
	if s.lookupErr != nil {
		return nil, s.lookupErr
	}
	if u, ok := s.byID[id]; ok {
		return u, nil
	}
	return nil, domain.ErrNotFound
}

func (s *fakeUserStore) Create(_ context.Context, in CreateUserInput) (*domain.User, error) {
	s.created = append(s.created, in)
	if s.createErr != nil {
		return nil, s.createErr
	}
	u := &domain.User{
		ID: in.Email + in.Phone + "-id", Email: in.Email, Phone: in.Phone,
		PasswordHash: in.PasswordHash,
	}
	if in.DataPolicy {
		u.DataPolicyAcceptedAt = nowPtr()
	}
	if in.Notifications {
		u.NotificationsOptInAt = nowPtr()
	}
	s.seed(u)
	return u, nil
}

func (s *fakeUserStore) SetVerified(_ context.Context, value string) error {
	s.setVerified = append(s.setVerified, value)
	if s.setVerifiedErr != nil {
		return s.setVerifiedErr
	}
	if u, ok := s.byIdentifier[value]; ok {
		u.VerifiedAt = nowPtr()
	}
	return nil
}

type fakeVerificationRepo struct {
	code      *domain.VerificationCode
	getErr    error
	upsertOK  bool
	upsertErr error
	incrErr   error
	deleteErr error

	upsertCalls, incrCalls, deleteCalls int
}

func (r *fakeVerificationRepo) Upsert(_ context.Context, _, _ string, _, _ time.Time) (bool, error) {
	r.upsertCalls++
	if r.upsertErr != nil {
		return false, r.upsertErr
	}
	return r.upsertOK, nil
}

func (r *fakeVerificationRepo) GetByDestination(_ context.Context, _ string) (*domain.VerificationCode, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	if r.code == nil {
		return nil, domain.ErrNotFound
	}
	return r.code, nil
}

func (r *fakeVerificationRepo) IncrAttempts(_ context.Context, _ string) error {
	r.incrCalls++
	return r.incrErr
}

func (r *fakeVerificationRepo) Delete(_ context.Context, _ string) error {
	r.deleteCalls++
	return r.deleteErr
}

type fakeRefreshRepo struct {
	createErr error
	created   []RefreshSession

	rotateUserID string
	rotateOK     bool
	rotateErr    error
	gotOldHash   []byte
	gotNewHash   []byte

	revokeErr error
	revoked   [][]byte
}

func (r *fakeRefreshRepo) Create(_ context.Context, s RefreshSession) error {
	r.created = append(r.created, s)
	return r.createErr
}

func (r *fakeRefreshRepo) Rotate(
	_ context.Context, oldHash, newHash []byte, _ time.Time, _ time.Duration,
) (RotateResult, error) {
	r.gotOldHash, r.gotNewHash = oldHash, newHash
	if r.rotateErr != nil {
		return RotateResult{}, r.rotateErr
	}
	return RotateResult{UserID: r.rotateUserID, OK: r.rotateOK}, nil
}

func (r *fakeRefreshRepo) Revoke(_ context.Context, tokenHash []byte) error {
	r.revoked = append(r.revoked, tokenHash)
	return r.revokeErr
}

type fakeRecorder struct {
	entries []audit.Entry
	err     error
}

func (r *fakeRecorder) Record(_ context.Context, e audit.Entry) error {
	r.entries = append(r.entries, e)
	return r.err
}

type fakeSender struct {
	sentTo      string
	sentChannel domain.Channel
	sentCode    string
	err         error
	calls       int
}

func (s *fakeSender) Send(_ context.Context, c domain.Contact, code string) error {
	s.calls++
	s.sentTo, s.sentChannel, s.sentCode = c.Value, c.Channel, code
	return s.err
}

type fakeOutbox struct {
	enqueuedTo      string
	enqueuedChannel domain.Channel
	enqueuedCode    string
	err             error
	calls           int
}

func (o *fakeOutbox) Enqueue(_ context.Context, c domain.Contact, code string) error {
	o.calls++
	o.enqueuedTo, o.enqueuedChannel, o.enqueuedCode = c.Value, c.Channel, code
	return o.err
}

type fakeAuthService struct {
	pair       *TokenPair
	loginErr   error
	refreshErr error
	logoutErr  error

	gotLogin      LoginInput
	gotClientType ClientType
	gotRefresh    string
	gotLogout     string
}

func (s *fakeAuthService) Login(_ context.Context, in LoginInput, ct ClientType) (*TokenPair, error) {
	s.gotLogin, s.gotClientType = in, ct
	if s.loginErr != nil {
		return nil, s.loginErr
	}
	return s.pair, nil
}

func (s *fakeAuthService) Refresh(_ context.Context, refreshToken string) (*TokenPair, error) {
	s.gotRefresh = refreshToken
	if s.refreshErr != nil {
		return nil, s.refreshErr
	}
	return s.pair, nil
}

func (s *fakeAuthService) Logout(_ context.Context, refreshToken string) error {
	s.gotLogout = refreshToken
	return s.logoutErr
}

type fakeRegistrationService struct {
	status      *VerificationStatus
	registerErr error
	verifyErr   error
	resendErr   error

	gotRegister RegisterInput
	gotVerify   VerifyInput
	gotResend   domain.Contact
}

func (s *fakeRegistrationService) Register(_ context.Context, in RegisterInput) (*VerificationStatus, error) {
	s.gotRegister = in
	if s.registerErr != nil {
		return nil, s.registerErr
	}
	return s.status, nil
}

func (s *fakeRegistrationService) VerifyCode(_ context.Context, in VerifyInput) error {
	s.gotVerify = in
	return s.verifyErr
}

func (s *fakeRegistrationService) ResendCode(_ context.Context, c domain.Contact) (*VerificationStatus, error) {
	s.gotResend = c
	if s.resendErr != nil {
		return nil, s.resendErr
	}
	return s.status, nil
}

type fakeUserService struct {
	user  *domain.User
	err   error
	gotID string
}

func (s *fakeUserService) GetByID(_ context.Context, id string) (*domain.User, error) {
	s.gotID = id
	if s.err != nil {
		return nil, s.err
	}
	return s.user, nil
}

func newTokens(t *testing.T) *token.Manager {
	t.Helper()

	m, err := token.NewManager(token.Config{AccessSecret: "access-secret"})
	if err != nil {
		t.Fatalf("token.NewManager: %v", err)
	}
	return m
}

func devApp() config.App  { return config.App{Env: config.EnvDev, RefreshTTL: time.Hour} }
func prodApp() config.App { return config.App{Env: config.EnvProd, RefreshTTL: time.Hour} }

func emailContact(v string) domain.Contact {
	return domain.Contact{Channel: domain.ChannelEmail, Value: v}
}

func phoneContact(v string) domain.Contact {
	return domain.Contact{Channel: domain.ChannelPhone, Value: v}
}

func nowPtr() *time.Time {
	n := time.Now()
	return &n
}
