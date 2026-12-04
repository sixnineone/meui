package widgets

import "testing"

func TestWidgetStateRoundTrip(t *testing.T) {
	tf := NewTextField()
	tf.Text, tf.CursorPos = "hello", 3
	saved := tf.SaveState()
	tf.Text, tf.CursorPos = "changed", 0
	if !tf.RestoreState(saved) || tf.Text != "hello" || tf.CursorPos != 3 {
		t.Fatalf("textfield restore = %q/%d", tf.Text, tf.CursorPos)
	}

	cb := NewComboBox()
	cb.SetOptions([]string{"a", "b"})
	cb.SetSelectedIndex(1)
	saved = cb.SaveState()
	cb.SetSelectedIndex(0)
	if !cb.RestoreState(saved) || cb.SelectedIndex != 1 {
		t.Fatalf("combo restore = %d", cb.SelectedIndex)
	}
}

func TestScrollAndCollapsibleState(t *testing.T) {
	sp := NewScrollPane()
	sp.VScroll = NewScrollBar()
	sp.VScroll.Value = 37
	saved := sp.SaveState()
	sp.VScroll.Value = 0
	if !sp.RestoreState(saved) || sp.VScroll.Value != 37 {
		t.Fatalf("scroll restore = %v", sp.VScroll.Value)
	}

	c := NewCollapsible()
	c.SetCollapsed(true)
	saved = c.SaveState()
	c.SetCollapsed(false)
	if !c.RestoreState(saved) || !c.collapsed {
		t.Fatal("collapsible restore failed")
	}
}

func TestTableStateRoundTrip(t *testing.T) {
	tab := NewTable()
	tab.SelectedRows = map[int]bool{2: true}
	tab.SelectedCol = 1
	tab.ScrollOffset = 12
	saved := tab.SaveState()
	tab.SelectedRows = nil
	tab.ScrollOffset = 0
	if !tab.RestoreState(saved) || !tab.SelectedRows[2] || tab.SelectedCol != 1 || tab.ScrollOffset != 12 {
		t.Fatalf("table restore = %#v/%d/%v", tab.SelectedRows, tab.SelectedCol, tab.ScrollOffset)
	}
}
