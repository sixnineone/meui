package graphics

import (
	"image"
	"math"
)

// RenderShapedText rasterizes a shaped line into a transparent RGBA image.
// It is the shared bridge for backends that present text as a texture (SDL
// GPU) instead of drawing glyph quads. Coordinates are pen-relative, with the
// baseline at y=em.
func RenderShapedText(text string, f Font, col uint32) (*image.RGBA, bool) {
	if f == nil || f.face == nil || len(f.Source()) == 0 || !ShouldShapeText(text) {
		return nil, false
	}
	glyphs, total, ok := f.PositionedGlyphs(text)
	if !ok || len(glyphs) == 0 || total <= 0 {
		return nil, false
	}
	em := f.emPx()
	if em <= 0 {
		return nil, false
	}
	w := int(math.Ceil(float64(total))) + 4
	h := int(math.Ceil(float64(em) * 1.6))
	if w < 1 || h < 1 {
		return nil, false
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	r, g, b, a := unpackColor(col)
	baseAlpha := float32(a) / 255
	baseline := int(math.Ceil(float64(em)))
	for _, pg := range glyphs {
		mask := shapedMask(f.face, pg.Glyph.GlyphID, em)
		if mask == nil {
			continue
		}
		x := int(math.Round(float64(pg.X))) + mask.x0
		y := baseline + int(math.Round(float64(pg.Y))) - mask.y1
		for row := 0; row < mask.alpha.Rect.Dy(); row++ {
			for colx := 0; colx < mask.alpha.Rect.Dx(); colx++ {
				px, py := x+colx, y+row
				if px < 0 || py < 0 || px >= w || py >= h {
					continue
				}
				ma := float32(mask.alpha.AlphaAt(colx, row).A) / 255 * baseAlpha
				if ma <= 0 {
					continue
				}
				off := py*img.Stride + px*4
				dst := img.Pix[off : off+4]
				// White glyph coverage; the caller tints the textured quad.
				dst[0] = uint8(float32(r)*ma + float32(dst[0])*(1-ma))
				dst[1] = uint8(float32(g)*ma + float32(dst[1])*(1-ma))
				dst[2] = uint8(float32(b)*ma + float32(dst[2])*(1-ma))
				dst[3] = uint8(255*ma + float32(dst[3])*(1-ma))
			}
		}
	}
	return img, true
}
