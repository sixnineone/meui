package widgets

import (
	"fmt"
	"math"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/pathop"
	"github.com/sixnineone/meui/platform"
)

// DelegateListView hosts one custom widget per model item. It is the
// model/delegate half of ListView: the view owns scrolling, touch arbitration
// and selection, while the delegate owns the row's appearance and content.
//
// Rows are built lazily for the visible range and released when they leave it;
// a large model therefore does not build a widget for every item. Row height is
// uniform (the delegate's authored height), which keeps the scroll geometry
// exact without measuring every row up front.
type DelegateListView struct {
	*meui.BaseContainer

	Items         []interface{}
	Delegate      func(index int, item interface{}) meui.Widget
	RowHeight     float32
	SelectedIndex int
	SelectedKey   string

	MultiSelect    bool
	OnItemSelected func(index int, item interface{})

	ScrollOffset float32
	host         *ScrollbarHost
	VScroll      *ScrollBar

	rows                         map[int]meui.Widget
	selected                     map[int]bool
	shiftAnchor                  int
	lastBuildStart, lastBuildEnd int

	pressActive bool
	panning     bool
	pressX      float32
	pressY      float32
	pressIndex  int
	dragLastY   float32
	lastPanAt   time.Time
	velSmoothed float32
	flingActive bool
	flingGen    int
	flingVel    float32
	flingTravel float32
	flingLimit  float32
	pan         meui.PanRecognizer
	fling       meui.Fling
	tickOff     func()
}

// NewDelegateListView returns an empty delegate list.
func NewDelegateListView() *DelegateListView {
	l := &DelegateListView{
		BaseContainer: &meui.BaseContainer{BaseWidget: *meui.NewBaseWidget()},
		RowHeight:     56,
		SelectedIndex: -1,
		rows:          make(map[int]meui.Widget),
		selected:      make(map[int]bool),
		shiftAnchor:   -1,
	}
	l.host = NewScrollbarHost()
	l.host.ShowH = false
	l.VScroll = l.host.VScroll
	l.VScroll.SetParent(l)
	l.host.SetOnChange(func() {
		_, offY := l.host.Offsets()
		l.ScrollOffset = offY
		l.lastBuildStart, l.lastBuildEnd = -1, -1
		l.MarkForRedraw()
	})
	return l
}

func (l *DelegateListView) SetModel(items []interface{}) *DelegateListView {
	l.Items = items
	l.SelectedIndex = -1
	l.SelectedKey = ""
	l.selected = make(map[int]bool)
	l.releaseRows()
	l.lastBuildStart, l.lastBuildEnd = -1, -1
	l.host.SetOffsets(0, 0)
	l.MarkForRedraw()
	return l
}

func (l *DelegateListView) SetDelegate(fn func(index int, item interface{}) meui.Widget) *DelegateListView {
	l.Delegate = fn
	l.releaseRows()
	l.lastBuildStart, l.lastBuildEnd = -1, -1
	l.MarkForRedraw()
	return l
}

func (l *DelegateListView) SetRowHeight(h float32) *DelegateListView {
	if h > 0 {
		l.RowHeight = h
		l.lastBuildStart, l.lastBuildEnd = -1, -1
		l.MarkForRedraw()
	}
	return l
}

func (l *DelegateListView) SetOnItemSelected(fn func(index int, item interface{})) *DelegateListView {
	l.OnItemSelected = fn
	return l
}

// SelectedID returns the stable model id under the current selection, when the
// records carry one.
func (l *DelegateListView) SelectedID() string { return l.SelectedKey }

func (l *DelegateListView) itemKey(index int) string {
	if index < 0 || index >= len(l.Items) {
		return ""
	}
	if m, ok := l.Items[index].(map[string]interface{}); ok {
		if v, ok := m["id"]; ok {
			return fmt.Sprint(v)
		}
	}
	return fmt.Sprintf("#%d", index)
}

func (l *DelegateListView) releaseRows() {
	for _, row := range l.rows {
		for i, ch := range l.Children() {
			if ch == row {
				l.BaseContainer.RemoveChild(i)
				break
			}
		}
	}
	l.rows = make(map[int]meui.Widget)
}

func (l *DelegateListView) rowAt(index int) meui.Widget {
	if row := l.rows[index]; row != nil {
		return row
	}
	if l.Delegate == nil || index < 0 || index >= len(l.Items) {
		return nil
	}
	row := l.Delegate(index, l.Items[index])
	if row == nil {
		return nil
	}
	l.rows[index] = row
	l.BaseContainer.AddChild(row)
	l.applyRowSelection(index, row)
	return row
}

func (l *DelegateListView) setRowFrame(index int, row meui.Widget, width float32) {
	if row == nil {
		return
	}
	y := float32(index)*l.RowHeight - l.ScrollOffset
	row.SetFrameRect(graphics.NewRect(0, y, width, l.RowHeight))
}

func (l *DelegateListView) applyRowSelection(index int, row meui.Widget) {
	selected := index == l.SelectedIndex || (l.MultiSelect && l.selected[index])
	if s, ok := row.(interface{ SetSelected(bool) }); ok {
		s.SetSelected(selected)
	} else if b, ok := row.(interface {
		SetBoundProperty(string, interface{})
	}); ok {
		b.SetBoundProperty("selected", selected)
	}
}

func (l *DelegateListView) applyAllSelection() {
	for i, row := range l.rows {
		l.applyRowSelection(i, row)
	}
}

func (l *DelegateListView) maxScroll() float32 {
	max := float32(len(l.Items))*l.RowHeight - l.FrameRect().Height
	if max < 0 {
		max = 0
	}
	return max
}

func (l *DelegateListView) ensureRange(width, height float32) {
	if len(l.Items) == 0 || l.RowHeight <= 0 || height <= 0 {
		return
	}
	first := int(l.ScrollOffset / l.RowHeight)
	if first < 0 {
		first = 0
	}
	last := int((l.ScrollOffset+height)/l.RowHeight) + 1
	if last > len(l.Items) {
		last = len(l.Items)
	}
	// One row of buffer on either side keeps a fast drag from showing a blank
	// edge while the next delegate is built.
	buildFirst, buildLast := first-1, last+1
	if buildFirst < 0 {
		buildFirst = 0
	}
	if buildLast > len(l.Items) {
		buildLast = len(l.Items)
	}
	for i := buildFirst; i < buildLast; i++ {
		if row := l.rowAt(i); row != nil {
			l.setRowFrame(i, row, width)
		}
	}
	for i, row := range l.rows {
		if i < buildFirst || i >= buildLast {
			for ci, ch := range l.Children() {
				if ch == row {
					l.BaseContainer.RemoveChild(ci)
					break
				}
			}
			delete(l.rows, i)
		}
	}
	l.lastBuildStart, l.lastBuildEnd = buildFirst, buildLast
}

func (l *DelegateListView) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !l.Visible() || len(l.Items) == 0 || l.Delegate == nil {
		return
	}
	if rect.Width <= 0 || rect.Height <= 0 {
		return
	}
	l.host.SetExtents(rect.Width, float32(len(l.Items))*l.RowHeight, rect.Width, rect.Height)
	l.host.LayoutBars(rect.Width, rect.Height)
	_, l.ScrollOffset = l.host.Offsets()

	canvas.Save()
	canvas.ClipRect(graphics.NewRect(rect.X, rect.Y, rect.Width, rect.Height), pathop.Intersect, false)
	canvas.Translate(rect.X, rect.Y)
	l.ensureRange(rect.Width, rect.Height)
	for i := l.lastBuildStart; i < l.lastBuildEnd; i++ {
		row := l.rows[i]
		if row == nil {
			continue
		}
		y := float32(i)*l.RowHeight - l.ScrollOffset
		if y >= rect.Height || y+l.RowHeight <= 0 {
			continue
		}
		canvas.Save()
		canvas.Translate(0, y)
		canvas.ClipRect(graphics.NewRect(0, 0, rect.Width, l.RowHeight), pathop.Intersect, false)
		// Rows are built once and reused as the viewport scrolls; re-assert
		// the row frame every paint so a delegate cannot keep a stale rect.
		row.SetFrameRect(graphics.NewRect(0, 0, rect.Width, l.RowHeight))
		if v, ok := row.(interface{ ValidateLayout() }); ok {
			v.ValidateLayout()
		}
		row.Paint(canvas, graphics.NewRect(0, 0, rect.Width, l.RowHeight))
		canvas.Restore()
	}
	canvas.Restore()
	l.host.PaintBars(canvas)
}

// OwnsPressAt makes the delegate list the pointer owner for presses inside it,
// so dragging a custom row scrolls the list and never changes selection.
func (l *DelegateListView) OwnsPressAt(x, y float32) bool {
	return l.Enabled() && l.ContainsPoint(x, y)
}

func (l *DelegateListView) indexAt(y float32) int {
	if l.RowHeight <= 0 {
		return -1
	}
	index := int((y + l.ScrollOffset) / l.RowHeight)
	if index < 0 || index >= len(l.Items) {
		return -1
	}
	return index
}

func (l *DelegateListView) OnMouseDown(x, y float32, button int) bool {
	if !l.Enabled() {
		return false
	}
	frame := l.FrameRect()
	if l.host.HandleMouseDown(frame.Width, frame.Height, x, y, button) {
		return true
	}
	l.stopFling()
	l.host.StopSpringBack()
	l.host.BeginUserDrag()
	l.pressActive = true
	l.panning = false
	l.pressX, l.pressY = x, y
	l.pressIndex = l.indexAt(y)
	l.dragLastY = y
	l.pan.Reset(x, y, time.Now())
	l.lastPanAt = time.Now()
	l.velSmoothed = 0
	return true
}

// SetScrollPhysics sets the edge behaviour for user drags
// (meui.ClampingScrollPhysics / BouncingScrollPhysics). Default clamping.
func (l *DelegateListView) SetScrollPhysics(p meui.ScrollPhysics) *DelegateListView {
	l.host.SetPhysics(p)
	l.MarkForRedraw()
	return l
}

// scrollBy applies a user-drag delta through the scroll physics.
func (l *DelegateListView) scrollBy(dy float32) (float32, float32) {
	usedX, usedY, _, _ := l.host.ApplyUserDrag(0, dy)
	return usedX, usedY
}

// flingScrollBy applies a fling delta with hard clamping.
func (l *DelegateListView) flingScrollBy(dy float32) (float32, float32) {
	offX, offY := l.host.Offsets()
	l.host.SetOffsets(offX, offY+dy)
	nx, ny := l.host.Offsets()
	return nx - offX, ny - offY
}

func (l *DelegateListView) handoff(dy float32) {
	if dy == 0 {
		return
	}
	if outer := ancestorScrollPane(l); outer != nil {
		outer.host.NoteExternalDrag(true)
		outer.scrollBy(0, dy)
		outer.host.NoteExternalDrag(false)
		if outer.host.EndUserDrag() {
			outer.host.StartSpringBack()
		}
	}
}

func (l *DelegateListView) OnMouseMove(x, y float32) {
	if !l.Enabled() {
		return
	}
	if l.VScroll.dragging {
		l.host.HandleMouseMove(x, y)
		return
	}
	if l.pressActive {
		if !l.panning {
			dx, dy := x-l.pressX, y-l.pressY
			if dx*dx+dy*dy > 64 {
				l.panning = true
				l.pressIndex = -1
				l.pan.Axis = 2
				l.pan.Active = true
				l.pan.LastX, l.pan.LastY = x, y
				l.lastPanAt = time.Now()
				l.velSmoothed = 0
				usedX, usedY := l.scrollBy(l.pressY - y)
				_ = usedX
				l.handoff((l.pressY - y) - usedY)
				l.dragLastY = y
				return
			}
		}
		if l.panning {
			now := time.Now()
			_, _, dy := l.pan.Update(x, y, now, meui.TouchSlop)
			l.lastPanAt = now
			l.dragLastY = y
			usedX, usedY := l.scrollBy(dy)
			_ = usedX
			l.handoff(dy - usedY)
		}
	}
}

func (l *DelegateListView) OnMouseUp(x, y float32, button int) bool {
	if l.VScroll.dragging {
		l.host.HandleMouseUp(x, y, button)
		return true
	}
	if l.panning {
		l.panning = false
		l.pressActive = false
		_, vy := l.pan.Velocity()
		l.velSmoothed = vy
		if _, oy := l.host.Overscroll(); oy != 0 {
			if l.host.EndUserDrag() {
				l.host.StartSpringBack()
			}
		} else {
			l.startFling(vy)
			l.host.EndUserDrag()
		}
		return true
	}
	if !l.pressActive {
		return false
	}
	l.pressActive = false
	l.host.EndUserDrag()
	index := l.pressIndex
	if index < 0 || !l.ContainsPoint(x, y) {
		return true
	}
	l.selectRow(index, l.Modifiers())
	return true
}

func (l *DelegateListView) selectRow(index int, mod platform.Modifiers) {
	if index < 0 || index >= len(l.Items) {
		return
	}
	l.SelectedIndex = index
	l.SelectedKey = l.itemKey(index)
	if l.MultiSelect {
		if mod.ControlDown() {
			if l.selected[index] {
				delete(l.selected, index)
			} else {
				l.selected[index] = true
				l.shiftAnchor = index
			}
		} else if mod.ShiftDown() && l.shiftAnchor >= 0 {
			start, end := l.shiftAnchor, index
			if start > end {
				start, end = end, start
			}
			l.selected = make(map[int]bool)
			for i := start; i <= end; i++ {
				l.selected[i] = true
			}
		} else {
			l.selected = make(map[int]bool)
			l.selected[index] = true
			l.shiftAnchor = index
		}
	}
	l.applyAllSelection()
	l.MarkForRedraw()
	if l.OnItemSelected != nil {
		l.OnItemSelected(index, l.Items[index])
	}
}

func (l *DelegateListView) CancelPress() {
	l.stopFling()
	l.host.StopSpringBack()
	l.host.EndUserDrag()
	l.pressActive = false
	l.panning = false
	if l.VScroll.dragging {
		l.host.HandleMouseUp(0, 0, 0)
	}
}

func (l *DelegateListView) stopFling() {
	l.flingActive = false
	l.flingGen++
	l.fling.Stop()
	if l.tickOff != nil {
		l.tickOff()
		l.tickOff = nil
	}
}

func (l *DelegateListView) startFling(vel float32) {
	if math.Abs(float64(vel)) < 300 || !flingVelocityIsFresh(l.lastPanAt) {
		return
	}
	l.flingActive = true
	l.flingVel = vel
	l.flingTravel = 0
	l.flingLimit = flingDistanceLimit(l, l.FrameRect().Height)
	l.flingGen++
	l.fling.Start(-vel, meui.DefaultFlingConfig(l.FrameRect().Height))
	if l.tickOff == nil {
		l.tickOff = meui.DefaultTicker.Subscribe(l.flingTick)
	}
	meui.EnsureTickerFrame()
}

func (l *DelegateListView) flingStep(gen int) {
	if gen != l.flingGen {
		return
	}
	l.flingTick(16 * time.Millisecond)
}

func (l *DelegateListView) flingTick(dt time.Duration) {
	if !l.flingActive {
		return
	}
	delta := l.fling.Step(dt)
	l.flingVel = l.fling.Velocity()
	if delta == 0 || !l.fling.Active() {
		l.stopFling()
		l.MarkForRedraw()
		return
	}
	usedX, usedY := l.flingScrollBy(delta)
	_ = usedX
	l.handoff(delta - usedY)
	l.flingTravel += float32(math.Abs(float64(delta)))
	l.MarkForRedraw()
}

// ScrollToIndex// ScrollToIndex brings an item into view and selects it.
func (l *DelegateListView) ScrollToIndex(index int) *DelegateListView {
	if index < 0 || index >= len(l.Items) {
		return l
	}
	top := float32(index) * l.RowHeight
	bottom := top + l.RowHeight
	h := l.FrameRect().Height
	if top < l.ScrollOffset {
		l.host.SetOffsets(0, top)
	} else if bottom > l.ScrollOffset+h {
		l.host.SetOffsets(0, bottom-h)
	}
	l.selectRow(index, 0)
	return l
}

func (l *DelegateListView) SetBoundProperty(propName string, value interface{}) {
	switch propName {
	case "model":
		if arr, ok := value.([]interface{}); ok {
			l.SetModel(arr)
		}
	case "currentIndex":
		if f, ok := value.(float64); ok {
			l.ScrollToIndex(int(f))
		}
	case "rowHeight", "itemHeight":
		if f, ok := value.(float64); ok {
			l.SetRowHeight(float32(f))
		}
	case "scrollPhysics", "Physics":
		if str, ok := value.(string); ok {
			if phys, ok := scrollPhysicsFromName(str); ok {
				l.SetScrollPhysics(phys)
			}
		}
	case "multiSelect", "multiSelectionEnabled":
		if b, ok := value.(bool); ok {
			l.MultiSelect = b
		}
	}
}
