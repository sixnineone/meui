package meui

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ---------------------------------------------------------------------------
// Persisted window state (STATE-1): a versioned envelope around the
// per-widget snapshots from widgetstate.go, so hosts can store them
// across process death (files, secure storage) and restore on launch.
//
// The envelope is deliberately boring JSON:
//
//	{"version":1,"appId":"...","savedAt":"RFC3339","widgets":{...}}
//
// Version gates the shape: older/newer versions are rejected loudly
// rather than half-applied, so a format change is a migration decision,
// never silent corruption.
// ---------------------------------------------------------------------------

// StateEnvelopeVersion is the current persisted-state schema version.
const StateEnvelopeVersion = 1

// ErrStateVersionUnsupported is returned when restoring an envelope
// whose version this build does not understand.
var ErrStateVersionUnsupported = errors.New("meui: persisted state version unsupported")

// PersistedWindowState is the versioned on-disk form of a window's
// widget-state snapshots.
type PersistedWindowState struct {
	Version int                       `json:"version"`
	AppID   string                    `json:"appId,omitempty"`
	SavedAt time.Time                 `json:"savedAt"`
	Widgets map[string]map[string]any `json:"widgets"`
}

// SnapshotPersisted captures the window tree's widget state into a
// versioned envelope stamped with the app id and time.
func (w *Window) SnapshotPersisted(appID string) PersistedWindowState {
	return PersistedWindowState{
		Version: StateEnvelopeVersion,
		AppID:   appID,
		SavedAt: time.Now().UTC(),
		Widgets: w.SnapshotWindowState(),
	}
}

// RestorePersisted applies an envelope produced by SnapshotPersisted.
// It refuses unknown versions (ErrStateVersionUnsupported) and
// envelopes from a different app id when both sides name one.
func (w *Window) RestorePersisted(env PersistedWindowState, appID string) (int, error) {
	if env.Version != StateEnvelopeVersion {
		return 0, fmt.Errorf("%w: got %d, want %d", ErrStateVersionUnsupported, env.Version, StateEnvelopeVersion)
	}
	if appID != "" && env.AppID != "" && env.AppID != appID {
		return 0, fmt.Errorf("meui: persisted state is for app %q, not %q", env.AppID, appID)
	}
	return w.RestoreWindowState(env.Widgets), nil
}

// ---------------------------------------------------------------------------
// Multi-window persisted state (STATE-1 completion): several windows
// in one versioned envelope, keyed by stable app-supplied window IDs.
// Restore applies each window's slice by ID; windows missing from the
// file are left untouched and unknown IDs are ignored (a window that
// was open at save time may be gone by restore time, and vice versa).
// ---------------------------------------------------------------------------

// PersistedMultiWindowState is the versioned on-disk form for apps
// with more than one window.
type PersistedMultiWindowState struct {
	Version int                             `json:"version"`
	AppID   string                          `json:"appId,omitempty"`
	SavedAt time.Time                       `json:"savedAt"`
	Windows map[string]PersistedWindowState `json:"windows"`
}

// SnapshotMulti captures several windows (keyed by stable IDs) into
// one envelope.
func SnapshotMulti(appID string, windows map[string]*Window) PersistedMultiWindowState {
	out := PersistedMultiWindowState{
		Version: StateEnvelopeVersion,
		AppID:   appID,
		SavedAt: time.Now().UTC(),
		Windows: make(map[string]PersistedWindowState, len(windows)),
	}
	for id, w := range windows {
		if w == nil {
			continue
		}
		out.Windows[id] = w.SnapshotPersisted(appID)
	}
	return out
}

// RestoreMulti applies each window's slice by ID. Returns the number
// of windows restored. Unknown versions/app mismatches are refused
// like RestorePersisted.
func (m PersistedMultiWindowState) RestoreMulti(windows map[string]*Window, appID string) (int, error) {
	if m.Version != StateEnvelopeVersion {
		return 0, fmt.Errorf("%w: got %d, want %d", ErrStateVersionUnsupported, m.Version, StateEnvelopeVersion)
	}
	if appID != "" && m.AppID != "" && m.AppID != appID {
		return 0, fmt.Errorf("meui: persisted state is for app %q, not %q", m.AppID, appID)
	}
	restored := 0
	for id, w := range windows {
		env, ok := m.Windows[id]
		if !ok || w == nil {
			continue
		}
		if _, err := w.RestorePersisted(env, appID); err == nil {
			restored++
		}
	}
	return restored, nil
}

// MarshalPersistedMulti encodes a multi-window envelope as JSON.
func MarshalPersistedMulti(m PersistedMultiWindowState) ([]byte, error) {
	return json.Marshal(m)
}

// UnmarshalPersistedMulti decodes and version-checks a multi-window
// envelope.
func UnmarshalPersistedMulti(data []byte) (PersistedMultiWindowState, error) {
	var m PersistedMultiWindowState
	if err := json.Unmarshal(data, &m); err != nil {
		return PersistedMultiWindowState{}, err
	}
	if m.Version != StateEnvelopeVersion {
		return PersistedMultiWindowState{}, fmt.Errorf("%w: got %d, want %d", ErrStateVersionUnsupported, m.Version, StateEnvelopeVersion)
	}
	if m.Windows == nil {
		m.Windows = map[string]PersistedWindowState{}
	}
	return m, nil
}

// MarshalPersistedState encodes an envelope as JSON.
func MarshalPersistedState(env PersistedWindowState) ([]byte, error) {
	return json.Marshal(env)
}

// UnmarshalPersistedState decodes and version-checks an envelope.
// A future version fails with ErrStateVersionUnsupported so callers
// can discard-and-start-fresh instead of applying garbage.
func UnmarshalPersistedState(data []byte) (PersistedWindowState, error) {
	var env PersistedWindowState
	if err := json.Unmarshal(data, &env); err != nil {
		return PersistedWindowState{}, err
	}
	if env.Version != StateEnvelopeVersion {
		return PersistedWindowState{}, fmt.Errorf("%w: got %d, want %d", ErrStateVersionUnsupported, env.Version, StateEnvelopeVersion)
	}
	if env.Widgets == nil {
		env.Widgets = map[string]map[string]any{}
	}
	return env, nil
}
