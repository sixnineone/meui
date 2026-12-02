// Phone — a mobile screen that adapts to Android and iOS.
//
// The renderer is the toolkit's normal one: the same QML builder, Paint path and
// meui-gl window the desktop scenes use. This example is the layer above it:
// a mobile shell (top app bar on Android, large title on iOS), a bottom bar or
// a rail by width, and pages composed the web way from cards, lists, gradients
// and type. The platform preset styles the controls; Go owns the frames, the
// safe area and every behaviour.
//
//	go run ./examples/phone                     # Android idiom
//	go run ./examples/phone -ui ios             # iOS idiom
//	go run ./examples/phone -ui ios -dark       # iOS dark
//	go run ./examples/phone -w 800 -h 900       # tablet: rail + wide cards
//	go run ./examples/phone -shot phone.png
//	go run ./examples/phone -inset-top 24 ...   # simulate a cutout
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
	"github.com/sixnineone/meui/web"
	"github.com/sixnineone/meui/widgets"
)

//go:embed phone.qml
var phoneQML string

const (
	appBarHeight  = 56
	iosHeadHeight = 116
	navHeight     = 64
	railWidth     = 80
)

func main() {
	shot := flag.String("shot", "", "render one frame to this PNG and exit")
	uiFlag := flag.String("ui", "auto", "idiom: android, ios or auto")
	dark := flag.Bool("dark", false, "use the platform's dark preset")
	preset := flag.String("preset", "", "theme preset (default: <ui>-<light|dark>)")
	width := flag.Int("w", 360, "window width")
	height := flag.Int("h", 640, "window height")
	insetTop := flag.Float64("inset-top", 0, "simulated safe-area top")
	insetRight := flag.Float64("inset-right", 0, "simulated safe-area right")
	insetBottom := flag.Float64("inset-bottom", 0, "simulated safe-area bottom")
	insetLeft := flag.Float64("inset-left", 0, "simulated safe-area left")
	page := flag.Int("page", 0, "start page: 0 home, 1 explore, 2 profile")
	overlay := flag.String("overlay", "", "open an overlay in -shot: sheet, actions, alert or search")
	scroll := flag.Int("scroll", 0, "scroll the selected page to this offset in -shot")
	flag.Parse()

	ui := *uiFlag
	if ui == "auto" {
		ui = "android"
		if runtime.GOOS == "ios" {
			ui = "ios"
		}
	}
	if ui != "android" && ui != "ios" {
		fmt.Fprintf(os.Stderr, "phone: -ui must be android, ios or auto, got %q\n", *uiFlag)
		os.Exit(1)
	}
	p := *preset
	if p == "" {
		mode := "light"
		if *dark {
			mode = "dark"
		}
		p = ui + "-" + mode
	}

	scene, err := web.Parse(phoneQML, p, *width, *height)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phone: %v\n", err)
		os.Exit(1)
	}
	applyUI(scene, ui)
	wire(scene, ui)
	showPage(scene, *page)

	ins := platform.Insets{
		Top:    float32(*insetTop),
		Right:  float32(*insetRight),
		Bottom: float32(*insetBottom),
		Left:   float32(*insetLeft),
	}
	layout(scene, *width, *height, ins, ui)
	if *scroll > 0 && *shot != "" {
		pageID := []string{"homePage", "explorePage", "youPage", "kitPage"}[*page]
		scene.ScrollTo(pageID, float32(*scroll))
	}

	root, ok := scene.Root.(*meui.Window)
	if !ok {
		fmt.Fprintf(os.Stderr, "phone: root is %T, want *meui.Window\n", scene.Root)
		os.Exit(1)
	}
	if *shot != "" {
		noop := func(string) {}
		switch *overlay {
		case "sheet":
			openSheet(root, noop)
		case "actions":
			openActionSheet(root, noop)
		case "alert":
			openAlert(root, noop)
		case "search":
			openSearch(root, noop)
		case "":
		default:
			fmt.Fprintf(os.Stderr, "phone: unknown overlay %q\n", *overlay)
			os.Exit(1)
		}
		if err := scene.Shot(*width, *height, *shot); err != nil {
			fmt.Fprintf(os.Stderr, "phone: shot: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("phone: wrote %s (%dx%d, %s)\n", *shot, *width, *height, ui)
		return
	}

	app := meui.NewApp(sdl3.NewApp(), meui.AppOptions{Title: "meui · phone"})
	wnd, err := app.AddWindow(root, meui.WindowOptions{
		Title: "meui · phone",
		Size:  graphics.NewSize(float32(*width), float32(*height)),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "phone: add window: %v\n", err)
		os.Exit(1)
	}

	relayout := func() {
		layout(scene, int(wnd.Width()), int(wnd.Height()), wnd.Insets(), ui)
	}
	relayout()
	wnd.SetOnResize(func(graphics.Size) { relayout() })
	wnd.SetOnInsets(func(platform.Insets) { relayout() })

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "phone: run: %v\n", err)
		os.Exit(1)
	}
}

// applyUI picks the shell and the platform-only blocks. The preset has already
// styled the controls; this is about which idioms are present at all.
func applyUI(scene *web.Scene, ui string) {
	android := ui == "android"
	scene.Show("appBar", android)
	scene.Show("iosHeader", !android)
	scene.Show("heroAndroid", android)
	scene.Show("heroIOS", !android)
	// Android filters are chips; iOS uses a segmented control.
	scene.Show("chipAll", android)
	scene.Show("chipStocks", android)
	scene.Show("chipCrypto", android)
	scene.Show("segTrack", !android)
	scene.Show("fab", android)
	scene.Show("homeIndicator", !android)
}

// wire is the behaviour. Geometry lives in layout; this file says what each
// control does and supplies the app data (list rows, nav destinations, overlays).
func wire(scene *web.Scene, ui string) {
	android := ui == "android"
	root, _ := scene.Root.(*meui.Window)

	var (
		appBar *widgets.TopAppBar
		nav    *widgets.NavigationBar
		rail   *widgets.NavigationRail
	)
	appBar, _ = scene.Get("appBar").(*widgets.TopAppBar)
	nav, _ = scene.Get("nav").(*widgets.NavigationBar)
	rail, _ = scene.Get("rail").(*widgets.NavigationRail)

	destinations := []widgets.NavigationBarItem{
		{ID: "home", Label: "Home", Icon: "grid"},
		{ID: "explore", Label: "Explore", Icon: "search"},
		{ID: "profile", Label: "Profile", Icon: "user"},
		{ID: "kit", Label: "Kit", Icon: "folder"},
	}
	if nav != nil {
		nav.SetItems(destinations)
	}
	if rail != nil {
		rail.SetItems(destinations)
	}

	showPage(scene, 0)
	if nav != nil {
		nav.OnSelectionChanged = func(i int) { showPage(scene, i) }
	}
	if rail != nil {
		rail.OnSelectionChanged = func(i int) { showPage(scene, i) }
	}

	toast := func(msg string) {
		if sn, ok := scene.Get("snack").(*widgets.Snackbar); ok {
			sn.Show(msg)
		}
	}

	if appBar != nil {
		appBar.SetActions([]widgets.TopAppBarAction{
			{ID: "search", Icon: "search", Tooltip: "Search"},
			{ID: "more", Icon: "ellipsis", Tooltip: "More"},
		})
		appBar.OnAction = func(id string) {
			switch id {
			case "search":
				openSearch(root, toast)
			case "more":
				if android {
					openSheet(root, toast)
				} else {
					openActionSheet(root, toast)
				}
			}
		}
	}

	// iOS header affordances.
	scene.OnClick("iosMore", func() { openActionSheet(root, toast) })
	scene.OnClick("iosAvatar", func() { showPage(scene, 2) })

	// Home.
	scene.OnClick("buyChip", func() {
		scene.SetText("heroDelta", "Buy ticket opened — paper trading")
		toast("Buy AAPL · preview order ready")
	})
	scene.OnClick("sellChip", func() {
		scene.SetText("heroDelta", "Sell ticket opened — paper trading")
		toast("Sell AAPL · preview order ready")
	})
	scene.OnClick("syncChip", func() { toast("Positions synced with the broker") })
	scene.OnClick("iosBuy", func() { toast("Buy sheet would open here") })
	scene.OnClick("iosAdd", func() { toast("Add money · instant transfer") })
	for id, msg := range map[string]string{
		"actSend":    "Send — pick a recipient",
		"actRequest": "Request — share a payment link",
		"actScan":    "Scan — point at a statement",
		"actMore":    "More — open the quick-action sheet",
		"seeAllBox":  "All activity — 24 movements this month",
		"learnChip":  "Lesson 01 — risk before return",
	} {
		msg := msg
		switch id {
		case "actMore":
			scene.OnClick(id, func() {
				if android {
					openSheet(root, toast)
				} else {
					openActionSheet(root, toast)
				}
			})
		default:
			scene.OnClick(id, func() { toast(msg) })
		}
	}
	for _, id := range []string{"homeRow1", "homeRow2", "homeRow3", "watch1", "watch2", "watch3", "watch4", "mover1", "mover2", "mover3", "setAccount", "setSecurity", "setNotifs"} {
		id := id
		if li, ok := scene.Get(id).(*widgets.ListItem); ok {
			li.OnClicked = func() { toast("Opened " + id) }
			li.SetDivider(id != "homeRow3" && id != "watch4" && id != "mover3" && id != "setNotifs")
		}
	}

	// Explore filters. Android chips and iOS segments select one another.
	selectChip := func(active string) {
		for _, id := range []string{"chipAll", "chipStocks", "chipCrypto"} {
			scene.Select(id, id == active)
		}
	}
	for _, id := range []string{"chipAll", "chipStocks", "chipCrypto"} {
		id := id
		scene.OnClick(id, func() { selectChip(id); toast("Filter · " + labelOf(scene, id)) })
	}
	selectSeg := func(active string) {
		for _, id := range []string{"segStocks", "segCrypto", "segETFs"} {
			scene.Select(id, id == active)
		}
	}
	for _, id := range []string{"segStocks", "segCrypto", "segETFs"} {
		id := id
		scene.OnClick(id, func() { selectSeg(id); toast("Showing " + labelOf(scene, id)) })
	}
	scene.OnClick("searchBox", func() { openSearch(root, toast) })
	scene.OnClick("alertBtn", func() { openAlert(root, toast) })

	// You.
	if btn, ok := scene.Get("signOutBtn").(*widgets.Button); ok {
		btn.SetOnClicked(func() { toast("Signed out of the paper account") })
	}
	if btn, ok := scene.Get("deleteBtn").(*widgets.Button); ok {
		btn.SetOnClicked(func() {
			dlg := widgets.NewAlertDialog()
			dlg.SetTitle("Delete account")
			dlg.SetMessage("This removes the paper account and its history. This cannot be undone.")
			dlg.SetActions([]widgets.DialogAction{
				{ID: "cancel", Label: "Cancel"},
				{ID: "delete", Label: "Delete", Primary: true, Destructive: true},
			})
			dlg.OnAction = func(id string) {
				if id == "delete" {
					toast("Account queued for deletion")
				}
			}
			if root != nil {
				f := root.FrameRect()
				root.ShowModal(dlg, f.Width, f.Height)
				root.MarkForRedraw()
			}
		})
	}
	if sw, ok := scene.Get("switchBio").(*widgets.Switch); ok {
		sw.SetOnToggled(func(on bool) { toast(fmt.Sprintf("Face ID %v", on)) })
	}
	if sw, ok := scene.Get("switchAlerts").(*widgets.Switch); ok {
		sw.SetOnToggled(func(on bool) { toast(fmt.Sprintf("Price alerts %v", on)) })
	}

	// Kit: every presentation route in one page.
	scene.OnClick("kitSheetBtn", func() { openSheet(root, toast) })
	scene.OnClick("kitAlertBtn", func() { openAlert(root, toast) })
	scene.OnClick("kitActionBtn", func() { openActionSheet(root, toast) })
	scene.OnClick("kitSearchBtn", func() { openSearch(root, toast) })
	scene.OnClick("kitToastBtn", func() { toast("Snackbar — this is the feedback surface") })
	scene.OnClick("kitBannerBtn", func() { toast("Opening the market update") })

	if cb, ok := scene.Get("kitCheck1").(*widgets.CheckBox); ok {
		cb.OnChanged = func(on bool) { toast(fmt.Sprintf("Push notifications %v", on)) }
	}
	if cb, ok := scene.Get("kitCheck2").(*widgets.CheckBox); ok {
		cb.OnChanged = func(on bool) { toast(fmt.Sprintf("Weekly summary %v", on)) }
	}
	if rb, ok := scene.Get("kitRadio1").(*widgets.RadioButton); ok {
		rb.OnChanged = func(on bool) {
			if on {
				toast("Risk profile · balanced")
			}
		}
	}
	if rb, ok := scene.Get("kitRadio2").(*widgets.RadioButton); ok {
		rb.OnChanged = func(on bool) {
			if on {
				toast("Risk profile · growth")
			}
		}
	}
	if sw, ok := scene.Get("kitSwitch").(*widgets.Switch); ok {
		sw.SetOnToggled(func(on bool) { toast(fmt.Sprintf("Biometric unlock %v", on)) })
	}
	if sr, ok := scene.Get("kitSwipe").(*widgets.SwipeActionRow); ok {
		sr.SetActions([]widgets.SwipeAction{
			{ID: "archive", Label: "Archive"},
			{ID: "delete", Label: "Delete", Destructive: true},
		})
		sr.OnAction = func(id string) { toast("Swipe action · " + id) }
	}
	if pr, ok := scene.Get("kitPull").(*widgets.PullToRefresh); ok {
		pr.OnRefresh = func() {
			toast("Refreshing…")
			platform.InvokeTaskAfter(func() {
				pr.Done()
				toast("Refreshed")
			}, 900*time.Millisecond)
		}
	}
	for _, id := range []string{"kitSwipeRow", "kitPull1", "kitPull2", "kitPull3"} {
		id := id
		if li, ok := scene.Get(id).(*widgets.ListItem); ok {
			li.OnClicked = func() { toast("Opened " + id) }
		}
	}
	for _, id := range []string{"kitChip1", "kitChip2", "kitChip3"} {
		id := id
		scene.OnClick(id, func() {
			scene.Select(id, true)
			toast("Chip selected")
		})
	}
	for i, id := range []string{"swatchAccent", "swatchSuccess", "swatchWarning", "swatchError", "swatchBorder"} {
		i := i
		scene.OnClick(id, func() { toast("Theme token " + []string{"accent", "success", "warning", "error", "border"}[i]) })
	}
}

func labelOf(scene *web.Scene, id string) string {
	return map[string]string{
		"chipAll": "All", "chipStocks": "Stocks", "chipCrypto": "Crypto",
		"segStocks": "Stocks", "segCrypto": "Crypto", "segETFs": "ETFs",
	}[id]
}

func openSheet(root *meui.Window, toast func(string)) {
	if root == nil {
		return
	}
	sheet := widgets.NewBottomSheet()
	sheet.HeadingTextInk = theme.DefaultTheme.TextPrimary
	sheet.SetTitle("Quick actions")
	sheet.SetModal(true)
	sheet.SetSheetHeight(300)
	label := widgets.NewLabel()
	label.SetText("Buy, sell or set an alert. On Android this is a Material bottom sheet; on iOS the same widget becomes a sheet with a grabber.")
	label.SetWrapMode(widgets.WrapWordWrap)
	label.SetVAlign("top")
	sheet.SetContent(label)
	sheet.OnDismissed = func() { toast("Sheet dismissed") }
	f := root.FrameRect()
	root.ShowModal(sheet, f.Width, f.Height)
	root.MarkForRedraw()
}

func openActionSheet(root *meui.Window, toast func(string)) {
	if root == nil {
		return
	}
	a := widgets.NewActionSheet()
	a.HeadingTextInk = theme.DefaultTheme.TextPrimary
	a.SetHeader("Quick actions", "What would you like to do?")
	a.SetItems([]widgets.ActionSheetItem{
		{ID: "buy", Label: "Buy"},
		{ID: "sell", Label: "Sell"},
		{ID: "alert", Label: "Set a price alert"},
		{ID: "delete", Label: "Delete", Destructive: true},
	})
	a.SetCancel("Cancel")
	a.OnChoose = func(id string) { toast("Action sheet chose " + id) }
	f := root.FrameRect()
	root.ShowModal(a, f.Width, f.Height)
	root.MarkForRedraw()
}

func openAlert(root *meui.Window, toast func(string)) {
	if root == nil {
		return
	}
	dlg := widgets.NewAlertDialog()
	dlg.HeadingTextInk = theme.DefaultTheme.TextPrimary
	dlg.SetTitle("Price alert")
	dlg.SetMessage("Notify me when AAPL moves more than 2% in a day.")
	dlg.SetActions([]widgets.DialogAction{
		{ID: "cancel", Label: "Cancel"},
		{ID: "create", Label: "Create", Primary: true},
	})
	dlg.OnAction = func(id string) {
		if id == "create" {
			toast("Price alert created")
		}
	}
	f := root.FrameRect()
	root.ShowModal(dlg, f.Width, f.Height)
	root.MarkForRedraw()
}

func openSearch(root *meui.Window, toast func(string)) {
	if root == nil {
		return
	}
	sv := widgets.NewSearchView()
	sv.HeadingTextInk = theme.DefaultTheme.TextPrimary
	sv.SetPlaceholder("Search markets")
	sv.SetResults([]widgets.SearchViewResult{
		{ID: "aapl", Label: "Apple Inc.", Secondary: "AAPL · $228.40"},
		{ID: "nvda", Label: "Nvidia", Secondary: "NVDA · $138.12"},
		{ID: "btc", Label: "Bitcoin", Secondary: "BTC · $94,210"},
		{ID: "spy", Label: "S&P 500 ETF", Secondary: "SPY · $604.18"},
	})
	sv.OnChoose = func(id string) { toast("Search chose " + id) }
	sv.OnClose = func() { toast("Search closed") }
	f := root.FrameRect()
	root.ShowModal(sv, f.Width, f.Height)
	root.MarkForRedraw()
}

var (
	titleAndroid = []string{"Portfolio", "Explore", "Profile", "Kit"}
	titleIOS     = []string{"Portfolio", "Explore", "Profile", "Kit"}
	subtitleIOS  = []string{"Tuesday, 2 December", "Markets today", "Your account", "Controls and gestures"}
)

// showPage selects one page and updates every shell title that mirrors it.
func showPage(scene *web.Scene, i int) {
	if i < 0 || i > 3 {
		return
	}
	scene.Show("homePage", i == 0)
	scene.Show("explorePage", i == 1)
	scene.Show("youPage", i == 2)
	scene.Show("kitPage", i == 3)
	if ab, ok := scene.Get("appBar").(*widgets.TopAppBar); ok {
		ab.SetTitle(titleAndroid[i])
	}
	scene.SetText("iosTitle", titleIOS[i])
	scene.SetText("iosSubtitle", subtitleIOS[i])
	if nav, ok := scene.Get("nav").(*widgets.NavigationBar); ok {
		nav.SetSelected(i)
	}
	if rail, ok := scene.Get("rail").(*widgets.NavigationRail); ok {
		rail.SetSelected(i)
	}
	android := false
	if ab, ok := scene.Get("appBar").(*widgets.TopAppBar); ok {
		android = ab.Visible()
	}
	scene.Show("fab", android && i < 2)
}

// layout applies the safe area, the platform shell and the compact/wide
// composition. Cards are laid out at an explicit width; the web idiom does not
// ask a layout manager to fill them.
func layout(scene *web.Scene, w, h int, ins platform.Insets, ui string) {
	r := web.ContentRect(int32(w), int32(h), ins)
	scene.SetFrame("page", r.X, r.Y, r.Width, r.Height)
	if r.Width <= 0 || r.Height <= 0 {
		return
	}
	android := ui == "android"
	headerH := float32(appBarHeight)
	if !android {
		headerH = iosHeadHeight
	}

	compact := r.Width < 700
	navSpace := float32(0)
	railSpace := float32(0)
	if compact {
		navSpace = navHeight
		scene.Show("nav", true)
		scene.Show("rail", false)
		scene.SetFrame("nav", 0, r.Height-navHeight, r.Width, navHeight)
	} else {
		railSpace = railWidth
		scene.Show("nav", false)
		scene.Show("rail", true)
		scene.SetFrame("rail", 0, headerH, railWidth, r.Height-headerH)
	}

	// Header.
	scene.SetFrame("appBar", 0, 0, r.Width, appBarHeight)
	scene.SetFrame("iosHeader", 0, 0, r.Width, iosHeadHeight)
	scene.SetFrame("iosTitle", 20, 10, r.Width-140, 40)
	scene.SetFrame("iosSubtitle", 20, 54, r.Width-140, 18)
	scene.SetFrame("iosMore", r.Width-104, 22, 36, 36)
	scene.SetFrame("iosAvatar", r.Width-60, 18, 44, 44)

	pageX := railSpace
	pageW := r.Width - railSpace
	pageY := headerH
	pageH := r.Height - headerH - navSpace
	if pageH < 0 {
		pageH = 0
	}
	for _, id := range []string{"homePage", "explorePage", "youPage", "kitPage"} {
		scene.SetFrame(id, pageX, pageY, pageW, pageH)
	}
	heights := map[string]float32{"homePage": 840, "explorePage": 720, "youPage": 780, "kitPage": 1364}
	for id, ch := range heights {
		if sp, ok := scene.Get(id).(*widgets.ScrollPane); ok {
			sp.ContentWidth = pageW
			sp.ContentHeight = ch
		}
	}
	scene.SetFrame("homeContent", 0, 0, pageW, 840)
	scene.SetFrame("exploreContent", 0, 0, pageW, 720)
	scene.SetFrame("youContent", 0, 0, pageW, 780)
	scene.SetFrame("kitContent", 0, 0, pageW, 1364)

	cardW := pageW - 32
	if cardW > 720 {
		cardW = 720
	}
	cardX := (pageW - cardW) / 2
	if cardW < 100 {
		cardW = 100
		cardX = 0
	}

	// ── Home ────────────────────────────────────────────────────────────
	scene.SetFrame("heroAndroid", cardX, 12, cardW, 180)
	scene.SetFrame("heroIOS", cardX, 12, cardW, 180)
	setHeroTexts(scene, android, cardX, cardW)
	scene.SetFrame("quickRow", cardX, 204, cardW, 88)
	setQuickActions(scene, cardX, cardW)
	scene.SetFrame("insightCard", cardX, 304, cardW, 110)
	scene.SetFrame("insightValue", cardX+16, 32, cardW-32, 20)
	scene.SetFrame("recentTitle", cardX+2, 430, 200, 22)
	scene.SetFrame("seeAllBox", cardX+cardW-72, 430, 72, 22)
	scene.SetFrame("activityCard", cardX, 462, cardW, 204)
	for i, id := range []string{"homeRow1", "homeRow2", "homeRow3"} {
		scene.SetFrame(id, 0, float32(i)*68, cardW, 68)
	}
	scene.SetFrame("promo", cardX, 686, cardW, 120)
	scene.SetFrame("promoBody", 16, 38, cardW-36, 36)

	// ── Explore ─────────────────────────────────────────────────────────
	scene.SetFrame("searchBox", cardX, 12, cardW, 44)
	scene.SetFrame("chipAll", cardX, 68, 62, 34)
	scene.SetFrame("chipStocks", cardX+70, 68, 82, 34)
	scene.SetFrame("chipCrypto", cardX+160, 68, 82, 34)
	scene.SetFrame("segTrack", cardX, 68, cardW, 36)
	segW := (cardW - 6) / 3
	for i, id := range []string{"segStocks", "segCrypto", "segETFs"} {
		scene.SetFrame(id, 3+float32(i)*(segW+3), 3, segW, 30)
	}
	scene.SetFrame("watchTitle", cardX+2, 122, 220, 22)
	scene.SetFrame("watchCard", cardX, 150, cardW, 256)
	for i, id := range []string{"watch1", "watch2", "watch3", "watch4"} {
		scene.SetFrame(id, 0, float32(i)*64, cardW, 64)
	}
	scene.SetFrame("moversTitle", cardX+2, 424, 220, 22)
	scene.SetFrame("moversCard", cardX, 452, cardW, 180)
	for i, id := range []string{"mover1", "mover2", "mover3"} {
		scene.SetFrame(id, 0, float32(i)*60, cardW, 60)
	}
	scene.SetFrame("alertBtn", cardX, 648, cardW, 44)

	// ── You ─────────────────────────────────────────────────────────────
	scene.SetFrame("profileCard", cardX, 12, cardW, 96)
	scene.SetFrame("settingsCard", cardX, 124, cardW, 168)
	for i, id := range []string{"setAccount", "setSecurity", "setNotifs"} {
		scene.SetFrame(id, 0, float32(i)*56, cardW, 56)
	}
	scene.SetFrame("prefsCard", cardX, 308, cardW, 270)
	scene.SetFrame("nameField", 16, 36, cardW-32, 36)
	scene.SetFrame("switchBio", cardW-72, 84, 56, 28)
	scene.SetFrame("switchAlerts", cardW-72, 120, 56, 28)
	scene.SetFrame("sliderRisk", 16, 182, cardW-32, 28)
	scene.SetFrame("progressProfile", 16, 240, cardW-32, 12)
	scene.SetFrame("signOutBtn", cardX, 596, cardW, 44)
	scene.SetFrame("deleteBtn", cardX, 652, cardW, 44)

	// ── Kit ─────────────────────────────────────────────────────────────
	scene.SetFrame("kitActions", cardX, 12, cardW, 236)
	btnW := (cardW - 44) / 2
	scene.SetFrame("kitSheetBtn", 16, 38, btnW, 40)
	scene.SetFrame("kitSheetLabel", 0, 0, btnW, 40)
	scene.SetFrame("kitAlertBtn", 28+btnW, 38, btnW, 40)
	scene.SetFrame("kitAlertLabel", 0, 0, btnW, 40)
	scene.SetFrame("kitActionBtn", 16, 86, btnW, 40)
	scene.SetFrame("kitActionLabel", 0, 0, btnW, 40)
	scene.SetFrame("kitSearchBtn", 28+btnW, 86, btnW, 40)
	scene.SetFrame("kitSearchLabel", 0, 0, btnW, 40)
	scene.SetFrame("kitToastBtn", 16, 134, cardW-32, 40)
	scene.SetFrame("kitToastLabel", 0, 0, cardW-32, 40)
	scene.SetFrame("kitChip1", 16, 190, 84, 30)
	scene.SetFrame("kitChip2", 108, 190, 84, 30)
	scene.SetFrame("kitChip3", 200, 190, 84, 30)
	scene.SetFrame("kitSelection", cardX, 260, cardW, 230)
	scene.SetFrame("kitCheck1", 16, 38, cardW-32, 28)
	scene.SetFrame("kitCheck2", 16, 72, cardW-32, 28)
	half := (cardW - 42) / 2
	scene.SetFrame("kitRadio1", 16, 110, half, 28)
	scene.SetFrame("kitRadio2", 26+half, 110, half, 28)
	scene.SetFrame("kitSwitch", cardW-72, 148, 56, 28)
	scene.SetFrame("kitInputs", cardX, 514, cardW, 240)
	scene.SetFrame("kitField", 16, 38, cardW-32, 40)
	scene.SetFrame("kitCombo", 16, 90, cardW-32, 36)
	scene.SetFrame("kitSlider", 16, 140, cardW-32, 28)
	scene.SetFrame("kitProgress", 16, 180, cardW-32, 12)
	scene.SetFrame("kitInputNote", 16, 202, cardW-32, 16)
	scene.SetFrame("kitGestures", cardX, 778, cardW, 330)
	scene.SetFrame("kitSwipe", 16, 40, cardW-32, 64)
	scene.SetFrame("kitSwipeRow", 0, 0, cardW-32, 64)
	scene.SetFrame("kitPull", 16, 116, cardW-32, 170)
	scene.SetFrame("kitPullContent", 0, 0, cardW-32, 170)
	for i, id := range []string{"kitPull1", "kitPull2", "kitPull3"} {
		scene.SetFrame(id, 0, float32(i)*56, cardW-32, 56)
	}
	scene.SetFrame("kitBanner", cardX, 1132, cardW, 96)
	scene.SetFrame("kitBannerBody", 16, 34, cardW-140, 36)
	scene.SetFrame("kitBannerBtn", cardW-100, 30, 84, 36)
	scene.SetFrame("kitBannerLabel", 0, 0, 84, 36)
	scene.SetFrame("kitSwatches", cardX, 1244, cardW, 100)
	swW := (cardW - 64) / 5
	for i, id := range []string{"swatchAccent", "swatchSuccess", "swatchWarning", "swatchError", "swatchBorder"} {
		scene.SetFrame(id, 16+float32(i)*(swW+8), 38, swW, 28)
	}

	// ── Shell overlays ──────────────────────────────────────────────────
	if android {
		scene.SetFrame("fab", r.Width-72, r.Height-navSpace-72, 56, 56)
		scene.Show("homeIndicator", false)
	} else {
		scene.Show("fab", false)
		// On a compact phone the OS draws the home indicator over the tab bar;
		// drawing our own would sit on the labels. On a tablet there is no
		// system gesture bar in the mock, so draw one.
		scene.Show("homeIndicator", !compact)
		scene.SetFrame("homeIndicator", (r.Width-134)/2, r.Height-5, 134, 4)
	}
	snackY := r.Height - navSpace - 64
	if !compact {
		snackY = r.Height - 72
	}
	scene.SetFrame("snack", cardX, snackY, cardW, 48)
}

func setHeroTexts(scene *web.Scene, android bool, cardX, cardW float32) {
	textW := cardW - 36
	scene.SetFrame("heroLabel", 18, 18, textW, 18)
	scene.SetFrame("heroAmount", 18, 40, textW, 40)
	scene.SetFrame("heroDelta", 18, 84, textW, 18)
	gap := float32(8)
	chipW := (cardW - 36 - 2*gap) / 3
	if chipW > 120 {
		chipW = 120
	}
	for i, c := range []struct{ box, label string }{
		{"buyChip", "buyLabel"}, {"sellChip", "sellLabel"}, {"syncChip", "syncLabel"},
	} {
		x := 18 + float32(i)*(chipW+gap)
		scene.SetFrame(c.box, x, 126, chipW, 36)
		scene.SetFrame(c.label, 0, 0, chipW, 36)
	}
	scene.SetFrame("iosHeroLabel", 16, 16, cardW-32, 18)
	scene.SetFrame("iosHeroAmount", 16, 36, cardW-32, 40)
	scene.SetFrame("iosHeroDelta", 16, 78, cardW-32, 18)
	btnW := (cardW - 42) / 2
	if btnW > 160 {
		btnW = 160
	}
	scene.SetFrame("iosBuy", 16, 122, btnW, 40)
	scene.SetFrame("iosAdd", 26+btnW, 122, btnW, 40)
}

func setQuickActions(scene *web.Scene, cardX, cardW float32) {
	cellW := cardW / 4
	for i, c := range []struct{ box, icon, label string }{
		{"actSend", "actSendIcon", "actSendLabel"},
		{"actRequest", "actRequestIcon", "actRequestLabel"},
		{"actScan", "actScanIcon", "actScanLabel"},
		{"actMore", "actMoreIcon", "actMoreLabel"},
	} {
		x := float32(i) * cellW
		scene.SetFrame(c.box, x, 0, cellW, 88)
		scene.SetFrame(c.icon, (cellW-24)/2, 14, 24, 24)
		scene.SetFrame(c.label, 0, 46, cellW, 16)
	}
}
