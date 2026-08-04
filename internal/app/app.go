package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"github.com/GGermanBoldyrev/go-kino/config"
	"github.com/GGermanBoldyrev/go-kino/internal/apidocs"
	"github.com/GGermanBoldyrev/go-kino/internal/audit"
	"github.com/GGermanBoldyrev/go-kino/internal/health"
	"github.com/GGermanBoldyrev/go-kino/internal/identity"
	"github.com/GGermanBoldyrev/go-kino/internal/middleware"
	"github.com/GGermanBoldyrev/go-kino/internal/router"
	"github.com/GGermanBoldyrev/go-kino/internal/template"
	"github.com/GGermanBoldyrev/go-kino/pkg/cache/redis"
	"github.com/GGermanBoldyrev/go-kino/pkg/database/postgres"
	"github.com/GGermanBoldyrev/go-kino/pkg/mailer"
	"github.com/GGermanBoldyrev/go-kino/pkg/ratelimit"
	"github.com/GGermanBoldyrev/go-kino/pkg/server"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

type namedCleanup struct {
	name string
	fn   func(context.Context) error
}

type App struct {
	server    *server.Server
	cleanups  []namedCleanup
	runCancel context.CancelFunc
	tasks     sync.WaitGroup
}

func (a *App) pushCleanup(name string, fn func(context.Context) error) {
	a.cleanups = append(a.cleanups, namedCleanup{name: name, fn: fn})
}

func (a *App) startTask(ctx context.Context, fn func(context.Context)) {
	a.tasks.Go(func() { fn(ctx) })
}

func New(initCtx context.Context, cfg *config.Config) (*App, error) {
	runCtx, runCancel := context.WithCancel(context.Background())
	a := &App{runCancel: runCancel}

	pg, err := postgres.New(initCtx, cfg.Postgres)
	if err != nil {
		return nil, a.rollback(fmt.Errorf("connect postgres: %w", err))
	}
	a.pushCleanup("postgres", pg.Close)

	rdb, err := redis.New(initCtx, cfg.Redis)
	if err != nil {
		return nil, a.rollback(fmt.Errorf("connect redis: %w", err))
	}
	a.pushCleanup("redis", rdb.Close)

	if err = template.Init(); err != nil {
		return nil, a.rollback(fmt.Errorf("init templates: %w", err))
	}

	mail, err := mailer.New(cfg.Mailer)
	if err != nil {
		return nil, a.rollback(fmt.Errorf("create mailer: %w", err))
	}

	tokens, err := token.NewManager(cfg.Token)
	if err != nil {
		return nil, a.rollback(fmt.Errorf("create token manager: %w", err))
	}

	handlers, bg := wireHandlers(pg.Pool, rdb, tokens, mail, cfg)
	handlers.DocsHandler = docsHandler(cfg)

	a.startTask(runCtx, func(ctx context.Context) {
		identity.RunCodeCleaner(ctx, bg.verRepo, cfg.App.CodeCleanupInterval)
	})
	a.startTask(runCtx, func(ctx context.Context) {
		identity.RunSessionCleaner(ctx, bg.sessionRepo, cfg.App.SessionCleanupInterval)
	})
	a.startTask(runCtx, func(ctx context.Context) {
		identity.RunOutboxWorker(ctx, bg.outboxRepo, bg.sender, identity.OutboxConfig{
			PollInterval:  cfg.App.OutboxPollInterval,
			RetryInterval: cfg.App.OutboxRetryInterval,
			MaxAttempts:   cfg.App.OutboxMaxAttempts,
		})
	})

	limiter := ratelimit.New(rdb.Client, cfg.App.RateLimitRequests, cfg.App.RateLimitWindow)
	a.server = server.New(cfg.Server, router.New(handlers, cfg.Server, middleware.RateLimit(limiter)))
	return a, nil
}

type background struct {
	verRepo     *identity.VerificationRepo
	sessionRepo *identity.RefreshRepo
	outboxRepo  *identity.OutboxRepo
	sender      *identity.ChannelSender
}

func wireHandlers(
	db *pgxpool.Pool,
	rdb *redis.Client,
	tokens *token.Manager,
	mail mailer.Mailer,
	cfg *config.Config,
) (*router.Handlers, background) {
	userRepo := identity.NewUserRepo(db)
	verRepo := identity.NewVerificationRepo(db)
	sessionRepo := identity.NewRefreshRepo(db)
	outboxRepo := identity.NewOutboxRepo(db)
	sender := identity.NewChannelSender(
		identity.NewEmailVerificationCodeSender(mail, cfg.App.CodeTTL),
		identity.NewSMSVerificationCodeSender(),
	)

	authSvc := identity.NewAuthService(userRepo, tokens, sessionRepo, identity.AuthConfig{
		RefreshTTL:  cfg.App.RefreshTTL,
		ReuseLeeway: cfg.App.RefreshReuseLeeway,
	})
	userSvc := identity.NewUserService(userRepo)
	regSvc := identity.NewRegistrationService(
		userRepo, userRepo, verRepo, outboxRepo, audit.NewPGRecorder(db),
		identity.RegistrationConfig{
			CodeTTL:        cfg.App.CodeTTL,
			ResendCooldown: cfg.App.CodeResendCooldown,
		},
	)

	handlers := &router.Handlers{
		HealthHandler:       health.NewHandler(db, rdb),
		AuthHandler:         identity.NewAuthHandler(authSvc, cfg.App),
		UserHandler:         identity.NewUserHandler(userSvc),
		RegistrationHandler: identity.NewRegistrationHandler(regSvc),
		Tokens:              tokens,
	}
	return handlers, background{verRepo: verRepo, sessionRepo: sessionRepo, outboxRepo: outboxRepo, sender: sender}
}

func docsHandler(cfg *config.Config) *apidocs.Handler {
	if !cfg.Swagger.Enabled {
		return nil
	}
	if cfg.App.Env.IsProd() {
		log.Warn().Msg("swagger: SWAGGER_ENABLED is ignored in prod — API docs are never served")
		return nil
	}
	return apidocs.NewHandler(apidocs.Config{
		Path:              cfg.Swagger.Path,
		BasicAuthUser:     cfg.Swagger.BasicAuthUser,
		BasicAuthPassword: cfg.Swagger.BasicAuthPassword,
	})
}

func (a *App) Run() error {
	log.Info().Msgf("Server is listening on %s", a.server.Addr())

	err := a.server.Start()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

func (a *App) Close(ctx context.Context) error {
	log.Info().Msg("Starting graceful shutdown...")

	var errs []error
	if err := a.server.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("server shutdown: %w", err))
	}

	a.runCancel()
	if err := a.waitTasks(ctx); err != nil {
		errs = append(errs, err)
	}

	if err := a.closeAll(ctx); err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		log.Error().Err(err).Msg("Shutdown completed with errors")
		return err
	}

	log.Info().Msg("Server stopped successfully")
	return nil
}

func (a *App) rollback(cause error) error {
	a.runCancel()
	if err := a.closeAll(context.Background()); err != nil {
		return errors.Join(cause, err)
	}
	return cause
}

func (a *App) closeAll(ctx context.Context) error {
	var errs []error
	for _, c := range slices.Backward(a.cleanups) {
		if err := c.fn(ctx); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", c.name, err))
		}
	}
	return errors.Join(errs...)
}

func (a *App) waitTasks(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		a.tasks.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("background tasks did not drain: %w", ctx.Err())
	}
}
