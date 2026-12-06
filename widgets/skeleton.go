package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// Skeleton draws static placeholder bars. It deliberately has no pulse timer;
// a host that wants motion can invalidate it explicitly.
type Skeleton struct {
	meui.BaseWidget
	Lines      int
	RowHeight  float32
	Gap        float32
	LineWidths []float32 // optional fractions 0..1, cycled
}

func NewSkeleton() *Skeleton {
	return &Skeleton{BaseWidget: *meui.NewBaseWidget(), Lines: 4, RowHeight: 12, Gap: 8}
}

func (s *Skeleton) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !s.Visible() {
		return
	}
	th := theme.DefaultTheme
	rh := s.RowHeight
	if rh <= 0 {
		rh = 12
	}
	gap := s.Gap
	if gap <= 0 {
		gap = 8
	}
	fill := th.SurfaceVariant
	if fill == 0 {
		fill = th.BorderSubtle
	}
	x := rect.X + 8
	for i := 0; i < s.Lines; i++ {
		y := rect.Y + 8 + float32(i)*(rh+gap)
		if y+rh > rect.Y+rect.Height {
			break
		}
		w := rect.Width - 16
		if len(s.LineWidths) > 0 {
			w *= s.LineWidths[i%len(s.LineWidths)]
		}
		catalogFill(canvas, graphics.NewRect(x, y, w, rh), rh/2, fill)
	}
}

func (s *Skeleton) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "progressbar", Label: "Loading", Bounds: s.FrameRect()}
}
