package main

import (
	"image"
	"time"

	"github.com/sixnineone/meui"
	chartwidgets "github.com/sixnineone/meui-widgets-charts"
	datawidgets "github.com/sixnineone/meui-widgets-data"
	devwidgets "github.com/sixnineone/meui-widgets-dev"
	richwidgets "github.com/sixnineone/meui-widgets-rich"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
	"github.com/sixnineone/meui/widgets"
)

var cases = map[string]Case{
	"breadcrumb": {Name: "breadcrumb", W: 520, H: 160, Build: func() meui.Widget {
		w := widgets.NewBreadcrumbBar()
		w.SetItems("Home", "Components", "Breadcrumb")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.BreadcrumbBar)
		w.SetSelected(0)
		w.SetFocused(true)
		h.key(platform.KeyRight, 0)
		h.expect(w.Selected() == 1, "right arrow selected %d", w.Selected())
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
	"pagination": {Name: "pagination", W: 520, H: 160, Build: func() meui.Widget {
		w := widgets.NewPagination()
		w.SetPages(10)
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.Pagination)
		w.SetFocused(true)
		h.key(platform.KeyRight, 0)
		h.expect(w.Page == 2, "page=%d", w.Page)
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
	"multiselect": {Name: "multiselect", W: 520, H: 260, Build: func() meui.Widget {
		w := widgets.NewMultiSelectComboBox("Owner", "Label", "Priority")
		return w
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
	"daterange": {Name: "daterange", W: 520, H: 380, Build: func() meui.Widget {
		return widgets.NewDateRangePicker()
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.DateRangePicker)
		w.SetFrameRect(graphics.NewRect(40, 40, 320, 280))
		h.click(60, 110)
		h.click(100, 110)
		h.expect(w.HasStart && w.HasEnd, "start=%v end=%v", w.HasStart, w.HasEnd)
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
	"notification": {Name: "notification", W: 620, H: 360, Build: func() meui.Widget {
		w := widgets.NewNotificationCenter()
		w.Push("Build", "Done", "success")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.NotificationCenter)
		h.click(w.FrameRect().Width-12, 18)
		h.expect(len(w.Notifications) == 0, "notifications=%d", len(w.Notifications))
	}},
	"stepper": {Name: "stepper", W: 600, H: 180, Build: func() meui.Widget {
		return widgets.NewStepper("A", "B", "C")
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.Stepper)
		h.click(w.FrameRect().Width/2, w.FrameRect().Height/2)
		h.expect(w.Current == 1, "step=%d", w.Current)
	}},
	"property": {Name: "property", W: 520, H: 260, Build: func() meui.Widget {
		w := datawidgets.NewPropertyGrid()
		w.SetProperties([]datawidgets.Property{{Name: "Env", Value: "dev", Kind: "choice", Options: []string{"dev", "prod"}, Editable: true}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*datawidgets.PropertyGrid)
		h.click(200, 30)
		h.expect(w.Properties[0].Value == "prod", "value=%q", w.Properties[0].Value)
	}},
	"tree": {Name: "tree", W: 520, H: 260, Build: func() meui.Widget {
		w := datawidgets.NewTreeTable("Name")
		w.SetRoots([]*datawidgets.TreeTableNode{{Label: "root", Children: []*datawidgets.TreeTableNode{{Label: "child"}}}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*datawidgets.TreeTable)
		h.click(12, 30)
		h.expect(len(w.Roots) == 1 && w.Roots[0].Expanded, "tree did not expand")
	}},
	"filter": {Name: "filter", W: 620, H: 180, Build: func() meui.Widget {
		w := datawidgets.NewFilterBar()
		w.SetFilters([]datawidgets.Filter{{Field: "Status", Operator: "is", Value: "Open"}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*datawidgets.FilterBar)
		cb := w.ChipBounds(0)
		h.click(cb.X+cb.Width-5, cb.Y+10)
		h.expect(len(w.Filters) == 0, "filters=%d", len(w.Filters))
	}},
	"spreadsheet": {Name: "spreadsheet", W: 620, H: 360, Build: func() meui.Widget {
		w := datawidgets.NewSpreadsheet(5, 4)
		w.SetCell(0, 0, "service")
		return w
	}, Run: func(h *Harness) {
		h.click(60, 40)
		if img := h.shot(); img != nil {
			visualSpreadsheet(h, img)
		}
	}, Visual: visualSpreadsheet},
	"diff": {Name: "diff", W: 620, H: 300, Build: func() meui.Widget {
		w := devwidgets.NewDiffViewer()
		w.SetDiff("a\nb\n", "a\nB\n")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*devwidgets.DiffViewer)
		h.click(40, 40)
		h.expect(w.Selected >= 0, "diff selected=%d", w.Selected)
	}},
	"log": {Name: "log", W: 620, H: 300, Build: func() meui.Widget {
		w := devwidgets.NewLogViewer()
		w.Terminal = true
		w.Append("ready", devwidgets.LogInfo)
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*devwidgets.LogViewer)
		got := ""
		w.OnCommand = func(s string) { got = s }
		h.click(20, h.widget.FrameRect().Height-10)
		for _, r := range "ls" {
			h.rune(r)
		}
		h.key(platform.KeyReturn, 0)
		h.expect(got == "ls", "command=%q", got)
	}},
	"filetree": {Name: "filetree", W: 620, H: 300, Build: func() meui.Widget {
		w := devwidgets.NewFileTree()
		w.SetRoots([]*devwidgets.FileNode{{Name: "src", Dir: true}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*devwidgets.FileTree)
		h.click(12, 10)
		h.expect(w.Roots[0].Expanded, "file tree did not expand")
	}},
	"pie": {Name: "pie", W: 620, H: 380, Build: func() meui.Widget {
		w := chartwidgets.NewPieChart()
		w.Slices = []chartwidgets.PieSlice{{Label: "api", Value: 60}, {Label: "worker", Value: 25}, {Label: "cron", Value: 15}}
		w.Donut = true
		return w
	}, Run: func(h *Harness) {
		if img := h.shot(); img != nil {
			visualPie(h, img)
		}
	}, Visual: visualPie},
	"line": {Name: "line", W: 620, H: 320, Build: func() meui.Widget {
		w := chartwidgets.NewLineChart()
		w.SetSeries(chartwidgets.Series{Values: []float64{1, 3, 2, 5}}, chartwidgets.Series{Values: []float64{2, 1, 4, 3}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*chartwidgets.LineChart)
		selected := -1
		w.OnSelect = func(s, i int) { selected = i }
		h.move(w.FrameRect().Width*0.7, w.FrameRect().Height/2)
		h.key(platform.KeyRight, 0)
		h.expect(selected >= 0, "line keyboard selection missing")
	}},
	"heatmap": {Name: "heatmap", W: 500, H: 320, Build: func() meui.Widget {
		w := chartwidgets.NewHeatmap()
		w.Values = [][]float64{{1, 2}, {3, 4}}
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*chartwidgets.Heatmap)
		got := false
		w.OnSelect = func(r, c int) { got = true }
		h.click(30, 30)
		h.expect(got, "heatmap click")
	}},
	"gantt": {Name: "gantt", W: 700, H: 260, Build: func() meui.Widget {
		w := chartwidgets.NewGantt()
		w.Tasks = []chartwidgets.GanttTask{{Name: "Design", Start: 0, End: 5}, {Name: "Build", Start: 4, End: 10}}
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*chartwidgets.Gantt)
		got := false
		w.OnSelect = func(i int) { got = true }
		h.click(200, 40)
		h.expect(got, "gantt click")
	}},
	"graph": {Name: "graph", W: 520, H: 360, Build: func() meui.Widget {
		w := chartwidgets.NewGraphView()
		w.Nodes = []chartwidgets.GraphNode{{Label: "a", X: 0.2, Y: 0.3}, {Label: "b", X: 0.7, Y: 0.6}}
		w.Edges = []chartwidgets.GraphEdge{{From: 0, To: 1}}
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*chartwidgets.GraphView)
		got := false
		w.OnSelect = func(i int) { got = true }
		h.click(w.FrameRect().Width*0.2, w.FrameRect().Height*0.3)
		h.expect(got, "graph click")
	}},
	"richtext": {Name: "richtext", W: 620, H: 300, Build: func() meui.Widget {
		w := richwidgets.NewRichTextEditor()
		w.SetText("hello world")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*richwidgets.RichTextEditor)
		h.click(40, 10)
		h.rune('!')
		h.expect(len(w.Text) > len("hello world"), "text=%q", w.Text)
	}},
	"kanban": {Name: "kanban", W: 700, H: 360, Build: func() meui.Widget {
		w := richwidgets.NewKanban()
		w.SetColumns([]richwidgets.KanbanColumn{{Title: "Todo", Cards: []richwidgets.KanbanCard{{Title: "A"}}}, {Title: "Done"}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*richwidgets.Kanban)
		h.down(20, 40)
		h.move(w.FrameRect().Width-80, 40)
		h.up(w.FrameRect().Width-80, 40)
		h.expect(len(w.Columns[1].Cards) == 1, "kanban columns=%+v", w.Columns)
	}},
	"scheduler": {Name: "scheduler", W: 760, H: 360, Build: func() meui.Widget {
		w := richwidgets.NewScheduler()
		w.Events = []richwidgets.SchedulerEvent{{Day: 1, Start: 9, End: 10, Title: "Standup"}}
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*richwidgets.Scheduler)
		got := false
		w.OnSelect = func(i int) { got = true }
		h.click(150, 60)
		h.expect(got, "scheduler click")
	}},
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
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

var _ = time.Now
var _ = theme.DefaultTheme

func visualPie(h *Harness, img image.Image) {
	fr := h.widget.FrameRect()
	cx := float32(fr.X) + fr.Width*0.36
	cy := float32(fr.Y) + fr.Height/2
	radius := minf(fr.Width*0.28, fr.Height*0.38)
	corner := h.pixel(img, int(cx-radius+3), int(cy-radius+3))
	bg := h.pixel(img, 2, 2)
	h.expect(corner == bg, "pie bounding-box corner is %v, want background %v", corner, bg)
	hole := h.pixel(img, int(cx), int(cy))
	h.expect(hole == bg, "pie donut hole is %v, want background %v", hole, bg)
}

func visualSpreadsheet(h *Harness, img image.Image) {
	w, ok := h.widget.(*datawidgets.Spreadsheet)
	if !ok {
		return
	}
	fr := w.FrameRect()
	selected := h.pixel(img, int(fr.X)+int(w.HeaderW)+80, int(fr.Y)+int(w.HeaderH)+5)
	header := h.pixel(img, int(fr.X)+int(w.HeaderW)+80, int(fr.Y)+8)
	h.expect(selected != header, "spreadsheet selection wash equals header (%v)", selected)
}

func init() {
	cases["skeleton"] = Case{Name: "skeleton", W: 420, H: 220, Build: func() meui.Widget {
		w := widgets.NewSkeleton()
		w.Lines = 4
		return w
	}, Run: func(h *Harness) {
		img := h.shot()
		if img == nil {
			return
		}
		bg := h.pixel(img, 2, 2)
		bar := h.pixel(img, 100, 52)
		h.expect(bar != bg, "skeleton bar is background %v", bar)
	}}
	cases["formfield"] = Case{Name: "formfield", W: 520, H: 260, Build: func() meui.Widget {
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
	}}
	cases["validation"] = Case{Name: "validation", W: 520, H: 260, Build: func() meui.Widget {
		w := widgets.NewValidationSummary()
		w.SetErrors("One", "Two")
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*widgets.ValidationSummary)
		got := -1
		w.OnSelect = func(i int) { got = i }
		h.click(30, 30)
		h.expect(got == 0, "validation row=%d", got)
	}}
	cases["querybuilder"] = Case{Name: "querybuilder", W: 620, H: 220, Build: func() meui.Widget {
		return datawidgets.NewQueryBuilder()
	}, Run: func(h *Harness) {
		w := h.widget.(*datawidgets.QueryBuilder)
		h.click(30, 15)
		h.click(180, 15)
		h.click(300, 15)
		for _, r := range "open" {
			h.rune(r)
		}
		h.expect(w.Value == "open", "query value=%q", w.Value)
	}}
	cases["candlestick"] = Case{Name: "candlestick", W: 620, H: 360, Build: func() meui.Widget {
		w := chartwidgets.NewCandlestickChart()
		w.Candles = []chartwidgets.Candle{{1, 2, 0.5, 1.5}, {1.5, 3, 1, 2.8}}
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*chartwidgets.CandlestickChart)
		got := false
		w.OnSelect = func(i int) { got = true }
		h.key(platform.KeyRight, 0)
		h.expect(got, "candlestick keyboard selection")
	}}
	cases["sparkline"] = Case{Name: "sparkline", W: 420, H: 180, Build: func() meui.Widget {
		w := chartwidgets.NewSparkline()
		w.Values = []float64{1, 3, 2, 5}
		return w
	}, Run: func(h *Harness) {
		img := h.shot()
		if img == nil {
			return
		}
		bg := h.pixel(img, 2, 2)
		h.expect(h.inkPixels(img, h.widget.FrameRect(), bg) > 0, "sparkline did not paint")
	}}
	cases["area"] = Case{Name: "area", W: 620, H: 340, Build: func() meui.Widget {
		w := chartwidgets.NewAreaChart()
		w.SetSeries(chartwidgets.Series{Values: []float64{1, 4, 2, 6}})
		return w
	}, Run: func(h *Harness) {
		w := h.widget.(*chartwidgets.AreaChart)
		got := false
		w.OnSelect = func(s, i int) { got = true }
		h.key(platform.KeyRight, 0)
		h.expect(got, "area keyboard selection")
	}}
}
