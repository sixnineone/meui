package widgets

// Saved state is deliberately a closed struct per widget: callers should not
// depend on map keys, and a shape change is a compile error at the restore site.

type hotFieldState struct {
	Text      string
	CursorPos int
	SelStart  int
	SelEnd    int
}

func (t *TextField) SaveState() any {
	return hotFieldState{Text: t.Text, CursorPos: t.CursorPos, SelStart: t.SelectStart, SelEnd: t.SelectEnd}
}

func (t *TextField) RestoreState(v any) bool {
	s, ok := v.(hotFieldState)
	if !ok {
		return false
	}
	t.Text = s.Text
	if s.CursorPos >= 0 && s.CursorPos <= len(t.Text) {
		t.CursorPos = s.CursorPos
	}
	t.SelectStart, t.SelectEnd = s.SelStart, s.SelEnd
	t.textCache = nil
	t.MarkForRedraw()
	return true
}

type hotAreaState struct {
	Value        string
	CursorLine   int
	CursorCol    int
	SelectStart  int
	SelectEnd    int
	ScrollOffset float32
}

func (t *TextArea) SaveState() any {
	return hotAreaState{Value: t.Value, CursorLine: t.CursorLine, CursorCol: t.CursorCol,
		SelectStart: t.SelectStart, SelectEnd: t.SelectEnd, ScrollOffset: t.ScrollOffset}
}

func (t *TextArea) RestoreState(v any) bool {
	s, ok := v.(hotAreaState)
	if !ok {
		return false
	}
	t.Value = s.Value
	t.CursorLine, t.CursorCol = s.CursorLine, s.CursorCol
	t.SelectStart, t.SelectEnd = s.SelectStart, s.SelectEnd
	t.ScrollOffset = s.ScrollOffset
	t.linesCache = nil
	t.MarkForRedraw()
	return true
}

type hotComboState struct {
	SelectedIndex int
}

func (c *ComboBox) SaveState() any { return hotComboState{SelectedIndex: c.SelectedIndex} }

func (c *ComboBox) RestoreState(v any) bool {
	s, ok := v.(hotComboState)
	if !ok {
		return false
	}
	c.SetSelectedIndex(s.SelectedIndex)
	return true
}

type hotListState struct {
	SelectedIndex int
	ScrollOffset  float32
}

func (l *ListView) SaveState() any {
	return hotListState{SelectedIndex: l.SelectedIndex, ScrollOffset: l.ScrollOffset}
}

func (l *ListView) RestoreState(v any) bool {
	s, ok := v.(hotListState)
	if !ok {
		return false
	}
	l.SetSelectedIndex(s.SelectedIndex)
	l.ScrollOffset = s.ScrollOffset
	l.MarkForRedraw()
	return true
}

type hotTabState struct {
	ActiveTab int
}

func (t *TabPanel) SaveState() any { return hotTabState{ActiveTab: t.activeTab} }

func (t *TabPanel) RestoreState(v any) bool {
	s, ok := v.(hotTabState)
	if !ok {
		return false
	}
	t.SetActiveTab(s.ActiveTab)
	return true
}

type scrollPaneState struct {
	V, H float32
}

func (s *ScrollPane) SaveState() any {
	st := scrollPaneState{}
	if s.VScroll != nil {
		st.V = s.VScroll.Value
	}
	if s.HScroll != nil {
		st.H = s.HScroll.Value
	}
	return st
}

func (s *ScrollPane) RestoreState(v any) bool {
	st, ok := v.(scrollPaneState)
	if !ok {
		return false
	}
	if s.VScroll != nil {
		s.VScroll.Value = st.V
	}
	if s.HScroll != nil {
		s.HScroll.Value = st.H
	}
	s.MarkForRedraw()
	return true
}

type collapsibleState struct {
	Collapsed bool
}

func (c *Collapsible) SaveState() any { return collapsibleState{Collapsed: c.collapsed} }

func (c *Collapsible) RestoreState(v any) bool {
	st, ok := v.(collapsibleState)
	if !ok {
		return false
	}
	c.collapsed = st.Collapsed
	c.MarkForRedraw()
	return true
}

type tableState struct {
	SelectedRows map[int]bool
	SelectedCol  int
	ScrollOffset float32
}

func (t *Table) SaveState() any {
	rows := make(map[int]bool, len(t.SelectedRows))
	for k, v := range t.SelectedRows {
		rows[k] = v
	}
	return tableState{SelectedRows: rows, SelectedCol: t.SelectedCol, ScrollOffset: t.ScrollOffset}
}

func (t *Table) RestoreState(v any) bool {
	s, ok := v.(tableState)
	if !ok {
		return false
	}
	t.SelectedRows = s.SelectedRows
	t.SelectedCol = s.SelectedCol
	t.ScrollOffset = s.ScrollOffset
	t.MarkForRedraw()
	return true
}
