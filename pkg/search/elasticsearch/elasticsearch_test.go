package elasticsearch_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/pkg/search/elasticsearch"
)

func TestNew_RequiresHost(t *testing.T) {
	t.Parallel()

	if _, err := elasticsearch.New(t.Context(), elasticsearch.Config{}); err == nil {
		t.Fatal("New() with empty host: want error, got nil")
	}
}

func TestNew_PingErrorWhenUnreachable(t *testing.T) {
	t.Parallel()

	_, err := elasticsearch.New(t.Context(), elasticsearch.Config{Host: "127.0.0.1", Port: 1})
	if err == nil || !strings.Contains(err.Error(), "ping") {
		t.Fatalf("New() error = %v, want a ping error", err)
	}
}

func TestNew_HappyAgainstFakeServer(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte("{}")); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(ts.Close)

	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatalf("port: %v", err)
	}

	c, err := elasticsearch.New(t.Context(), elasticsearch.Config{
		Host: u.Hostname(), Port: port, Username: "elastic", Password: "pw",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c.Ping(t.Context()); err != nil {
		t.Errorf("Ping: %v", err)
	}
}

func TestNew_ErrorOnBadStatus(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(ts.Close)

	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatalf("port: %v", err)
	}

	if _, err := elasticsearch.New(t.Context(), elasticsearch.Config{Host: u.Hostname(), Port: port}); err == nil {
		t.Fatal("New() against a 500-status server: want error, got nil")
	}
}
