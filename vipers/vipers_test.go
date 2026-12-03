package vipers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

func setup(t *testing.T) {
	t.Helper()
	viper.Reset()
}

func TestConfigReadsTOML(t *testing.T) {
	setup(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.toml"), []byte(`
[server]
port = 9090
debug = true
name = "demo"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	Config("app", dir, "toml")

	if got := Int("server.port"); got != 9090 {
		t.Errorf("port = %d, want 9090", got)
	}
	if got := Bool("server.debug"); !got {
		t.Error("debug should be true")
	}
	if got := String("server.name"); got != "demo" {
		t.Errorf("name = %q, want demo", got)
	}
}

func TestGettersUseDefaults(t *testing.T) {
	setup(t)
	if got := Int("missing.int", 7); got != 7 {
		t.Errorf("Int default = %d, want 7", got)
	}
	if got := String("missing.str", "fallback"); got != "fallback" {
		t.Errorf("String default = %q, want fallback", got)
	}
	if got := Bool("missing.bool", true); !got {
		t.Error("Bool default should be true")
	}
	if got := Duration("missing.dur", 5*time.Second); got != 5*time.Second {
		t.Errorf("Duration default = %v, want 5s", got)
	}
}

func TestGetGeneric(t *testing.T) {
	setup(t)
	if got := Get("missing", 3); got != 3 {
		t.Errorf("Get = %d, want 3", got)
	}
	if got := Get("missing", "x"); got != "x" {
		t.Errorf("Get string = %q, want x", got)
	}
}

func TestReloadDispatches(t *testing.T) {
	setup(t)
	var calls atomic.Int32
	RegisterUpdateHandler(func(e fsnotify.Event) { calls.Add(1) })

	Reload(fsnotify.Event{Name: "app.toml"})
	Reload(fsnotify.Event{Name: "app.toml"})

	if got := calls.Load(); got != 2 {
		t.Errorf("handlers called %d times, want 2", got)
	}
}

func TestRegisterUpdateHandlerSkipsNil(t *testing.T) {
	setup(t)
	RegisterUpdateHandler(nil)
	Reload(fsnotify.Event{})
	// No panic is the assertion.
}

// TestWatchIsIdempotent guards the duplicate-registration regression: a second
// Watch call must not register the handler again or overwrite viper's callback.
func TestWatchIsIdempotent(t *testing.T) {
	setup(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.toml"), []byte("x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Config("app", dir, "toml"); err != nil {
		t.Fatalf("Config: %v", err)
	}

	var calls atomic.Int32
	h := func(fsnotify.Event) { calls.Add(1) }
	Watch(h)
	Watch(h)
	Reload(fsnotify.Event{Name: "app.toml"})
	if got := calls.Load(); got != 1 {
		t.Errorf("handler called %d times after two Watch calls, want 1", got)
	}
}

// TestValidateNameTag covers naming config fields through a struct tag and the
// panic envelope MustValidate adds around the validation error.
func TestValidateNameTag(t *testing.T) {
	type config struct {
		Port int `cfg:"app.port" validate:"gt=0"`
	}

	err := Validate(config{}, "cfg")
	if err == nil || !strings.Contains(err.Error(), "[app.port:0]:[gt-0]") {
		t.Fatalf("Validate = %v, want [app.port:0]:[gt-0]", err)
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("MustValidate should panic on an invalid config")
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, "invalid configuration:") {
			t.Errorf("panic = %v, want an invalid configuration prefix", r)
		}
	}()
	MustValidate(config{}, "cfg")
}
