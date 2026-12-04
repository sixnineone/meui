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
