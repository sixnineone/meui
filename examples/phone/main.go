// Phone — the mobile kitchen sink, built on the reusable mobile shell.
//
// The shell, the safe area, the header, the bar/rail and the page frames come
// from the mobile package. This file is the app: page content, the actions each
// control performs, and the inner card frames for a given content width.
//
//	go run ./examples/phone                    # auto idiom
//	go run ./examples/phone -ui ios            # force iOS
//	go run ./examples/phone -ui ios -dark
//	go run ./examples/phone -w 800 -h 900      # tablet: rail
//	go run ./examples/phone -page 3            # the Kit page
//	go run ./examples/phone -shot phone.png
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/mobile"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

//go:embed phone.qml
var phoneQML string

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
	page := flag.Int("page", 0, "start page: 0 home, 1 explore, 2 profile, 3 kit")
	overlay := flag.String("overlay", "", "open an overlay in -shot: sheet, actions, alert or search")
	scroll := flag.Int("scroll", 0, "scroll the selected page to this offset in -shot")
	flag.Parse()

	if *uiFlag != "auto" && *uiFlag != "android" && *uiFlag != "ios" {
		fmt.Fprintf(os.Stderr, "phone: -ui must be android, ios or auto, got %q\n", *uiFlag)
		os.Exit(1)
	}
	if *page < 0 || *page > 3 {
		fmt.Fprintf(os.Stderr, "phone: -page must be 0..3, got %d\n", *page)
		os.Exit(1)
	}
	style := mobile.ParseStyle(*uiFlag).Resolve()
	p := *preset
	if p == "" {
		p = mobile.Preset(style, *dark)
	}

	scene, err := view.Parse(phoneQML, p, *width, *height)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phone: %v\n", err)
		os.Exit(1)
	}
	shell, ok := scene.Get("shell").(*mobile.Shell)
	if !ok {
		fmt.Fprintf(os.Stderr, "phone: no MobileShell at id \"shell\"\n")
		os.Exit(1)
	}
	shell.SetStyle(style)
	if err := wire(scene, shell, style); err != nil {
		fmt.Fprintf(os.Stderr, "phone: %v\n", err)
		os.Exit(1)
	}
	shell.OnLayout = func(rect graphics.Rect) { layoutContent(scene, rect) }

	ins := platform.Insets{
		Top:    float32(*insetTop),
		Right:  float32(*insetRight),
		Bottom: float32(*insetBottom),
		Left:   float32(*insetLeft),
	}

	if *shot != "" {
		root, ok := scene.Root.(*meui.Window)
		if !ok {
			fmt.Fprintf(os.Stderr, "phone: root is %T, want *meui.Window\n", scene.Root)
			os.Exit(1)
		}
		shell.SetRoot(root)
		shell.SetFrameRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))
		shell.SetInsets(ins)
		shell.ValidateLayout()
		shell.ShowPage(*page)
		shell.ValidateLayout()
		if *scroll > 0 {
			pageID := []string{"homePage", "explorePage", "youPage", "kitPage"}[*page]
			scene.ScrollTo(pageID, float32(*scroll))
		}
		noop := func(string) {}
		switch *overlay {
		case "sheet":
			showSheet(shell)
		case "actions":
			showActions(shell, noop)
		case "alert":
			showAlert(shell, noop)
		case "search":
			showSearch(shell, noop)
		case "":
		default:
			fmt.Fprintf(os.Stderr, "phone: unknown overlay %q\n", *overlay)
			os.Exit(1)
		}
		if err := scene.Shot(*width, *height, *shot); err != nil {
			fmt.Fprintf(os.Stderr, "phone: shot: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("phone: wrote %s (%dx%d, %s)\n", *shot, *width, *height, style)
		return
	}

	root, ok := scene.Root.(*meui.Window)
	if !ok {
		fmt.Fprintf(os.Stderr, "phone: root is %T, want *meui.Window\n", scene.Root)
		os.Exit(1)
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
	shell.Bind(wnd, root)
	shell.ShowPage(*page)
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "phone: run: %v\n", err)
		os.Exit(1)
	}
}

// wire connects the page content and configures the shell. Geometry lives in
// layoutContent; this is behaviour and app data.
func wire(scene *view.Scene, shell *mobile.Shell, style mobile.Style) error {
	labels := []string{"Home", "Explore", "Profile", "Kit"}
	for i, p := range shell.Pages() {
		if p.Label == "" {
			p.Label = labels[i]
		}
	}
	// The QML sets each page's title; backing labels up keeps older scenes that
	// only wrote a title working too.
	shell.SetTitle("Portfolio")
	shell.SetSubtitle("Tuesday, 2 December")
	shell.SetActions([]mobile.Action{
		{ID: "search", Icon: "search", Tooltip: "Search"},
		{ID: "more", Icon: "ellipsis", Tooltip: "More"},
	})
	shell.SetAvatar("S", func() { shell.ShowPage(2) })
	shell.OnFAB = func() { showSheet(shell) }
	shell.OnPageChanged = func(i int) {
		shell.SetFABVisible(style == mobile.Android && i < 2)
	}
	toast := func(msg string) { shell.Toast(msg) }
	android := style == mobile.Android
	// The shell owns the chrome; the page content still has two idioms where the
	// platform's own composition differs (a gradient hero and chips vs a grouped
	// hero and a segmented control).
	scene.Show("heroAndroid", android)
	scene.Show("heroIOS", !android)
	scene.Show("chipAll", android)
	scene.Show("chipStocks", android)
	scene.Show("chipCrypto", android)
	scene.Show("segTrack", !android)

	shell.OnAction = func(id string) {
		switch id {
		case "search":
			showSearch(shell, toast)
		case "more":
			if android {
				showSheet(shell)
			} else {
				showActions(shell, toast)
			}
		}
	}
	shell.SetFABVisible(android)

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
		if id == "actMore" {
			scene.OnClick(id, func() {
				if android {
					showSheet(shell)
				} else {
					showActions(shell, toast)
				}
			})
			continue
		}
		scene.OnClick(id, func() { toast(msg) })
	}
	for _, id := range []string{"homeRow1", "homeRow2", "homeRow3", "watch1", "watch2", "watch3", "watch4", "mover1", "mover2", "mover3", "setAccount", "setSecurity", "setNotifs", "kitSwipeRow", "kitPull1", "kitPull2", "kitPull3"} {
		id := id
		if li, ok := scene.Get(id).(*widgets.ListItem); ok {
			li.OnClicked = func() { toast("Opened " + id) }
			li.SetDivider(id != "homeRow3" && id != "watch4" && id != "mover3" && id != "setNotifs")
		}
	}

	// Explore filters.
	selectChip := func(active string) {
		for _, id := range []string{"chipAll", "chipStocks", "chipCrypto"} {
			scene.Select(id, id == active)
		}
	}
	for _, id := range []string{"chipAll", "chipStocks", "chipCrypto"} {
		id := id
		scene.OnClick(id, func() { selectChip(id); toast("Filter · " + labelOf(id)) })
	}
	selectSeg := func(active string) {
		for _, id := range []string{"segStocks", "segCrypto", "segETFs"} {
			scene.Select(id, id == active)
		}
	}
	for _, id := range []string{"segStocks", "segCrypto", "segETFs"} {
		id := id
		scene.OnClick(id, func() { selectSeg(id); toast("Showing " + labelOf(id)) })
	}
	scene.OnClick("searchBox", func() { showSearch(shell, toast) })
	scene.OnClick("alertBtn", func() { showAlert(shell, toast) })

	// You.
	if btn, ok := scene.Get("signOutBtn").(*widgets.Button); ok {
		btn.SetOnClicked(func() { toast("Signed out of the paper account") })
	}
	if btn, ok := scene.Get("deleteBtn").(*widgets.Button); ok {
		btn.SetOnClicked(func() {
			shell.ShowAlert("Delete account",
				"This removes the paper account and its history. This cannot be undone.",
				[]widgets.DialogAction{
					{ID: "cancel", Label: "Cancel"},
					{ID: "delete", Label: "Delete", Primary: true, Destructive: true},
				},
				func(id string) {
					if id == "delete" {
						toast("Account queued for deletion")
					}
				})
		})
	}
	if sw, ok := scene.Get("switchBio").(*widgets.Switch); ok {
		sw.SetOnToggled(func(on bool) { toast(fmt.Sprintf("Face ID %v", on)) })
	}
	if sw, ok := scene.Get("switchAlerts").(*widgets.Switch); ok {
		sw.SetOnToggled(func(on bool) { toast(fmt.Sprintf("Price alerts %v", on)) })
	}

	// Kit.
	scene.OnClick("kitSheetBtn", func() { showSheet(shell) })
	scene.OnClick("kitAlertBtn", func() { showAlert(shell, toast) })
	scene.OnClick("kitActionBtn", func() { showActions(shell, toast) })
	scene.OnClick("kitSearchBtn", func() { showSearch(shell, toast) })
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
	for _, id := range []string{"kitChip1", "kitChip2", "kitChip3"} {
		id := id
		scene.OnClick(id, func() { scene.Select(id, true); toast("Chip selected") })
	}
	for i, id := range []string{"swatchAccent", "swatchSuccess", "swatchWarning", "swatchError", "swatchBorder"} {
		i := i
		scene.OnClick(id, func() {
			toast("Theme token " + []string{"accent", "success", "warning", "error", "border"}[i])
		})
	}
	return nil
}

func labelOf(id string) string {
	return map[string]string{
		"chipAll": "All", "chipStocks": "Stocks", "chipCrypto": "Crypto",
		"segStocks": "Stocks", "segCrypto": "Crypto", "segETFs": "ETFs",
	}[id]
}

func showSheet(shell *mobile.Shell) {
	shell.ShowSheet("Quick actions",
		"Buy, sell or set an alert. On Android this is a Material bottom sheet; on iOS the same widget becomes a sheet with a grabber.")
}

func showActions(shell *mobile.Shell, toast func(string)) {
	shell.ShowActionSheet("Quick actions", "What would you like to do?", []widgets.ActionSheetItem{
		{ID: "buy", Label: "Buy"},
		{ID: "sell", Label: "Sell"},
		{ID: "alert", Label: "Set a price alert"},
		{ID: "delete", Label: "Delete", Destructive: true},
	}, func(id string) { toast("Action sheet chose " + id) })
}

func showAlert(shell *mobile.Shell, toast func(string)) {
	shell.ShowAlert("Price alert", "Notify me when AAPL moves more than 2% in a day.", []widgets.DialogAction{
		{ID: "cancel", Label: "Cancel"},
		{ID: "create", Label: "Create", Primary: true},
	}, func(id string) {
		if id == "create" {
			toast("Price alert created")
		}
	})
}

func showSearch(shell *mobile.Shell, toast func(string)) {
	shell.ShowSearch("Search markets", []widgets.SearchViewResult{
		{ID: "aapl", Label: "Apple Inc.", Secondary: "AAPL · $228.40"},
		{ID: "nvda", Label: "Nvidia", Secondary: "NVDA · $138.12"},
		{ID: "btc", Label: "Bitcoin", Secondary: "BTC · $94,210"},
		{ID: "spy", Label: "S&P 500 ETF", Secondary: "SPY · $604.18"},
	}, func(id string) { toast("Search chose " + id) })
}

// layoutContent frames the cards inside one page. The mobile shell has already
// applied the safe area, the rail and the header; this only sees the page
// viewport, so it can be written once for phone and tablet.
func layoutContent(scene *view.Scene, rect graphics.Rect) {
	pageW := rect.Width
	cardW := pageW - 32
	if cardW > 720 {
		cardW = 720
	}
	cardX := (pageW - cardW) / 2
	if cardW < 100 {
		cardW = 100
		cardX = 0
	}

	scene.SetFrame("homeContent", 0, 0, pageW, 840)
	scene.SetFrame("exploreContent", 0, 0, pageW, 720)
	scene.SetFrame("youContent", 0, 0, pageW, 780)
	scene.SetFrame("kitContent", 0, 0, pageW, 1364)
	for id, h := range map[string]float32{"homePage": 840, "explorePage": 720, "youPage": 780, "kitPage": 1364} {
		if sp, ok := scene.Get(id).(*widgets.ScrollPane); ok {
			sp.ContentWidth = pageW
			sp.ContentHeight = h
		}
	}

	// Home.
	scene.SetFrame("heroAndroid", cardX, 12, cardW, 180)
	scene.SetFrame("heroIOS", cardX, 12, cardW, 180)
	setHeroTexts(scene, cardX, cardW)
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

	// Explore.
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

	// You.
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

	// Kit.
	scene.SetFrame("kitActions", cardX, 12, cardW, 236)
	btnW := (cardW - 44) / 2
	for _, pair := range []struct {
		box, label string
		x, y       float32
	}{
		{"kitSheetBtn", "kitSheetLabel", 16, 38},
		{"kitAlertBtn", "kitAlertLabel", 28 + btnW, 38},
		{"kitActionBtn", "kitActionLabel", 16, 86},
		{"kitSearchBtn", "kitSearchLabel", 28 + btnW, 86},
	} {
		scene.SetFrame(pair.box, pair.x, pair.y, btnW, 40)
		scene.SetFrame(pair.label, 0, 0, btnW, 40)
	}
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
}

func setHeroTexts(scene *view.Scene, cardX, cardW float32) {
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

func setQuickActions(scene *view.Scene, cardX, cardW float32) {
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
