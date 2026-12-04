package textshape

import "testing"

func TestVisualRunsReversesRTL(t *testing.T) {
	runs := []Run{{Text: "a", Direction: RTL, Level: 1}, {Text: "b", Direction: RTL, Level: 1}}
	got := VisualRuns(runs)
	if got[0].Text != "b" || got[1].Text != "a" {
		t.Fatalf("visual order = %q%q", got[0].Text, got[1].Text)
	}
}

func TestVisualRunsLeavesLTR(t *testing.T) {
	runs := []Run{{Text: "a", Level: 0}, {Text: "b", Level: 0}}
	got := VisualRuns(runs)
	if got[0].Text != "a" || got[1].Text != "b" {
		t.Fatalf("visual order = %q%q", got[0].Text, got[1].Text)
	}
}
