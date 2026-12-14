package meui

import (
	"errors"
	"testing"
	"time"
)

func TestPersistedEnvelopeRoundTrip(t *testing.T) {
	win := NewWindow()
	env := PersistedWindowState{
		Version: StateEnvelopeVersion,
		AppID:   "testapp",
		SavedAt: time.Now().UTC(),
		Widgets: map[string]map[string]any{
			"0": {"text": "hello", "cursorPos": float64(3)},
		},
	}
	raw, err := MarshalPersistedState(env)
	if err != nil {
		t.Fatal(err)
	}
	got, err := UnmarshalPersistedState(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 || got.AppID != "testapp" || len(got.Widgets) != 1 {
		t.Fatalf("envelope wrong: %+v", got)
	}
	// Wrong app id is refused.
	if _, err := win.RestorePersisted(got, "otherapp"); err == nil {
		t.Fatal("cross-app restore must fail")
	}
	// Right app id restores (no matching widgets: 0, no error).
	n, err := win.RestorePersisted(got, "testapp")
	if err != nil || n != 0 {
		t.Fatalf("restore n=%d err=%v", n, err)
	}
}

func TestPersistedEnvelopeVersionGate(t *testing.T) {
	raw := []byte(`{"version":99,"appId":"x","widgets":{}}`)
	_, err := UnmarshalPersistedState(raw)
	if !errors.Is(err, ErrStateVersionUnsupported) {
		t.Fatalf("err=%v, want ErrStateVersionUnsupported", err)
	}
	env := PersistedWindowState{Version: 99, Widgets: map[string]map[string]any{}}
	win := NewWindow()
	if _, err := win.RestorePersisted(env, ""); !errors.Is(err, ErrStateVersionUnsupported) {
		t.Fatalf("restore err=%v, want version error", err)
	}
}

func TestSnapshotPersistedShape(t *testing.T) {
	win := NewWindow()
	env := win.SnapshotPersisted("myapp")
	if env.Version != StateEnvelopeVersion || env.AppID != "myapp" || env.SavedAt.IsZero() {
		t.Fatalf("snapshot envelope wrong: %+v", env)
	}
	if env.Widgets == nil {
		t.Fatal("widgets map must be non-nil")
	}
}
