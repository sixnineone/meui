package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
	"github.com/sixnineone/meui/view"
)

type Case struct {
	Name   string
	W, H   int
	Build  func() meui.Widget
	Run    func(*Harness)
	Visual func(*Harness, image.Image)
}

type Harness struct {
	name    string
	win     *meui.Window
	page    *meui.Panel
	widget  meui.Widget
	width   int
	height  int
	failed  bool
	details []string
	update  bool
	live    bool
}

func main() {
	list := flag.Bool("list", false, "list case names")
	one := flag.String("case", "", "run one case")
	all := flag.Bool("all", false, "run all cases in order, stopping at the first failure")
	update := flag.Bool("update", false, "write failure screenshots")
	live := flag.Bool("live", false, "run against the live SDL/GL window")
	flag.Parse()
	_ = update
	names := make([]string, 0, len(cases))
	for n := range cases {
		names = append(names, n)
	}
	sort.Strings(names)
	if *list {
		for _, n := range names {
			fmt.Println(n)
		}
		return
	}
	if *one == "" && !*all {
		fmt.Fprintln(os.Stderr, "choose -list, -case NAME or -all")
		os.Exit(2)
	}
	run := func(name string) bool {
		c, ok := cases[name]
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown case %q\n", name)
			return false
		}
		h := newHarness(c)
		h.update = *update
		c.Run(h)
		if h.failed {
			fmt.Printf("FAIL %-22s %s\n", name, strings.Join(h.details, "; "))
			if h.update {
				h.writeFailure()
			}
			return false
		}
		fmt.Printf("PASS %-22s\n", name)
		return true
	}
	if *live {
		if *one == "" && !*all {
			fmt.Fprintln(os.Stderr, "-live needs -case NAME or -all")
			os.Exit(2)
		}
		if *all {
			exe, _ := os.Executable()
			for _, n := range names {
				cmd := exec.Command(exe, "-live", "-case", n)
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				if err := cmd.Run(); err != nil {
					fmt.Printf("STOP: %s failed; later widgets were not tested\n", n)
					os.Exit(1)
				}
			}
			fmt.Printf("PASS all %d live cases\n", len(names))
			return
		}
		if !runLive(cases[*one]) {
			os.Exit(1)
		}
		return
	}
	if *one != "" {
		if !run(*one) {
			os.Exit(1)
		}
		return
	}
	for _, n := range names {
		if !run(n) {
			fmt.Printf("STOP: %s failed; later widgets were not tested\n", n)
			os.Exit(1)
		}
	}
	fmt.Printf("PASS all %d cases\n", len(names))
}

func newHarness(c Case) *Harness {
	if err := theme.LoadPreset("web-light"); err != nil {
		panic(err)
	}
	w, h := c.W, c.H
	if w <= 0 {
		w = 640
	}
	if h <= 0 {
		h = 420
	}
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(h)))
	page := meui.NewPanel()
	page.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(h)))
	page.SetBackground(theme.DefaultTheme.Background)
	win.AddChild(page)
	widget := c.Build()
	widget.SetFrameRect(graphics.NewRect(40, 40, float32(w-80), float32(h-80)))
	page.AddChild(widget)
	win.ValidateLayout()
	widget.SetFrameRect(graphics.NewRect(40, 40, float32(w-80), float32(h-80)))
	if f, ok := widget.(interface{ Focusable() bool }); ok && f.Focusable() {
		win.SetFocusedChild(widget)
	}
	return &Harness{name: c.Name, win: win, page: page, widget: widget, width: w, height: h}
}

func (h *Harness) fail(format string, args ...interface{}) {
	h.failed = true
	h.details = append(h.details, fmt.Sprintf(format, args...))
}

func (h *Harness) expect(ok bool, format string, args ...interface{}) {
	if !ok {
		h.fail(format, args...)
	}
}

func (h *Harness) root(x, y float32) graphics.Point {
	if p, ok := h.widget.(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		return p.PointToRoot(x, y)
	}
	fr := h.widget.FrameRect()
	return graphics.NewPoint(fr.X+x, fr.Y+y)
}

func (h *Harness) down(x, y float32) {
	pt := h.root(x, y)
	h.win.DispatchMouseDown(pt.X, pt.Y, 0)
}

func (h *Harness) up(x, y float32) {
	pt := h.root(x, y)
	h.win.DispatchMouseUp(pt.X, pt.Y, 0)
}

func (h *Harness) click(x, y float32) {
	h.down(x, y)
	h.up(x, y)
}

func (h *Harness) move(x, y float32) {
	pt := h.root(x, y)
	h.win.DispatchMouseMove(pt.X, pt.Y)
}

func (h *Harness) wheel(dx, dy float32) {
	pt := h.root(h.widget.FrameRect().Width/2, h.widget.FrameRect().Height/2)
	// Window has no public wheel dispatch yet; drive the widget directly with
	// its local coordinates.
	if s, ok := h.widget.(interface {
		OnMouseWheel(float32, float32, float32, float32) bool
	}); ok {
		s.OnMouseWheel(h.widget.FrameRect().Width/2, h.widget.FrameRect().Height/2, dx, dy)
	}
	_ = pt
}

func (h *Harness) key(k platform.KeyCode, mod platform.Modifiers) {
	h.win.DispatchKeyDown(k, mod)
}

func (h *Harness) rune(r rune) { h.win.DispatchRune(r) }

func (h *Harness) shot() image.Image {
	if h.live {
		return nil
	}
	path := filepath.Join(os.TempDir(), "meui-widget-tester-"+h.name+".png")
	if err := view.Shot(h.win, h.width, h.height, path); err != nil {
		h.fail("shot: %v", err)
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		h.fail("shot open: %v", err)
		return nil
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		h.fail("shot decode: %v", err)
		return nil
	}
	return img
}

func (h *Harness) pixel(img image.Image, x, y int) color.RGBA {
	if img == nil {
		return color.RGBA{}
	}
	r, g, b, a := img.At(x, y).RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

func (h *Harness) inkPixels(img image.Image, r graphics.Rect, bg color.RGBA) int {
	if img == nil {
		return 0
	}
	n := 0
	for y := int(r.Y); y < int(r.Y+r.Height); y++ {
		for x := int(r.X); x < int(r.X+r.Width); x++ {
			if h.pixel(img, x, y) != bg {
				n++
			}
		}
	}
	return n
}

func (h *Harness) writeFailure() {
	img := h.shot()
	if img == nil {
		return
	}
	dir := filepath.Join("testdata", "failures")
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.Create(filepath.Join(dir, h.name+".png"))
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, img)
}

func runLive(c Case) bool {
	if err := theme.LoadPreset("web-light"); err != nil {
		fmt.Fprintf(os.Stderr, "theme: %v\n", err)
		return false
	}
	w, hgt := c.W, c.H
	if w <= 0 {
		w = 640
	}
	if hgt <= 0 {
		hgt = 420
	}
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(hgt)))
	page := meui.NewPanel()
	page.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(hgt)))
	page.SetBackground(theme.DefaultTheme.Background)
	win.AddChild(page)
	widget := c.Build()
	widget.SetFrameRect(graphics.NewRect(40, 40, float32(w-80), float32(hgt-80)))
	page.AddChild(widget)
	win.ValidateLayout()
	widget.SetFrameRect(graphics.NewRect(40, 40, float32(w-80), float32(hgt-80)))
	if f, ok := widget.(interface{ Focusable() bool }); ok && f.Focusable() {
		win.SetFocusedChild(widget)
	}
	harness := &Harness{name: c.Name, win: win, page: page, widget: widget, width: w, height: hgt, live: true}
	app := meui.NewApp(sdl3.NewApp(), meui.AppOptions{Title: "meui · tester · " + c.Name})
	wnd, err := app.AddWindow(win, meui.WindowOptions{Title: "meui · tester · " + c.Name, Size: graphics.NewSize(float32(w), float32(hgt))})
	if err != nil {
		fmt.Fprintf(os.Stderr, "window: %v\n", err)
		return false
	}
	done := make(chan bool, 1)
	time.AfterFunc(500*time.Millisecond, func() {
		app.PostTask(func() {
			c.Run(harness)
			win.MarkForRedraw()
			win.TakeScreenShot(func(img *graphics.Image, err error) {
				if err != nil || img == nil {
					harness.fail("live screenshot: %v", err)
				} else if c.Visual != nil {
					c.Visual(harness, graphicsImage(img))
				}
				if harness.failed {
					fmt.Printf("FAIL %-22s %s\n", c.Name, strings.Join(harness.details, "; "))
				} else {
					fmt.Printf("PASS %-22s (live)\n", c.Name)
				}
				done <- !harness.failed
				wnd.Close()
			})
		})
	})
	app.Run()
	select {
	case ok := <-done:
		return ok
	case <-time.After(20 * time.Second):
		fmt.Printf("FAIL %-22s live timeout\n", c.Name)
		return false
	}
}

func graphicsImage(img *graphics.Image) image.Image {
	w, h := int(img.Width()), int(img.Height())
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	src := img.Pixels()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src[(h-1-y)*w+x]
			i := y*out.Stride + x*4
			out.Pix[i+0] = uint8(c >> 16)
			out.Pix[i+1] = uint8(c >> 8)
			out.Pix[i+2] = uint8(c)
			out.Pix[i+3] = uint8(c >> 24)
		}
	}
	return out
}
