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
