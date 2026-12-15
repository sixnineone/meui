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

func TestPersistedMultiWindowRoundTrip(t *testing.T) {
	mk := func(widgets map[string]map[string]any) PersistedWindowState {
		return PersistedWindowState{
			Version: StateEnvelopeVersion, AppID: "app",
			Widgets: widgets,
		}
	}
	env := PersistedMultiWindowState{
		Version: StateEnvelopeVersion,
		AppID:   "app",
		Windows: map[string]PersistedWindowState{
			"a": mk(map[string]map[string]any{"0": {"text": "alpha"}}),
			"b": mk(map[string]map[string]any{"0": {"text": "beta"}}),
		},
	}
	data, err := MarshalPersistedMulti(env)
	if err != nil {
		t.Fatal(err)
	}
	back, err := UnmarshalPersistedMulti(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Windows) != 2 {
		t.Fatalf("windows=%d, want 2", len(back.Windows))
	}
	wa, wb := NewWindow(), NewWindow()
	n, err := back.RestoreMulti(map[string]*Window{"a": wa, "b": wb, "gone": nil}, "app")
	if err != nil || n != 2 {
		t.Fatalf("restored=%d err=%v, want 2/nil", n, err)
	}
	// Cross-app restore refused; unknown version refused at unmarshal.
	if _, err := back.RestoreMulti(map[string]*Window{"a": wa}, "other"); err == nil {
		t.Fatal("cross-app multi restore must fail")
	}
	if _, err := UnmarshalPersistedMulti([]byte(`{"version":99,"windows":{}}`)); !errors.Is(err, ErrStateVersionUnsupported) {
		t.Fatalf("err=%v, want version error", err)
	}
}
