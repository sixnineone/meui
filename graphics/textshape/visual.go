package textshape

// VisualRuns reorders logical runs into left-to-right visual slots using the
// UAX #9 L2 reversal pass. Levels come from the bidi run output. A renderer
// then lays each run out in its slot; RTL glyphs inside a run are already in
// visual order.
func VisualRuns(runs []Run) []Run {
	out := append([]Run(nil), runs...)
	if len(out) < 2 {
		return out
	}
	maxLevel, minOdd := uint8(0), uint8(255)
	for _, r := range out {
		if r.Level > maxLevel {
			maxLevel = r.Level
		}
		if r.Level%2 == 1 && r.Level < minOdd {
			minOdd = r.Level
		}
	}
	if minOdd == 255 {
		return out
	}
	for level := int(maxLevel); level >= int(minOdd); level-- {
		for i := 0; i < len(out); {
			if int(out[i].Level) < level {
				i++
				continue
			}
			j := i
			for j < len(out) && int(out[j].Level) >= level {
				j++
			}
			for l, r := i, j-1; l < r; l, r = l+1, r-1 {
				out[l], out[r] = out[r], out[l]
			}
			i = j
		}
	}
	return out
}
