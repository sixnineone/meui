package meui

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Widget state snapshot / restore (STATE-1 foundation).
//
// Flutter's RestorationMixin persists restorable properties across
// process death and rebuilds. The Go-native equivalent here: widgets
// that hold user-visible state implement StateSnapshotter; the window
// walks the tree and captures each snapshot under the widget's stable
// tree path (BaseWidget.TreePath, set by the scene builders; index
// paths are derived when absent). Snapshots are plain JSON-shaped
// values (string/float64/bool/[]any/map[string]any) so hosts can
// persist them however they like (files, secure storage, …).
//
// Restore matches by path: a rebuilt scene with the same structure
// re-applies each snapshot. Widgets unknown at restore time are
// skipped; unknown paths are ignored. Anything not implementing the
// interface simply does not participate — no behaviour change.
// ---------------------------------------------------------------------------

// StateSnapshotter is implemented by widgets with restorable state.
// (Named Snapshot/RestoreSnapshot, not RestoreState: widgets package
// already has a hot-reload RestoreState(any) bool with a different
// contract — in-memory Go structs for qmlpreview.)
type StateSnapshotter interface {
	// Snapshot returns the widget's restorable state as plain
	// JSON-shaped values.
	Snapshot() map[string]any
	// RestoreSnapshot applies a snapshot produced by Snapshot.
	// Values arrive JSON-decoded (float64 for numbers).
	RestoreSnapshot(state map[string]any)
}

// StateKey returns the stable snapshot key for a widget: its explicit
// TreePath when set, else the index path derived from the tree. Index
// paths use the same "1,2,4" comma format as TreePath.
func StateKey(w Widget) string {
	if w == nil {
		return ""
	}
	if tp, ok := w.(interface{ TreePath() string }); ok && tp.TreePath() != "" {
		return tp.TreePath()
	}
	return indexPathOf(w)
}

func indexPathOf(w Widget) string {
	// Walk up collecting child indices, then reverse.
	var parts []int
	for cur := w; cur != nil; {
		parent := parentOf(cur)
		if parent == nil {
			break
		}
		idx := -1
		if c, ok := parent.(interface{ Children() []Widget }); ok {
			for i, ch := range c.Children() {
				if ch == cur {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			break
		}
		parts = append(parts, idx)
		cur = parent
	}
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	var b strings.Builder
	for i, p := range parts {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%d", p)
	}
	return b.String()
}

// SnapshotWindowState captures state for every StateSnapshotter in the
// window tree, keyed by StateKey.
func (w *Window) SnapshotWindowState() map[string]map[string]any {
	out := make(map[string]map[string]any)
	var walk func(cur Widget)
	walk = func(cur Widget) {
		if cur == nil {
			return
		}
		if ss, ok := cur.(StateSnapshotter); ok {
			if snap := ss.Snapshot(); snap != nil {
				out[StateKey(cur)] = snap
			}
		}
		if c, ok := cur.(interface{ Children() []Widget }); ok {
			for _, ch := range c.Children() {
				walk(ch)
			}
		}
	}
	walk(w)
	return out
}

// RestoreWindowState applies a snapshot map (from SnapshotWindowState,
// possibly JSON round-tripped) by tree path. Returns the number of
// widgets restored.
func (w *Window) RestoreWindowState(snapshots map[string]map[string]any) int {
	if len(snapshots) == 0 {
		return 0
	}
	restored := 0
	var walk func(cur Widget)
	walk = func(cur Widget) {
		if cur == nil {
			return
		}
		if ss, ok := cur.(StateSnapshotter); ok {
			if state, ok := snapshots[StateKey(cur)]; ok && state != nil {
				ss.RestoreSnapshot(state)
				restored++
			}
		}
		if c, ok := cur.(interface{ Children() []Widget }); ok {
			for _, ch := range c.Children() {
				walk(ch)
			}
		}
	}
	walk(w)
	return restored
}

// stateFloat reads a numeric snapshot value (JSON numbers decode as
// float64; in-memory snapshots may hold float32/int).
func stateFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	}
	return 0, false
}

func stateString(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

func stateBool(v any) (bool, bool) {
	b, ok := v.(bool)
	return b, ok
}
