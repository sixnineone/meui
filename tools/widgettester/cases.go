package main

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/widgets"
)

// Core widget cases. The data/dev/chart/rich catalog is intentionally absent:
// those modules are private extensions and must not be dependencies of the
// public meui repository or its tools.
var cases = map[string]Case{
	"banner": {Name: "banner", W: 620, H: 160, Build: func() meui.Widget {
		w := widgets.NewBanner()
		w.Text = "Heads up"
		w.Action = "Review"
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.Banner)
		got := false
		w.OnAction = func() { got = true }
		h.click(w.FrameRect().Width-80, w.FrameRect().Height/2)
		h.expect(got, "banner action")
	}},
	"breadcrumb": {Name: "breadcrumb", W: 520, H: 160, Build: func() meui.Widget {
		w := widgets.NewBreadcrumbBar()
		w.SetItems("Home", "Components", "Breadcrumb")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.BreadcrumbBar)
		w.SetSelected(0)
		h.key(platform.KeyRight, 0)
		h.expect(w.Selected() == 1, "right arrow selected %d", w.Selected())
	}},
	"daterange": {Name: "daterange", W: 520, H: 380, Build: func() meui.Widget {
		return widgets.NewDateRangePicker()
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.DateRangePicker)
		w.SetFrameRect(graphicsRect(40, 40, 320, 280))
		h.click(60, 110)
		h.click(100, 110)
		h.expect(w.HasStart && w.HasEnd, "start=%v end=%v", w.HasStart, w.HasEnd)
	}},
	"emptystate": {Name: "emptystate", W: 520, H: 300, Build: func() meui.Widget {
		w := widgets.NewEmptyState()
		w.Title = "Nothing"
		w.Description = "Nothing here"
		w.Action = "Create"
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.EmptyState)
		got := false
		w.OnAction = func() { got = true }
		h.click(w.FrameRect().Width/2, w.FrameRect().Height/2+36)
		h.expect(got, "empty action")
	}},
	"formfield": {Name: "formfield", W: 520, H: 260, Build: func() meui.Widget {
		w := widgets.NewFormFieldGroup("Email")
		w.Required = true
		tf := widgets.NewTextField()
		tf.Placeholder = "you@example.com"
		w.SetContent(tf)
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.FormFieldGroup)
		h.expect(!w.Validate(), "empty required field validated")
		if tf, ok := w.Content().(*widgets.TextField); ok {
			tf.SetText("a@b.c")
		}
		h.expect(w.Validate(), "filled field failed validation")
	}},
	"multiselect": {Name: "multiselect", W: 520, H: 260, Build: func() meui.Widget {
		return widgets.NewMultiSelectComboBox("Owner", "Label", "Priority")
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.MultiSelectComboBox)
		h.click(30, 15)
		h.expect(len(h.win.LayerManager.Layers) == 2, "multiselect layers=%d", len(h.win.LayerManager.Layers))
		if len(h.win.LayerManager.Layers) == 2 {
			layer := h.win.LayerManager.Layers[1]
			if el, ok := layer.Widget.(interface {
				OnMouseDown(float32, float32, int) bool
			}); ok {
				el.OnMouseDown(10, 16, 0)
			}
		}
		h.expect(len(w.SelectedValues()) == 1, "selected=%v", w.SelectedValues())
	}},
	"notification": {Name: "notification", W: 620, H: 360, Build: func() meui.Widget {
		w := widgets.NewNotificationCenter()
		w.Push("Build", "Done", "success")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.NotificationCenter)
		h.click(w.FrameRect().Width-12, 18)
		h.expect(len(w.Notifications) == 0, "notifications=%d", len(w.Notifications))
	}},
	"pagination": {Name: "pagination", W: 520, H: 160, Build: func() meui.Widget {
		w := widgets.NewPagination()
		w.SetPages(10)
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.Pagination)
		h.key(platform.KeyRight, 0)
		h.expect(w.Page == 2, "page=%d", w.Page)
	}},
	"palette": {Name: "palette", W: 700, H: 420, Build: func() meui.Widget {
		w := widgets.NewCommandPalette()
		w.SetItems([]widgets.CommandPaletteItem{{Title: "Open", Run: func() {}}, {Title: "Close"}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.CommandPalette)
		w.Open()
		h.rune('c')
		h.key(platform.KeyReturn, 0)
		h.expect(!w.IsOpen(), "palette still open")
	}},
	"range": {Name: "range", W: 520, H: 160, Build: func() meui.Widget {
		w := widgets.NewRangeSlider()
		w.SetRange(0, 100, 20, 80)
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.RangeSlider)
		before := w.High
		h.click(w.FrameRect().Width*0.82, w.FrameRect().Height/2)
		h.move(w.FrameRect().Width*0.92, w.FrameRect().Height/2)
		h.expect(w.High > before, "high %.0f did not move", w.High)
	}},
	"segmented": {Name: "segmented", W: 520, H: 160, Build: func() meui.Widget {
		w := widgets.NewSegmentedControl()
		w.SetItems("One", "Two", "Three")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.SegmentedControl)
		h.click(w.FrameRect().Width*0.75, w.FrameRect().Height/2)
		h.expect(w.Selected == 2, "selected %d", w.Selected)
	}},
	"skeleton": {Name: "skeleton", W: 420, H: 220, Build: func() meui.Widget {
		w := widgets.NewSkeleton()
		w.Lines = 4
		return w
	}, Run: func(h *Harness) {
		img := h.shot()
		if img == nil {
			return
		}
		bg := h.pixel(img, 2, 2)
		h.expect(h.inkPixels(img, h.widget.FrameRect(), bg) > 0, "skeleton did not paint")
	}},
	"splitbutton": {Name: "splitbutton", W: 520, H: 220, Build: func() meui.Widget {
		w := widgets.NewSplitButton()
		w.SetText("Deploy")
		w.Items = []string{"Staging", "Production"}
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.SplitButton)
		mainClicks := 0
		w.OnClick = func() { mainClicks++ }
		h.click(w.FrameRect().Width*0.4, w.FrameRect().Height/2)
		h.expect(mainClicks == 1, "main clicks=%d", mainClicks)
		h.click(w.FrameRect().Width-12, w.FrameRect().Height/2)
		h.expect(len(h.win.LayerManager.Layers) == 2, "split layers=%d", len(h.win.LayerManager.Layers))
		if len(h.win.LayerManager.Layers) == 2 {
			layer := h.win.LayerManager.Layers[1]
			if el, ok := layer.Widget.(interface{ OnMouseMove(float32, float32) }); ok {
				el.OnMouseMove(10, 16)
			}
			if el, ok := layer.Widget.(interface {
				OnMouseDown(float32, float32, int) bool
			}); ok {
				el.OnMouseDown(10, 16, 0)
			}
		}
	}},
	"stepper": {Name: "stepper", W: 600, H: 180, Build: func() meui.Widget {
		return widgets.NewStepper("A", "B", "C")
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.Stepper)
		h.click(w.FrameRect().Width/2, w.FrameRect().Height/2)
		h.expect(w.Current == 1, "step=%d", w.Current)
	}},
	"taginput": {Name: "taginput", W: 520, H: 160, Build: func() meui.Widget {
		w := widgets.NewTagInput()
		w.SetTags([]string{"one"})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.TagInput)
		h.click(100, 20)
		for _, r := range "two" {
			h.rune(r)
		}
		h.key(platform.KeyReturn, 0)
		h.expect(len(w.Tags()) == 2, "tags=%v", w.Tags())
	}},
	"transfer": {Name: "transfer", W: 700, H: 360, Build: func() meui.Widget {
		w := widgets.NewTransferList()
		w.Available = []string{"a", "b"}
		w.Chosen = []string{"c"}
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.TransferList)
		h.click(20, 40)
		h.click(w.FrameRect().Width/2, w.FrameRect().Height/2)
		h.expect(len(w.Chosen) == 2, "chosen=%v", w.Chosen)
	}},
	"validation": {Name: "validation", W: 520, H: 260, Build: func() meui.Widget {
		w := widgets.NewValidationSummary()
		w.SetErrors("One", "Two")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.ValidationSummary)
		got := -1
		w.OnSelect = func(i int) { got = i }
		h.click(30, 30)
		h.expect(got == 0, "validation row=%d", got)
	}},
}

func graphicsRect(x, y, w, h float32) graphics.Rect {
	return graphics.NewRect(x, y, w, h)
}
