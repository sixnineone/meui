package meui

// NeedsPaint reports whether a frame would change pixels. It is the gate the
// platform loop uses to skip clear/draw/swap on an idle window; running
// animations keep it true.
func (w *Window) NeedsPaint() bool {
	if w == nil {
		return false
	}
	return w.needsRedraw || (w.panelToExpose != nil && w.panelToExpose.needsRedraw)
}

// MarkPainted clears redraw requests through the tree. The platform loop calls
// it after Paint has submitted a frame.
func (w *Window) MarkPainted() {
	if w == nil {
		return
	}
	w.clearDamage()
	clearRedraw(w)
	if w.panelToExpose != nil {
		clearRedraw(w.panelToExpose)
	}
}

func clearRedraw(w Widget) {
	if w == nil {
		return
	}
	if c, ok := w.(interface{ MarkClean() }); ok {
		c.MarkClean()
	}
	if c, ok := w.(interface{ Children() []Widget }); ok {
		for _, child := range c.Children() {
			clearRedraw(child)
		}
	}
}
