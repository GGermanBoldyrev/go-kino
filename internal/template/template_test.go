package template_test

import (
	"strings"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/template"
)

func TestRenderVerification(t *testing.T) {
	if err := template.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}

	body, err := template.RenderVerification("123456", 20*time.Minute)
	if err != nil {
		t.Fatalf("RenderVerification: %v", err)
	}
	if !strings.Contains(body, "123456") {
		t.Errorf("body %q does not contain the code", body)
	}
	if !strings.Contains(body, "20") {
		t.Errorf("body %q does not contain the 20-minute TTL", body)
	}
}
