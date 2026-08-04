package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog/log"

	"github.com/GGermanBoldyrev/go-kino/config"
	"github.com/GGermanBoldyrev/go-kino/internal/app"
	"github.com/GGermanBoldyrev/go-kino/pkg/logger"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := config.Load()
	if err != nil {
		log.Error().Err(err).Msg("config load failed")
		return 1
	}

	log.Logger = logger.New(cfg.Logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	initCtx, initCancel := context.WithTimeout(ctx, cfg.App.InitTimeout)
	application, err := app.New(initCtx, cfg)
	initCancel()
	if err != nil {
		log.Error().Err(err).Msg("application init failed")
		return 1
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- application.Run() }()

	exitCode := 0
	select {
	case <-ctx.Done():
		log.Info().Str("cause", context.Cause(ctx).Error()).Msg("shutdown signal received")
	case err := <-serveErr:
		if err != nil {
			log.Error().Err(err).Msg("server stopped unexpectedly")
			exitCode = 1
		}
	}

	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.GracefulShutdown)
	defer cancel()

	if err := application.Close(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
		exitCode = 1
	}

	return exitCode
}
