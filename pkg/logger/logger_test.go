package logger_test

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/GGermanBoldyrev/go-kino/pkg/logger"
)

func TestNew_Level(t *testing.T) {
	t.Parallel()

	l := logger.New(logger.Config{Level: zerolog.InfoLevel, Env: "test"})
	if got := l.GetLevel(); got != zerolog.InfoLevel {
		t.Fatalf("GetLevel() = %v, want %v", got, zerolog.InfoLevel)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	orig := os.Stdout
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = orig })

	fn()

	if cerr := w.Close(); cerr != nil {
		t.Fatalf("close pipe: %v", cerr)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	return string(out)
}

func TestNew_OutputFieldsAndFiltering(t *testing.T) {
	out := captureStdout(t, func() {
		l := logger.New(logger.Config{Level: zerolog.InfoLevel, Env: "test"})
		l.Debug().Msg("must be filtered")
		l.Info().Msg("hello")
	})

	if strings.Contains(out, "must be filtered") {
		t.Error("debug entry leaked through the info level")
	}

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &entry); err != nil {
		t.Fatalf("output is not one JSON line %q: %v", out, err)
	}
	if entry["env"] != "test" || entry["level"] != "info" || entry["message"] != "hello" {
		t.Errorf("entry = %v, want env=test level=info message=hello", entry)
	}
	if _, ok := entry["time"].(float64); !ok {
		t.Errorf("time = %v, want a unix number", entry["time"])
	}
}

func TestNew_NoEnvField(t *testing.T) {
	out := captureStdout(t, func() {
		l := logger.New(logger.Config{Level: zerolog.InfoLevel})
		l.Info().Msg("x")
	})

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &entry); err != nil {
		t.Fatalf("output is not one JSON line %q: %v", out, err)
	}
	if _, ok := entry["env"]; ok {
		t.Errorf("entry = %v, want no env field", entry)
	}
}
