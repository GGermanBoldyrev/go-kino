package logger

import (
	"os"

	"github.com/rs/zerolog"
)

type Config struct {
	Level zerolog.Level
	Env   string
}

func New(cfg Config) zerolog.Logger {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	logCtx := zerolog.New(os.Stdout).Level(cfg.Level).With().Timestamp()
	if cfg.Env != "" {
		logCtx = logCtx.Str("env", cfg.Env)
	}
	return logCtx.Logger()
}
