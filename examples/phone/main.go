// Phone — the mobile kitchen sink, hosted on the desktop.
//
// The app itself lives in phoneapp, so the same four pages can run in a window
// here and in the Android host.
//
//	go run ./examples/phone
//	go run ./examples/phone -ui ios -dark
//	go run ./examples/phone -page 3 -shot kit.png
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/examples/phone/phoneapp"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/mobile"
	"github.com/sixnineone/meui/platform"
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
	keyboard := flag.Float64("keyboard", 0, "simulated keyboard inset")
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
	app, err := phoneapp.NewWithPreset(style, *width, *height, p)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phone: %v\n", err)
		os.Exit(1)
	}
	ins := platform.Insets{
		Top:      float32(*insetTop),
		Right:    float32(*insetRight),
		Bottom:   float32(*insetBottom),
		Left:     float32(*insetLeft),
		Keyboard: float32(*keyboard),
	}

	if *shot != "" {
		app.Shell.SetRoot(app.Root)
		app.SetInsets(ins)
		app.Layout()
		app.ShowPage(*page)
		app.Layout()
		if *scroll > 0 {
			app.ScrollTo(*page, float32(*scroll))
		}
		if *overlay != "" && !app.Overlay(*overlay) {
			fmt.Fprintf(os.Stderr, "phone: unknown overlay %q\n", *overlay)
			os.Exit(1)
		}
		if err := app.Scene.Shot(*width, *height, *shot); err != nil {
			fmt.Fprintf(os.Stderr, "phone: shot: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("phone: wrote %s (%dx%d, %s)\n", *shot, *width, *height, style)
		return
	}

	sdlApp := meui.NewApp(sdl3.NewApp(), meui.AppOptions{Title: "meui · phone"})
	wnd, err := sdlApp.AddWindow(app.Root, meui.WindowOptions{
		Title: "meui · phone",
		Size:  graphics.NewSize(float32(*width), float32(*height)),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "phone: add window: %v\n", err)
		os.Exit(1)
	}
	app.Bind(wnd)
	app.ShowPage(*page)
	if err := sdlApp.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "phone: run: %v\n", err)
		os.Exit(1)
	}
}
