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
