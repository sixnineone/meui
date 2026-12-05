package widgets

import (
	"fmt"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// DateRangePicker is a compact month grid that selects a start and end day.
// The first click establishes the start; the second establishes the end.
type DateRangePicker struct {
	meui.BaseWidget
	Start, End       time.Time
	HasStart, HasEnd bool
	OnChange         func(start, end time.Time)
	year             int
	month            time.Month
	selecting        bool
	hoverDay         int
}

func NewDateRangePicker() *DateRangePicker {
	now := time.Now()
	d := &DateRangePicker{BaseWidget: *meui.NewBaseWidget(), year: now.Year(), month: now.Month(), hoverDay: -1}
	d.SetTabIndex(0)
	return d
}

func (d *DateRangePicker) SetRange(start, end time.Time) *DateRangePicker {
	d.Start, d.End = start, end
	d.HasStart, d.HasEnd = !start.IsZero(), !end.IsZero()
	d.selecting = d.HasStart && !d.HasEnd
	if d.HasStart {
		d.year, d.month = start.Year(), start.Month()
	}
	d.MarkForRedraw()
	return d
}

func (d *DateRangePicker) dayRect(day int) graphics.Rect {
	r := graphics.NewRect(0, 0, d.FrameRect().Width, d.FrameRect().Height)
	cellW := (r.Width - 16) / 7
	cellH := float32(28)
	first := time.Date(d.year, d.month, 1, 0, 0, 0, 0, time.Local)
	offset := int(first.Weekday())
	row := (offset + day - 1) / 7
	col := (offset + day - 1) % 7
	return graphics.NewRect(r.X+8+float32(col)*cellW, r.Y+62+float32(row)*cellH, cellW, cellH)
}

func (d *DateRangePicker) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !d.Visible() {
		return
	}
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeSmall, false)
	hf := catalogFont(th.FontSizeSmall, true)
	title := time.Date(d.year, d.month, 1, 0, 0, 0, 0, time.Local).Format("January 2006")
	catalogText(canvas, title, rect.X+8, rect.Y+6+hf.Baseline(), hf, th.TextPrimary)
	catalogText(canvas, "‹", rect.X+rect.Width-58, rect.Y+5+hf.Baseline(), hf, th.TextSecondary)
	catalogText(canvas, "›", rect.X+rect.Width-28, rect.Y+5+hf.Baseline(), hf, th.TextSecondary)
	labels := []string{"S", "M", "T", "W", "T", "F", "S"}
	for i, s := range labels {
		catalogText(canvas, s, rect.X+10+float32(i)*(rect.Width-16)/7, rect.Y+38+f.Baseline(), f, th.TextSecondary)
	}
	days := time.Date(d.year, d.month+1, 0, 0, 0, 0, 0, time.Local).Day()
	for day := 1; day <= days; day++ {
		r := d.dayRect(day)
		t := time.Date(d.year, d.month, day, 0, 0, 0, 0, time.Local)
		inRange := d.HasStart && d.HasEnd && !t.Before(d.Start) && !t.After(d.End)
		if inRange {
			catalogFill(canvas, r, 0, th.SelectedWash)
		}
		if (d.HasStart && sameDay(t, d.Start)) || (d.HasEnd && sameDay(t, d.End)) {
			catalogFill(canvas, graphics.NewRect(r.X+4, r.Y+2, r.Width-8, r.Height-4), 3, th.Primary)
		}
		ink := th.TextPrimary
		if (d.HasStart && sameDay(t, d.Start)) || (d.HasEnd && sameDay(t, d.End)) {
			ink = th.OnAccent
			if ink == 0 {
				ink = 0xFFFFFFFF
			}
		}
		txt := fmt.Sprintf("%d", day)
		tw := f.SimpleWidth(txt)
		catalogText(canvas, txt, r.X+(r.Width-tw)/2, r.Y+(r.Height-f.LineHeight())/2+f.Baseline(), f, ink)
	}
	if d.Focused() {
		catalogStroke(canvas, rect, 4, th.BorderFocused, 1)
	}
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func (d *DateRangePicker) OnMouseDown(x, y float32, button int) bool {
	if !d.Enabled() || button != 0 {
		return false
	}
	r := d.FrameRect()
	if y < r.Y+30 {
		if x > r.X+r.Width-36 {
			d.month++
			if d.month > 12 {
				d.month = 1
				d.year++
			}
		} else if x > r.X+r.Width-64 {
			d.month--
			if d.month < 1 {
				d.month = 12
				d.year--
			}
		}
		d.MarkForRedraw()
		return true
	}
	days := time.Date(d.year, d.month+1, 0, 0, 0, 0, 0, time.Local).Day()
	for day := 1; day <= days; day++ {
		dr := d.dayRect(day)
		if x >= dr.X && x <= dr.X+dr.Width && y >= dr.Y && y <= dr.Y+dr.Height {
			t := time.Date(d.year, d.month, day, 0, 0, 0, 0, time.Local)
			d.SetFocused(true)
			if !d.selecting {
				d.Start, d.HasStart = t, true
				d.End, d.HasEnd = time.Time{}, false
				d.selecting = true
			} else {
				if t.Before(d.Start) {
					d.Start, d.End = t, d.Start
				} else {
					d.End = t
				}
				d.HasEnd = true
				d.selecting = false
				if d.OnChange != nil {
					d.OnChange(d.Start, d.End)
				}
			}
			d.MarkForRedraw()
			return true
		}
	}
	return false
}

func (d *DateRangePicker) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyLeft:
		d.month--
	case platform.KeyRight:
		d.month++
	default:
		return false
	}
	if d.month < 1 {
		d.month = 12
		d.year--
	}
	if d.month > 12 {
		d.month = 1
		d.year++
	}
	d.MarkForRedraw()
	return true
}

func (d *DateRangePicker) Focusable() bool { return d.Enabled() }

func (d *DateRangePicker) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "group", Label: "Date range", Bounds: d.FrameRect(), Focusable: true}
}
