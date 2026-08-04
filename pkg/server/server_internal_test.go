package server

import (
	"reflect"
	"testing"
	"time"
)

func TestWithDefaults(t *testing.T) {
	t.Parallel()

	got := Config{}.withDefaults()
	want := Config{
		Port:             "8080",
		ReadTimeout:      10 * time.Second,
		WriteTimeout:     10 * time.Second,
		IdleTimeout:      60 * time.Second,
		GracefulShutdown: 5 * time.Second,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("withDefaults() = %+v, want %+v", got, want)
	}

	custom := Config{
		Port:             "1",
		ReadTimeout:      time.Second,
		WriteTimeout:     2 * time.Second,
		IdleTimeout:      3 * time.Second,
		GracefulShutdown: 4 * time.Second,
	}
	if got := custom.withDefaults(); !reflect.DeepEqual(got, custom) {
		t.Errorf("withDefaults() = %+v, want values kept %+v", got, custom)
	}
}
