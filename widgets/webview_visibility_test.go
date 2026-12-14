package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

// Regression (FeatureLab on device): a WebView inside a tab page
// stayed painted over other tabs after switching away, because the
// inactive page is not painted and nothing told the native host to
// withdraw. TabPanel now notifies VisibilityAware descendants.
func TestWebViewHidesOnTabSwitch(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))

	host := &fakeWebHost{}
	wv := NewWebView()
	wv.SetFrameRect(graphics.NewRect(100, 50, 200, 100))
	wv.SetHost(host)
	wv.Load("https://example.com")

	filterPage := meui.NewPanel()
	filterPage.AddChild(wv)
	otherPage := meui.NewPanel()

	tp := NewTabPanel()
	tp.AddTab("Filter", filterPage)
	tp.AddTab("Other", otherPage)
	win.AddChild(tp)
	win.ValidateLayout()

	// Paint while visible: rect pushed.
	wv.Paint(graphics.NewCanvas(graphics.NewTestDevice(400, 400)), graphics.NewRect(100, 50, 200, 100))
	if host.rectSet == 0 {
		t.Fatal("paint did not push rect while visible")
	}
	before := host.rect
	if before == [4]float32{0, 0, 0, 0} {
		t.Fatal("rect was zero while visible")
	}

	// Switch away: host must receive a zero (hide) rect.
	tp.SetActiveTab(1)
	if host.rect != [4]float32{0, 0, 0, 0} {
		t.Fatalf("after tab switch rect=%v, want hidden zero rect", host.rect)
	}

	// Switch back and paint: rect re-pushed.
	tp.SetActiveTab(0)
	wv.Paint(graphics.NewCanvas(graphics.NewTestDevice(400, 400)), graphics.NewRect(100, 50, 200, 100))
	if host.rect == [4]float32{0, 0, 0, 0} {
		t.Fatal("rect not re-pushed after returning to tab")
	}
}
