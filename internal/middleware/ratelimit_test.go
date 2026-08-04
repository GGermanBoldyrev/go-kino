package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeLimiter struct {
	allowed    bool
	retryAfter time.Duration
	err        error
	gotKey     string
}

func (f *fakeLimiter) Allow(_ context.Context, key string) (bool, time.Duration, error) {
	f.gotKey = key
	return f.allowed, f.retryAfter, f.err
}

var _ limiter = (*fakeLimiter)(nil)

func TestRateLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		lim        *fakeLimiter
		wantStatus int
		wantNext   bool
		wantRetry  bool
	}{
		{"under limit passes through", &fakeLimiter{allowed: true}, http.StatusOK, true, false},
		{
			"over limit is 429 with Retry-After",
			&fakeLimiter{retryAfter: 5 * time.Second},
			http.StatusTooManyRequests,
			false,
			true,
		},
		{"sub-second retry clamps to 1s", &fakeLimiter{retryAfter: 0}, http.StatusTooManyRequests, false, true},
		{"limiter error fails open", &fakeLimiter{err: errors.New("redis down")}, http.StatusOK, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})
			h := RateLimit(tt.lim)(next)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", http.NoBody)
			req.RemoteAddr = "203.0.113.7:54321"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if nextCalled != tt.wantNext {
				t.Errorf("next called = %v, want %v", nextCalled, tt.wantNext)
			}
			if tt.wantRetry && rec.Header().Get("Retry-After") == "" {
				t.Error("denied response missing Retry-After header")
			}
		})
	}
}

func TestRateLimit_KeyIsPathAndIP(t *testing.T) {
	t.Parallel()

	lim := &fakeLimiter{allowed: true}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/registration", http.NoBody)
	req.RemoteAddr = "198.51.100.4:9999"
	RateLimit(lim)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).
		ServeHTTP(httptest.NewRecorder(), req)

	if want := "rl:/api/v1/registration:198.51.100.4"; lim.gotKey != want {
		t.Errorf("key = %q, want %q", lim.gotKey, want)
	}
}

func TestRealIP(t *testing.T) {
	t.Parallel()

	capture := func() (http.Handler, *string) {
		var got string
		return http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }), &got
	}

	t.Run("rewrites RemoteAddr from X-Real-IP", func(t *testing.T) {
		t.Parallel()

		next, got := capture()
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req.RemoteAddr = "10.0.0.1:5000"
		req.Header.Set("X-Real-IP", "203.0.113.9")
		RealIP(next).ServeHTTP(httptest.NewRecorder(), req)

		if *got != "203.0.113.9" {
			t.Errorf("RemoteAddr = %q, want 203.0.113.9", *got)
		}
	})

	t.Run("leaves RemoteAddr when the header is absent", func(t *testing.T) {
		t.Parallel()

		next, got := capture()
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req.RemoteAddr = "10.0.0.1:5000"
		RealIP(next).ServeHTTP(httptest.NewRecorder(), req)

		if *got != "10.0.0.1:5000" {
			t.Errorf("RemoteAddr = %q, want it unchanged", *got)
		}
	})
}

func TestClientIP(t *testing.T) {
	t.Parallel()

	if got := clientIP(&http.Request{RemoteAddr: "1.2.3.4:80"}); got != "1.2.3.4" {
		t.Errorf("with port: got %q, want 1.2.3.4", got)
	}
	if got := clientIP(&http.Request{RemoteAddr: "1.2.3.4"}); got != "1.2.3.4" {
		t.Errorf("without port: got %q, want 1.2.3.4", got)
	}
}
