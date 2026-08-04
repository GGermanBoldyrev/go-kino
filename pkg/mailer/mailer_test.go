package mailer_test

import (
	"errors"
	"net"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/pkg/mailer"
)

func TestNew_Validation(t *testing.T) {
	t.Parallel()

	valid := mailer.Config{Host: "smtp.example.com", Port: 587, From: "noreply@example.com"}

	tests := []struct {
		name    string
		mutate  func(*mailer.Config)
		wantErr bool
	}{
		{name: "valid", mutate: func(*mailer.Config) {}},
		{name: "missing host", mutate: func(c *mailer.Config) { c.Host = "" }, wantErr: true},
		{name: "missing port", mutate: func(c *mailer.Config) { c.Port = 0 }, wantErr: true},
		{name: "negative port", mutate: func(c *mailer.Config) { c.Port = -1 }, wantErr: true},
		{name: "missing from", mutate: func(c *mailer.Config) { c.From = "" }, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := valid
			tt.mutate(&cfg)

			_, err := mailer.New(cfg)
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Fatalf("New() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestSendHTML_HeaderInjectionRejected(t *testing.T) {
	t.Parallel()

	m, err := mailer.New(mailer.Config{Host: "smtp.example.com", Port: 587, From: "n@x.io"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	tests := []struct {
		name        string
		to, subject string
	}{
		{"CRLF in to", "a@b.io\r\nBcc: evil@x.io", "hi"},
		{"LF in subject", "a@b.io", "hi\nX-Injected: 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := m.SendHTML(t.Context(), tt.to, tt.subject, "<b>x</b>"); err == nil {
				t.Fatal("want header-injection error, got nil")
			}
		})
	}
}

func TestSendHTML_DialError(t *testing.T) {
	t.Parallel()

	m, err := mailer.New(mailer.Config{
		Host: "127.0.0.1", Port: 1, From: "n@x.io", Timeout: 500 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := m.SendHTML(t.Context(), "a@b.io", "hi", "<b>x</b>"); err == nil {
		t.Fatal("want dial error, got nil")
	}
}

func fakeSMTP(t *testing.T, advertiseStartTLS bool, failVerb string) mailer.Config {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() {
		if cerr := ln.Close(); cerr != nil && !errors.Is(cerr, net.ErrClosed) {
			t.Errorf("close listener: %v", cerr)
		}
	})

	go func() {
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close() //nolint:errcheck // test fake: nothing to do about a close error
		tc := textproto.NewConn(conn)

		if tc.PrintfLine("220 fake ESMTP") != nil {
			return
		}
		for {
			line, readErr := tc.ReadLine()
			if readErr != nil {
				return
			}
			verb := strings.ToUpper(strings.Fields(line)[0])
			switch verb {
			case failVerb:
				if tc.PrintfLine("550 rejected by test") != nil {
					return
				}
			case "EHLO", "HELO":
				if advertiseStartTLS {
					if tc.PrintfLine("250-fake") != nil || tc.PrintfLine("250 STARTTLS") != nil {
						return
					}
				} else if tc.PrintfLine("250 fake") != nil {
					return
				}
			case "STARTTLS":
				if tc.PrintfLine("454 TLS not available") != nil {
					return
				}
			case "AUTH":
				if tc.PrintfLine("235 ok") != nil {
					return
				}
			case "DATA":
				if tc.PrintfLine("354 send it") != nil {
					return
				}
				for {
					body, bodyErr := tc.ReadLine()
					if bodyErr != nil {
						return
					}
					if body == "." {
						break
					}
				}
				if tc.PrintfLine("250 queued") != nil {
					return
				}
			case "QUIT":
				if tc.PrintfLine("221 bye") != nil {
					return
				}
				return
			default:
				if tc.PrintfLine("250 ok") != nil {
					return
				}
			}
		}
	}()

	host, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split addr: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("port: %v", err)
	}
	return mailer.Config{Host: host, Port: port, From: "n@x.io", Timeout: 2 * time.Second}
}

func TestSendHTML_SMTPDialogue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		failVerb     string
		user         string
		advertiseTLS bool
		wantErrSub   string
	}{
		{name: "happy without auth", wantErrSub: ""},
		{name: "happy with auth accepted", user: "u", wantErrSub: ""},
		{name: "starttls rejected", advertiseTLS: true, wantErrSub: "starttls"},
		{name: "auth rejected", user: "u", failVerb: "AUTH", wantErrSub: "auth"},
		{name: "mail from rejected", failVerb: "MAIL", wantErrSub: "mail from"},
		{name: "rcpt rejected", failVerb: "RCPT", wantErrSub: "rcpt to"},
		{name: "data rejected", failVerb: "DATA", wantErrSub: "data"},
		{name: "quit rejected", failVerb: "QUIT", wantErrSub: "quit"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := fakeSMTP(t, tt.advertiseTLS, tt.failVerb)
			cfg.User = tt.user
			cfg.Password = "pw"
			m, err := mailer.New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			err = m.SendHTML(t.Context(), "to@y.io", "Subject", "<b>x</b>")
			if tt.wantErrSub == "" {
				if err != nil {
					t.Fatalf("SendHTML: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErrSub) {
				t.Fatalf("SendHTML error = %v, want it to mention %q", err, tt.wantErrSub)
			}
		})
	}
}

func TestSendHTML_Mailpit(t *testing.T) {
	host := os.Getenv("MAILER_HOST")
	if host == "" {
		t.Skip("needs the compose environment (live mailpit)")
	}
	port, err := strconv.Atoi(os.Getenv("MAILER_PORT"))
	if err != nil {
		t.Fatalf("MAILER_PORT: %v", err)
	}

	m, err := mailer.New(mailer.Config{Host: host, Port: port, From: "test@kinodom.local"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := m.SendHTML(t.Context(), "rcpt@example.com", "Тестовая тема", "<b>привет</b>"); err != nil {
		t.Fatalf("SendHTML: %v", err)
	}
}
