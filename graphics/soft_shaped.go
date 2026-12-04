package graphics

import (
	"image"
	"math"
	"sync"

	"github.com/golang/freetype/raster"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// This file is the software renderer's glyph-ID path. It exists so shaped text
// is not a GL-only experiment: the same PositionedGlyphs walk feeds both
// backends, and the software baseline can exercise the same Arabic/Bidi corpus.
// It is still gated while the layout default is evaluated.

type shapedGlyphKey struct {
	face  *truetype.Font
	index uint16
	em    int32
}

type shapedGlyphMask struct {
	alpha *image.Alpha
	x0    int // left edge relative to the pen
	y1    int // baseline row; top is y=0 after mapping
}

var shapedGlyphMasks sync.Map

func (d *softDevice) drawShapedString(text string, x, y float32, f Font, p *Paint) bool {
	if !ShouldShapeText(text) || f == nil || f.face == nil || len(f.Source()) == 0 {
		return false
	}
	glyphs, _, ok := f.PositionedGlyphs(text)
	if !ok || len(glyphs) == 0 {
		return false
	}
	scale := scaleX(d.mat)
	if scale <= 0 {
		scale = 1
	}
	em := f.emPx() * scale
	if em <= 0 {
		return false
	}
	origin := softApply(d.mat, NewPoint(x, y))
	col := uint32(0xFFFFFFFF)
	alpha := float32(1)
	if p != nil {
		col = uint32(p.Color())
		alpha = p.GlobalAlpha()
		if alpha <= 0 {
			alpha = 1
		}
	}
	r, g, b, a := unpackColor(col)
	baseAlpha := float32(a) / 255 * alpha
	_ = r
	_ = g
	_ = b
	for _, pg := range glyphs {
		mask := shapedMask(f.face, pg.Glyph.GlyphID, em)
		if mask == nil {
			continue
		}
		gx := int(math.Round(float64(origin.X+pg.X*scale))) + mask.x0
		gy := int(math.Round(float64(origin.Y+pg.Y*scale))) - mask.y1
		d.blitShapedMask(mask.alpha, gx, gy, col, baseAlpha)
	}
	return true
}

func shapedMask(face *truetype.Font, gid uint16, em float32) *shapedGlyphMask {
	key := shapedGlyphKey{face: face, index: gid, em: int32(em*64 + 0.5)}
	if v, ok := shapedGlyphMasks.Load(key); ok {
		return v.(*shapedGlyphMask)
	}
	m := rasterizeShapedMask(face, truetype.Index(gid), fixed.Int26_6(key.em))
	shapedGlyphMasks.Store(key, m)
	return m
}

func rasterizeShapedMask(face *truetype.Font, idx truetype.Index, scale fixed.Int26_6) *shapedGlyphMask {
	var gb truetype.GlyphBuf
	if err := gb.Load(face, scale, idx, font.HintingNone); err != nil || len(gb.Points) == 0 {
		return nil
	}
	minX, minY := int(^uint(0)>>1), int(^uint(0)>>1)
	maxX, maxY := -(int(^uint(0)>>1) - 1), -(int(^uint(0)>>1) - 1)
	for _, p := range gb.Points {
		if int(p.X) < minX {
			minX = int(p.X)
		}
		if int(p.X) > maxX {
			maxX = int(p.X)
		}
		if int(p.Y) < minY {
			minY = int(p.Y)
		}
		if int(p.Y) > maxY {
			maxY = int(p.Y)
		}
	}
	x0 := minX >> 6
	y0 := minY >> 6
	y1 := (maxY + 63) >> 6
	w, h := ((maxX+63)>>6)-x0, y1-y0
	if w < 1 || h < 1 {
		return nil
	}
	r := raster.NewRasterizer(w, h)
	dx := fixed.Int26_6(-x0 << 6)
	dy := fixed.Int26_6(y1 << 6)
	start := 0
	for _, end := range gb.Ends {
		addShapedContour(r, gb.Points[start:end], dx, dy)
		start = end
	}
	mask := image.NewAlpha(image.Rect(0, 0, w, h))
	r.Rasterize(raster.NewAlphaOverPainter(mask))
	return &shapedGlyphMask{alpha: mask, x0: x0, y1: y1}
}

func addShapedContour(r *raster.Rasterizer, ps []truetype.Point, dx, dy fixed.Int26_6) {
	if len(ps) == 0 {
		return
	}
	pt := func(p truetype.Point) fixed.Point26_6 {
		return fixed.Point26_6{X: dx + p.X, Y: dy - p.Y}
	}
	start := pt(ps[0])
	others := ps[1:]
	if ps[0].Flags&0x01 == 0 {
		last := pt(ps[len(ps)-1])
		if ps[len(ps)-1].Flags&0x01 != 0 {
			start = last
			others = ps[:len(ps)-1]
		} else {
			start = fixed.Point26_6{X: (start.X + last.X) / 2, Y: (start.Y + last.Y) / 2}
		}
	}
	r.Start(start)
	q0, on0 := start, true
	for _, p := range others {
		q := pt(p)
		on := p.Flags&0x01 != 0
		if on {
			if on0 {
				r.Add1(q)
			} else {
				r.Add2(q0, q)
			}
		} else if !on0 {
			mid := fixed.Point26_6{X: (q0.X + q.X) / 2, Y: (q0.Y + q.Y) / 2}
			r.Add2(q0, mid)
		}
		q0, on0 = q, on
	}
	if on0 {
		r.Add1(start)
	} else {
		r.Add2(q0, start)
	}
}

func (d *softDevice) blitShapedMask(mask *image.Alpha, x, y int, col uint32, alpha float32) {
	r, g, b, a := unpackColor(col)
	for row := 0; row < mask.Rect.Dy(); row++ {
		for colx := 0; colx < mask.Rect.Dx(); colx++ {
			px, py := x+colx, y+row
			if px < 0 || py < 0 || px >= int(d.w) || py >= int(d.h) {
				continue
			}
			if d.clip != nil && (float32(px) < d.clip.X || float32(px) >= d.clip.X+d.clip.Width ||
				float32(py) < d.clip.Y || float32(py) >= d.clip.Y+d.clip.Height) {
				continue
			}
			ma := float32(mask.AlphaAt(colx, row).A) / 255 * float32(a) / 255 * alpha
			if ma <= 0 {
				continue
			}
			off := py*d.img.Stride + px*4
			dst := d.img.Pix[off : off+4]
			dst[0] = uint8(float32(r)*ma + float32(dst[0])*(1-ma))
			dst[1] = uint8(float32(g)*ma + float32(dst[1])*(1-ma))
			dst[2] = uint8(float32(b)*ma + float32(dst[2])*(1-ma))
			dst[3] = uint8(255*ma + float32(dst[3])*(1-ma))
		}
	}
}
