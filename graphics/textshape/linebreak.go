package textshape

import "github.com/go-text/typesetting/segmenter"

// LineBreakOffsets returns byte offsets where UAX #14 permits a line break,
// excluding the end of the string. It covers scripts without spaces as well as
// punctuation rules that a naive "break every rune" wrapper violates.
func LineBreakOffsets(text string) []int {
	if text == "" {
		return nil
	}
	var seg segmenter.Segmenter
	if err := seg.InitWithString(text); err != nil {
		return nil
	}
	var out []int
	it := seg.LineIterator()
	for it.Next() {
		line := it.Line()
		end := line.OffsetInBytes + line.LengthInBytes
		if end < len(text) {
			out = append(out, end)
		}
	}
	return out
}
