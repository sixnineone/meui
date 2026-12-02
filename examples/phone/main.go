// Phone — a mobile screen composed the web, non-enterprise way.
//
// The renderer is the toolkit's normal one: the same QML builder, Paint path and
// meui-gl window that the desktop scenes use, with SDL3 underneath. What this
// example demonstrates is the LAYER ABOVE the renderer: a phone shell built
// from the mobile widgets (TopAppBar, NavigationBar) wrapping a page composed
// from Rectangles, gradients, cards and Text, with frames and breakpoints owned
// by Go and the safe area applied to the page.
//
//	go run ./examples/phone                     # a real window, 360x640
//	go run ./examples/phone -w 800 -h 900      # the tablet layout
//	go run ./examples/phone -shot phone.png     # headless
//	go run ./examples/phone -inset-top 24 ...   # simulate a cutout
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/web"
	"github.com/sixnineone/meui/widgets"
)

//go:embed phone.qml
var phoneQML string

const (
	appBarHeight = 56
	navHeight    = 64
)

var rowIDs = []string{"row1", "row2", "row3", "row4", "row5"}

func main() {
	shot := flag.String("shot", "", "render one frame to this PNG and exit")
	preset := flag.String("preset", "web-light", "theme preset")
	width := flag.Int("w", 360, "window width")
	height := flag.Int("h", 640, "window height")
	insetTop := flag.Float64("inset-top", 0, "simulated safe-area top")
	insetRight := flag.Float64("inset-right", 0, "simulated safe-area right")
	insetBottom := flag.Float64("inset-bottom", 0, "simulated safe-area bottom")
	insetLeft := flag.Float64("inset-left", 0, "simulated safe-area left")
	flag.Parse()

	scene, err := web.Parse(phoneQML, *preset, *width, *height)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phone: %v\n", err)
		os.Exit(1)
	}
	wire(scene)

	ins := platform.Insets{
		Top:    float32(*insetTop),
		Right:  float32(*insetRight),
		Bottom: float32(*insetBottom),
		Left:   float32(*insetLeft),
	}
	layout(scene, *width, *height, ins)

	if *shot != "" {
		if err := scene.Shot(*width, *height, *shot); err != nil {
			fmt.Fprintf(os.Stderr, "phone: shot: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("phone: wrote %s (%dx%d)\n", *shot, *width, *height)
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

	// The window is the source of truth after it exists: SDL may force a different
	// size (mobile fullscreen) and the safe area changes with a cutout or the IME.
	relayout := func() {
		layout(scene, int(wnd.Width()), int(wnd.Height()), wnd.Insets())
	}
	relayout()
	wnd.SetOnResize(func(graphics.Size) { relayout() })
	wnd.SetOnInsets(func(platform.Insets) { relayout() })

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "phone: run: %v\n", err)
		os.Exit(1)
	}
}

// wire is the whole behaviour. Geometry lives in layout; this file only says what
// the controls do.
func wire(scene *web.Scene) {
	ab, _ := scene.Get("appBar").(*widgets.TopAppBar)
	if ab != nil {
		ab.SetTitle("Portfolio")
		ab.SetActions([]widgets.TopAppBarAction{
			{ID: "search", Icon: "search", Tooltip: "Search"},
			{ID: "profile", Icon: "user", Tooltip: "Profile"},
		})
		ab.OnAction = func(id string) {
			switch id {
			case "search":
				toast(scene, "Search — markets, orders and statements")
			case "profile":
				toast(scene, "Profile — appearance, security and accounts")
			}
		}
	}

	nav, _ := scene.Get("nav").(*widgets.NavigationBar)
	if nav != nil {
		labels := []string{"Home", "Markets", "Activity", "Profile"}
		nav.SetItems([]widgets.NavigationBarItem{
			{ID: "home", Label: labels[0], Icon: "grid"},
			{ID: "markets", Label: labels[1], Icon: "search"},
			{ID: "activity", Label: labels[2], Icon: "clock"},
			{ID: "profile", Label: labels[3], Icon: "user"},
		})
		nav.SetSelected(0)
		nav.OnSelectionChanged = func(i int) {
			if ab != nil {
				ab.SetTitle(labels[i])
			}
			toast(scene, labels[i]+" — same scene, one destination list")
		}
	}

	scene.OnClick("buyChip", func() {
		scene.SetText("heroDelta", "Buy ticket opened · paper trading")
		toast(scene, "Buy AAPL · preview order ready")
	})
	scene.OnClick("sellChip", func() {
		scene.SetText("heroDelta", "Sell ticket opened · paper trading")
		toast(scene, "Sell AAPL · preview order ready")
	})
	scene.OnClick("syncChip", func() {
		scene.SetText("heroDelta", "Synced just now")
		toast(scene, "Positions synced with the broker")
	})

	for id, msg := range map[string]string{
		"actSend":    "Send — pick a recipient",
		"actRequest": "Request — share a payment link",
		"actScan":    "Scan — point at a statement",
		"seeAllBox":  "All activity — 24 movements this month",
		"learnChip":  "Lesson 01 — risk before return",
	} {
		msg := msg
		scene.OnClick(id, func() { toast(scene, msg) })
	}

	for i, id := range rowIDs {
		i := i
		scene.OnClick(id, func() {
			names := []string{"Apple Inc.", "Tesla", "Shoprite", "Nvidia", "Microsoft"}
			toast(scene, fmt.Sprintf("%s — position %d of 5", names[i], i+1))
		})
	}
}

// toast shows a transient strip above the navigation bar. The scene keeps one
// toast rather than allocating a popup per action; the next action replaces it.
func toast(scene *web.Scene, msg string) {
	scene.SetText("toastText", msg)
	scene.Show("toast", true)
}

// layout applies the safe area, chooses the phone or tablet composition and
// places every box. It is deliberately explicit: the toolkit's layout manager
// does not implement fillWidth/preferred sizing, so a responsive scene owns its
// frames the same way the web pages do.
func layout(scene *web.Scene, w, h int, ins platform.Insets) {
	r := web.ContentRect(int32(w), int32(h), ins)
	scene.SetFrame("page", r.X, r.Y, r.Width, r.Height)
	if r.Width <= 0 || r.Height <= 0 {
		return
	}

	compact := r.Width < 700
	navSpace := float32(0)
	if compact {
		navSpace = navHeight
		scene.Show("nav", true)
		scene.SetFrame("nav", 0, r.Height-navHeight, r.Width, navHeight)
	} else {
		scene.Show("nav", false)
	}
	scene.SetFrame("appBar", 0, 0, r.Width, appBarHeight)
	scene.SetFrame("scroller", 0, appBarHeight, r.Width, r.Height-appBarHeight-navSpace)

	// setHero lays out the card's text and its three chips for a card of width w.
	setHero := func(x, y, w float32) {
		scene.SetFrame("hero", x, y, w, 180)
		scene.SetFrame("heroLabel", 18, 18, w-36, 18)
		scene.SetFrame("heroAmount", 18, 40, w-36, 40)
		scene.SetFrame("heroDelta", 18, 84, w-36, 18)
		gap := float32(8)
		chipW := (w - 36 - 2*gap) / 3
		chips := []struct {
			box, label string
		}{
			{"buyChip", "buyLabel"},
			{"sellChip", "sellLabel"},
			{"syncChip", "syncLabel"},
		}
		for i, c := range chips {
			cx := 18 + float32(i)*(chipW+gap)
			scene.SetFrame(c.box, cx, 126, chipW, 36)
			scene.SetFrame(c.label, 0, 0, chipW, 36)
		}
	}

	// setQuickActions divides the action card into three equal cells and centres
	// each icon and label inside its cell.
	setQuickActions := func(w float32) {
		cellW := w / 3
		cells := []struct {
			box, icon, label string
		}{
			{"actSend", "actSendIcon", "actSendLabel"},
			{"actRequest", "actRequestIcon", "actRequestLabel"},
			{"actScan", "actScanIcon", "actScanLabel"},
		}
		for i, c := range cells {
			x := float32(i) * cellW
			scene.SetFrame(c.box, x, 0, cellW, 88)
			scene.SetFrame(c.icon, (cellW-24)/2, 14, 24, 24)
			scene.SetFrame(c.label, 0, 46, cellW, 16)
		}
	}

	names := []string{"row1Name", "row2Name", "row3Name", "row4Name", "row5Name"}
	amounts := []string{"row1Amount", "row2Amount", "row3Amount", "row4Amount", "row5Amount"}
	dates := []string{"row1Date", "row2Date", "row3Date", "row4Date", "row5Date"}
	subs := []string{"row1Sub", "row2Sub", "row3Sub", "row4Sub", "row5Sub"}
	// setRows lays out the five activity rows in a column of width rowW.
	setRows := func(rowW, x, top float32) {
		amountW := float32(74)
		amountX := rowW - amountW - 12
		nameW := amountX - 60 - 8
		for i, id := range rowIDs {
			y := top + float32(i)*68
			scene.SetFrame(id, x, y, rowW, 60)
			scene.SetFrame(names[i], 60, 10, nameW, 18)
			scene.SetFrame(subs[i], 60, 30, nameW, 14)
			scene.SetFrame(amounts[i], amountX, 10, amountW, 18)
			scene.SetFrame(dates[i], amountX, 30, amountW, 14)
		}
	}

	var contentHeight float32
	if compact {
		rowW := r.Width - 32
		scene.Show("quickRow", true)
		setHero(16, 12, rowW)
		scene.SetFrame("quickRow", 16, 204, rowW, 88)
		setQuickActions(rowW)
		scene.SetFrame("activityTitle", 18, 308, 200, 20)
		scene.SetFrame("seeAllBox", r.Width-88, 306, 72, 24)
		setRows(rowW, 16, 336)
		scene.SetFrame("promo", 16, 696, rowW, 120)
		scene.SetFrame("promoBody", 16, 40, rowW-32, 36)
		contentHeight = 840
		scene.SetFrame("toast", 16, r.Height-navHeight-56, r.Width-32, 44)
		scene.SetFrame("toastText", 14, 0, r.Width-60, 44)
	} else {
		scene.Show("quickRow", false)
		colW := (r.Width - 72) / 2
		setHero(24, 20, colW)
		scene.SetFrame("promo", 24, 240, colW, 120)
		scene.SetFrame("promoBody", 16, 40, colW-32, 36)
		scene.SetFrame("activityTitle", 24+colW+24, 20, 200, 20)
		scene.SetFrame("seeAllBox", r.Width-24-72, 18, 72, 24)
		setRows(colW, 24+colW+24, 52)
		contentHeight = 420
		scene.SetFrame("toast", 16, r.Height-56, r.Width-32, 44)
		scene.SetFrame("toastText", 14, 0, r.Width-60, 44)
	}
	scene.SetFrame("content", 0, 0, r.Width, contentHeight)
	if sp, ok := scene.Get("scroller").(*widgets.ScrollPane); ok {
		sp.ContentWidth = r.Width
		sp.ContentHeight = contentHeight
	}
}
