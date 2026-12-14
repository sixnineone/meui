// Package plugin is MeUI's plugin contract (PLUG-1).
//
// Go has no stable dynamic-loading ABI across toolchains (the
// plugin package is Linux-only and breaks when the toolchain or a
// shared dependency changes), so MeUI plugins are compile-time Go
// modules: the app imports the plugin package (usually via a blank
// import in init), and the plugin registers itself through this
// package's Register call. The contract layers on the toolkit's
// existing registration idioms (qml.RegisterWidget, device
// factories) and adds what they lacked: identity, versioning, and
// lifecycle.
//
// Threading rules (the contract):
//
//   - Register is called from init() or before the app loop starts,
//     on the main goroutine. Registration must not start goroutines
//     that touch widgets.
//   - Widgets a plugin creates obey the toolkit's single-UI-thread
//     rule: all Paint/Input/state calls happen on the UI thread.
//     Background work must post results via platform.InvokeTask.
//   - Lifecycle hooks (OnAppStart/OnAppStop) run on the UI thread:
//     OnAppStart before the first frame, OnAppStop when the last
//     window closes. Hooks must be fast and non-blocking.
//
// Versioning: Plugin.APIVersion must equal APIVersion of the host
// build; the handshake is checked at registration (mismatches are
// reported via the error return, never a panic, so a stale plugin
// degrades to "not loaded" instead of crashing the app). A plugin
// may declare MinHostVersion for feature gating beyond the ABI.
package plugin

import (
	"fmt"
	"sort"
	"sync"
)

// APIVersion is the plugin ABI version of this host build. Bump only
// on breaking contract changes.
const APIVersion = 1

// Plugin is a loadable unit: identity + lifecycle. Registration side
// effects (widgets, factories, services) happen in Register or in
// OnAppStart, at the plugin's discretion.
type Plugin interface {
	// Manifest identifies the plugin and its requirements.
	Manifest() Manifest
	// OnAppStart runs once before the first frame (UI thread).
	OnAppStart()
	// OnAppStop runs when the last window closes (UI thread).
	OnAppStop()
}

// Manifest describes a plugin.
type Manifest struct {
	// ID is the stable unique name ("charts", "video.webview").
	ID string
	// Version is the plugin's own semver-ish version.
	Version string
	// APIVersion is the host ABI it was built against (see APIVersion).
	APIVersion int
	// Widgets lists QML widget type names this plugin registers —
	// informational, used by diagnostics (`meui doctor` style tools).
	Widgets []string
}

// Base is a convenience embed: gives a plugin a Manifest and no-op
// lifecycle, so a plugin only implements what it needs.
type Base struct {
	M Manifest
}

func (b *Base) Manifest() Manifest { return b.M }
func (b *Base) OnAppStart()        {}
func (b *Base) OnAppStop()         {}

// registry state
var (
	mu      sync.Mutex
	plugins = map[string]Plugin{}
	started bool
	stopped bool
)

// Register installs a plugin. Returns an error (never panics) when
// the plugin's API version mismatches this host, its ID is empty or
// already registered. Safe to call from init().
func Register(p Plugin) error {
	if p == nil {
		return fmt.Errorf("plugin: nil plugin")
	}
	m := p.Manifest()
	if m.ID == "" {
		return fmt.Errorf("plugin: empty ID")
	}
	if m.APIVersion != APIVersion {
		return fmt.Errorf("plugin %q: API version %d, host is %d (stale plugin, not loaded)", m.ID, m.APIVersion, APIVersion)
	}
	mu.Lock()
	defer mu.Unlock()
	if _, dup := plugins[m.ID]; dup {
		return fmt.Errorf("plugin %q: already registered", m.ID)
	}
	plugins[m.ID] = p
	if started && !stopped {
		// Late registration after start: bring it up immediately so
		// its widgets/services are live for this run.
		p.OnAppStart()
	}
	return nil
}

// Registered returns the sorted IDs of loaded plugins.
func Registered() []string {
	mu.Lock()
	defer mu.Unlock()
	ids := make([]string, 0, len(plugins))
	for id := range plugins {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Lookup returns a registered plugin by ID.
func Lookup(id string) (Plugin, bool) {
	mu.Lock()
	defer mu.Unlock()
	p, ok := plugins[id]
	return p, ok
}

// ManifestOf returns the manifest for a registered plugin.
func ManifestOf(id string) (Manifest, bool) {
	p, ok := Lookup(id)
	if !ok {
		return Manifest{}, false
	}
	return p.Manifest(), true
}

// StartAll runs OnAppStart on every registered plugin (host calls
// once before the first frame). Idempotent.
func StartAll() {
	mu.Lock()
	if started {
		mu.Unlock()
		return
	}
	started = true
	list := make([]Plugin, 0, len(plugins))
	for _, p := range plugins {
		list = append(list, p)
	}
	mu.Unlock()
	for _, p := range list {
		p.OnAppStart()
	}
}

// StopAll runs OnAppStop on every started plugin (host calls when
// the last window closes). Idempotent.
func StopAll() {
	mu.Lock()
	if !started || stopped {
		mu.Unlock()
		return
	}
	stopped = true
	list := make([]Plugin, 0, len(plugins))
	for _, p := range plugins {
		list = append(list, p)
	}
	mu.Unlock()
	for _, p := range list {
		p.OnAppStop()
	}
}
