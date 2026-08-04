package template

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"time"
)

//go:embed mail/*.html
var mailFS embed.FS

var tmpl *template.Template

func Init() error {
	var err error
	tmpl, err = template.ParseFS(mailFS, "mail/*.html")
	if err != nil {
		return fmt.Errorf("failed to parse templates: %w", err)
	}
	return nil
}

func RenderVerification(code string, ttl time.Duration) (string, error) {
	data := struct {
		Code    string
		Minutes int
	}{Code: code, Minutes: int(ttl.Minutes())}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "verification.html", data); err != nil {
		return "", fmt.Errorf("render verification template: %w", err)
	}
	return buf.String(), nil
}
