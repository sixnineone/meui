package plugin

import (
	"strings"
	"testing"
)

type fakePlugin struct {
	Base
	starts, stops int
}

func (f *fakePlugin) OnAppStart() { f.starts++ }
func (f *fakePlugin) OnAppStop()  { f.stops++ }

func resetForTest() {
	mu.Lock()
	defer mu.Unlock()
	plugins = map[string]Plugin{}
	started, stopped = false, false
}

func TestRegisterHandshake(t *testing.T) {
	resetForTest()
	good := &fakePlugin{Base: Base{M: Manifest{ID: "good", Version: "1.0.0", APIVersion: APIVersion, Widgets: []string{"Good"}}}}
	if err := Register(good); err != nil {
		t.Fatalf("register good: %v", err)
	}
	stale := &fakePlugin{Base: Base{M: Manifest{ID: "stale", APIVersion: APIVersion - 1}}}
	if err := Register(stale); err == nil {
		t.Fatal("stale API version must be refused")
	} else if !strings.Contains(err.Error(), "stale") {
		t.Fatalf("error should name the plugin: %v", err)
	}
	if _, ok := Lookup("stale"); ok {
		t.Fatal("stale plugin must not be registered")
	}
	if err := Register(good); err == nil {
		t.Fatal("duplicate registration must fail")
	}
	if err := Register(&fakePlugin{}); err == nil {
		t.Fatal("empty ID must fail")
	}
	if err := Register(nil); err == nil {
		t.Fatal("nil plugin must fail")
	}
}

func TestLifecycleStartStop(t *testing.T) {
	resetForTest()
	p := &fakePlugin{Base: Base{M: Manifest{ID: "life", APIVersion: APIVersion}}}
	if err := Register(p); err != nil {
		t.Fatal(err)
	}
	StartAll()
	StartAll() // idempotent
	if p.starts != 1 {
		t.Fatalf("starts=%d, want 1", p.starts)
	}
	// Late registration after start (before stop) is brought up
	// immediately so its widgets/services are live for this run.
	late := &fakePlugin{Base: Base{M: Manifest{ID: "late", APIVersion: APIVersion}}}
	if err := Register(late); err != nil {
		t.Fatal(err)
	}
	if late.starts != 1 {
		t.Fatalf("late plugin starts=%d, want 1 (immediate start)", late.starts)
	}
	StopAll()
	StopAll()
	if p.stops != 1 || late.stops != 1 {
		t.Fatalf("stops p=%d late=%d, want 1/1", p.stops, late.stops)
	}
	// Registration after stop does not start (app is shutting down).
	after := &fakePlugin{Base: Base{M: Manifest{ID: "after", APIVersion: APIVersion}}}
	_ = Register(after)
	if after.starts != 0 {
		t.Fatal("plugin registered after stop must not start")
	}
}

func TestRegisteredSortedAndManifest(t *testing.T) {
	resetForTest()
	_ = Register(&fakePlugin{Base: Base{M: Manifest{ID: "zeta", APIVersion: APIVersion}}})
	_ = Register(&fakePlugin{Base: Base{M: Manifest{ID: "alpha", Version: "2.0", APIVersion: APIVersion, Widgets: []string{"A"}}}})
	ids := Registered()
	if len(ids) != 2 || ids[0] != "alpha" || ids[1] != "zeta" {
		t.Fatalf("Registered=%v, want [alpha zeta]", ids)
	}
	m, ok := ManifestOf("alpha")
	if !ok || m.Version != "2.0" || len(m.Widgets) != 1 {
		t.Fatalf("manifest=%+v ok=%v", m, ok)
	}
}
