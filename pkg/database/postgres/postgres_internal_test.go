package postgres

import (
	"reflect"
	"testing"
	"time"
)

func TestWithDefaults(t *testing.T) {
	t.Parallel()

	got := Config{Host: "h", User: "u", Password: "p", DBName: "d"}.withDefaults()
	want := Config{
		Host: "h", User: "u", Password: "p", DBName: "d",
		Port: 5432, SSLMode: "disable", ConnectTimeout: 10 * time.Second,
		MaxConns: 10, MinConns: 2,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("withDefaults() = %+v, want %+v", got, want)
	}

	if got := (Config{MinConns: -3}).withDefaults().MinConns; got != 0 {
		t.Errorf("negative MinConns = %d, want clamped to 0", got)
	}

	custom := Config{
		Host: "h", User: "u", Password: "p", DBName: "d",
		Port: 5433, SSLMode: "require", ConnectTimeout: time.Second,
		MaxConns: 3, MinConns: 1,
	}
	if got := custom.withDefaults(); !reflect.DeepEqual(got, custom) {
		t.Errorf("withDefaults() = %+v, want values kept %+v", got, custom)
	}
}
