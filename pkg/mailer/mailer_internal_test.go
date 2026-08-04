package mailer

import (
	"strings"
	"testing"
)

func TestBuildMessage(t *testing.T) {
	t.Parallel()

	msg := string(buildMessage("from@x.io", "to@y.io", "Привет", "<b>hi</b>"))

	for _, want := range []string{
		"From: from@x.io\r\n",
		"To: to@y.io\r\n",
		"Subject: =?utf-8?q?",
		"MIME-Version: 1.0\r\n",
		"Content-Type: text/html; charset=UTF-8\r\n",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message misses %q:\n%s", want, msg)
		}
	}
	if !strings.HasSuffix(msg, "\r\n<b>hi</b>") {
		t.Errorf("body must follow the blank line:\n%s", msg)
	}
}
