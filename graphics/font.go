package graphics

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/golang/freetype/truetype"
	"github.com/sixnineone/meui/graphics/enums/slant"
	"github.com/sixnineone/meui/graphics/enums/spacing"
	"github.com/sixnineone/meui/graphics/enums/weight"
	"unicode/utf8"

	"github.com/sixnineone/meui/graphics/textshape"
	"golang.org/x/image/math/fixed"
)

// FontImpl is our own Font type. It holds font metadata and the parsed face;
// a renderer adapter builds its glyph engine from Descriptor/RasterSize.
type FontImpl struct {
	family  string
	size    float32 // requested size in cap-height logical px (reference semantics)
	weight  weight.Enum
	spacing spacing.Enum
	slant   slant.Enum
	face    *truetype.Font
	em      float32 // fitted rasterization size (em px), lazy

	// syntheticBold/SyntheticItalic: the face lacks a real bold/italic
	// companion, so the atlas emboldens/shears the glyphs at raster time.
	syntheticBold   bool
	syntheticItalic bool

	shaperOnce sync.Once
	shaper     *textshape.Shaper
	shaperErr  error

	// kernCache/idxCache memoise kern pairs and rune->index for this
	// face+em. FontImpl is used on the UI thread (toolkit single-
	// threaded paint contract), so plain maps suffice; the RWMutex
	// round-trips cost measurably on every label measurement.
	kernCache map[[2]truetype.Index]fixed.Int26_6
	idxCache  map[rune]truetype.Index
	// asciiIdx is the direct-indexed rune->index cache (printable ASCII).
	asciiIdx   [95]truetype.Index
	asciiIdxOK [95]bool
}

// fontFitCache caches em fitting per face/size (reference font-cache parity).
var fontFitCache sync.Map

// emPx returns the rasterization em size for this font: the reference
// FontFace.Font fitting loop, where the requested size is the CAP HEIGHT
// in logical pixels. Unison iterates the underlying size until the font's
// cap height matches the request; we solve the same loop against the
// truetype metrics.
func (f *FontImpl) emPx() float32 {
	if f == nil {
		return 0
	}
	if f.em > 0 {
		return f.em
	}
	tf := f.face
	if tf == nil {
		tf = systemTTFFont()
	}
	requested := f.size
	if requested <= 0 {
		requested = 1
	}
	key := fmt.Sprintf("%p:%.3f", tf, requested)
	if v, ok := fontFitCache.Load(key); ok {
		f.em = v.(float32)
		return f.em
	}
	em := requested
	if tf != nil {
		cap0 := capHeightPx(tf, requested)
		if cap0 > 0 {
			em = float32(math.Floor(float64(requested) * float64(requested) / float64(cap0)))
			for capHeightPx(tf, em) < requested {
				em++
			}
			for em >= 1 && capHeightPx(tf, em) > requested {
				em -= 0.5
			}
		}
	}
	f.em = em
	fontFitCache.Store(key, em)
	return em
}

// descentPx returns the descent in px at the fitted em size.
func (f *FontImpl) descentPx() float32 {
	tf := f.face
	if tf == nil {
		tf = systemTTFFont()
	}
	return descentPx(tf, f.emPx())
}

// Font is an alias for *FontImpl. It is shaped as a pointer so a zero
// value of Font is a nil pointer (matching the reference Font interface
// zero-value semantics) and `Font: nil` works in struct literals.
type Font = *FontImpl

func (f *FontImpl) Size() float32 {
	if f == nil {
		return 0
	}
	return f.size
}

func (f *FontImpl) Family() string {
	if f == nil {
		return ""
	}
	return f.family
}

// Font returns the underlying *truetype.Font. Matches the
// reference Font interface signature so meui code that does
// `meuishim.MonospacedFont.Font.Face()` works as if it were the
// truetype face. nil if no truetype face is available.
func (f *FontImpl) Font() *truetype.Font {
	if f == nil {
		return nil
	}
	return f.face
}

// Face returns a FontFace descriptor for this font. Used to re-create
// the font at a different size. Carries the resolved truetype face so
// re-created fonts rasterize with the same family (reference parity —
// dropping it silently swapped the family for the system font).
func (f *FontImpl) Face() *FontFace {
	if f == nil {
		return nil
	}
	return &FontFace{
		family: f.family, Weight: f.weight, Spacing: f.spacing, Slant: f.slant, face: f.face,
		SyntheticBold: f.syntheticBold, SyntheticItalic: f.syntheticItalic,
	}
}

// TruetypeFace returns the underlying truetype font face, or nil.
func (f *FontImpl) TruetypeFace() *truetype.Font {
	if f == nil {
		return nil
	}
	return f.face
}

// FontFace returns a descriptor for this font. Used for re-creating
// the font at a different size.
func (f *FontImpl) FontFace() *FontFace {
	if f == nil {
		return nil
	}
	return &FontFace{family: f.family}
}

func (f *FontImpl) Baseline() float32 {
	if f == nil {
		return 0
	}
	// Unison parity: baseline = descent (real font) + requested size.
	if d := f.descentPx(); d > 0 {
		return d + f.size
	}
	return f.size * 0.96
}

func (f *FontImpl) LineHeight() float32 {
	if f == nil {
		return 0
	}
	// Unison parity: line height = requested size + descent*2.
	if d := f.descentPx(); d > 0 {
		return f.size + d*2
	}
	return f.size * 1.2
}

// Source returns the raw TTF this face was parsed from, when the loader
// retained it. It is for shaping bridges; callers must not modify it.
func (f *FontImpl) Source() []byte {
	if f == nil {
		return nil
	}
	return fontBytesFor(f.face)
}

// ShapedText shapes text with the canonical textshape engine at this font's
// em size. The result is for measurement/selection and the future glyph-ID
// draw path; renderers still draw runes until TEXT-3 is wired.
func (f *FontImpl) ShapedText(text string) ([]textshape.Run, error) {
	if f == nil {
		return nil, fmt.Errorf("graphics: nil font")
	}
	f.shaperOnce.Do(func() {
		src := fontBytesFor(f.face)
		if len(src) == 0 {
			f.shaperErr = fmt.Errorf("graphics: font has no source data for shaping")
			return
		}
		f.shaper, f.shaperErr = textshape.New(src)
	})
	if f.shaperErr != nil {
		return nil, f.shaperErr
	}
	return f.shaper.Shape(text, f.emPx(), textshape.LTR)
}

// ShapedTextDir is ShapedText with an explicit paragraph direction.
func (f *FontImpl) ShapedTextDir(text string, dir textshape.Direction) ([]textshape.Run, error) {
	if f == nil {
		return nil, fmt.Errorf("graphics: nil font")
	}
	f.shaperOnce.Do(func() {
		src := fontBytesFor(f.face)
		if len(src) == 0 {
			f.shaperErr = fmt.Errorf("graphics: font has no source data for shaping")
			return
		}
		f.shaper, f.shaperErr = textshape.New(src)
	})
	if f.shaperErr != nil {
		return nil, f.shaperErr
	}
	return f.shaper.Shape(text, f.emPx(), dir)
}

var shapedTextSupport atomic.Bool

// SetShapedTextSupport enables the default shaped path for backends that can
// draw glyph IDs. It is additive with MEUI_SHAPED_TEXT=1; a backend without
// glyph-run rendering leaves it false so layout and drawing stay rune-based.
func SetShapedTextSupport(on bool) { shapedTextSupport.Store(on) }

// ShapedTextEnabled reports whether shaped layout/drawing is active.
func ShapedTextEnabled() bool {
	return os.Getenv("MEUI_SHAPED_TEXT") == "1" || shapedTextSupport.Load()
}

// NeedsShaping reports whether text contains a non-ASCII rune. The default
// gate keeps Latin metrics on the existing path while complex scripts use the
// shaped engine; MEUI_SHAPED_TEXT=1 forces shaping for every string.
func NeedsShaping(text string) bool {
	for _, r := range text {
		if isComplexScript(r) {
			return true
		}
	}
	return false
}

// isComplexScript covers scripts whose rendering depends on joining, bidi or
// reordering. Symbols and accented Latin stay on the rune path.
func isComplexScript(r rune) bool {
	switch {
	case r >= 0x0590 && r <= 0x05FF, // Hebrew
		r >= 0x0600 && r <= 0x06FF, // Arabic
		r >= 0x0700 && r <= 0x074F, // Syriac
		r >= 0x0750 && r <= 0x077F, // Arabic Supplement
		r >= 0x0780 && r <= 0x07BF, // Thaana
		r >= 0x07C0 && r <= 0x07FF, // NKo
		r >= 0x0800 && r <= 0x083F, // Samaritan
		r >= 0x0840 && r <= 0x085F, // Mandaic
		r >= 0x08A0 && r <= 0x08FF, // Arabic Extended-A
		r >= 0x0900 && r <= 0x0DFF, // Indic scripts
		r >= 0x0E00 && r <= 0x0E7F, // Thai/Lao
		r >= 0x0E80 && r <= 0x0EFF, // Lao
		r >= 0x0F00 && r <= 0x0FFF, // Tibetan
		r >= 0x1000 && r <= 0x109F, // Myanmar
		r >= 0x1780 && r <= 0x17FF, // Khmer
		r >= 0x1800 && r <= 0x18AF, // Mongolian
		r >= 0x1A20 && r <= 0x1AAF, // Tai Tham
		r >= 0x1AB0 && r <= 0x1AFF, // combining marks
		r >= 0x1B00 && r <= 0x1B7F: // Balinese
		return true
	}
	return false
}

// ShouldShapeText is the default draw/layout decision for a string.
func ShouldShapeText(text string) bool {
	return ShapedTextEnabled() && (os.Getenv("MEUI_SHAPED_TEXT") == "1" || NeedsShaping(text))
}

func (f *FontImpl) TextWidth(text string) float32 {
	if f == nil {
		return 0
	}
	f = f.ForText(text)
	if ShouldShapeText(text) {
		if w, ok := f.ShapedWidth(text); ok {
			return w
		}
	}
	face := f.face
	if face == nil {
		ensureSystemTTF()
		face = systemTTFFont()
	}
	if face == nil {
		return float32(len(text)) * f.size * 0.6
	}
	scale := fixed.Int26_6(f.emPx() * 64)
	dx, widest := float64(0), float64(0)
	prev, hasPrev := truetype.Index(0), false
	for _, r := range text {
		if r == '\n' {
			if dx > widest {
				widest = dx
			}
			dx = 0
			continue
		}
		if r == 0xFE0E || r == 0xFE0F {
			continue
		}
		idx := f.glyphIndexFor(face, r)
		if hasPrev {
			dx += float64(f.kernFor(scale, face, prev, idx)) / 64
		}
		adv := face.HMetric(scale, idx).AdvanceWidth
		// The renderer's atlas advances by whole pixels, rounded to nearest.
		dx += math.Round(float64(adv) / 64)
		prev, hasPrev = idx, true
	}
	if dx > widest {
		widest = dx
	}
	out := float32(widest)
	if bold, italic := f.Synthetic(); bold || italic {
		out++
	}
	return out
}

// glyphIndexFor returns face.Index(r), memoised on this FontImpl.
func (f *FontImpl) glyphIndexFor(face *truetype.Font, r rune) truetype.Index {
	if r >= 32 && r < 127 {
		if f.asciiIdxOK[r-32] {
			return f.asciiIdx[r-32]
		}
		v := face.Index(r)
		f.asciiIdx[r-32] = v
		f.asciiIdxOK[r-32] = true
		return v
	}
	if f.idxCache != nil {
		if v, ok := f.idxCache[r]; ok {
			return v
		}
	}
	v := face.Index(r)
	if f.idxCache == nil {
		f.idxCache = make(map[rune]truetype.Index)
	}
	f.idxCache[r] = v
	return v
}

// kernFor returns face.Kern(scale,a,b), memoised on this FontImpl.
func (f *FontImpl) kernFor(scale fixed.Int26_6, face *truetype.Font, a, b truetype.Index) fixed.Int26_6 {
	key := [2]truetype.Index{a, b}
	if f.kernCache != nil {
		if v, ok := f.kernCache[key]; ok {
			return v
		}
	}
	v := face.Kern(scale, a, b)
	if f.kernCache == nil {
		f.kernCache = make(map[[2]truetype.Index]fixed.Int26_6)
	}
	f.kernCache[key] = v
	return v
}

// ForText returns a Font that can draw every rune in text. The primary face is
// used when it covers the string; otherwise the discovered system face is tried
// as a whole-string fallback. Per-script face fallback would need a font map,
// but this removes the tofu boxes a single-script font produced for mixed text.
func (f *FontImpl) ForText(text string) Font {
	if f == nil || f.face == nil || text == "" || faceCovers(f.face, text) {
		return f
	}
	ensureSystemTTF()
	fallback := fallbackFaceFor(text, f.face)
	if fallback == nil {
		return f
	}
	key := fallbackFontKey{face: fallback, size: f.size, weight: f.weight, spacing: f.spacing, slant: f.slant}
	if v, ok := fallbackFontCache.Load(key); ok {
		return v.(Font)
	}
	fb := (&FontDescriptor{
		Family: "system", Size: f.size, Weight: f.weight, Spacing: f.spacing,
		Slant: f.slant, Face: fallback,
	}).Font()
	fallbackFontCache.Store(key, fb)
	return fb
}

type fallbackFontKey struct {
	face    *truetype.Font
	size    float32
	weight  weight.Enum
	spacing spacing.Enum
	slant   slant.Enum
}

var fallbackFontCache sync.Map

var fallbackFaces sync.Map // path -> *truetype.Font

// fallbackFaceFor finds a face that covers text without replacing the global
// system font. LoadFontFace installs the requested face as systemTTF, so using
// it directly for fallback would return the same font that just missed a glyph.
func fallbackFaceFor(text string, primary *truetype.Font) *truetype.Font {
	if sys := systemTTFFont(); sys != nil && sys != primary && faceCovers(sys, text) {
		return sys
	}
	for _, info := range ListSystemFonts() {
		if info.Path == "" {
			continue
		}
		if v, ok := fallbackFaces.Load(info.Path); ok {
			if face := v.(*truetype.Font); face != primary && faceCovers(face, text) {
				return face
			}
			continue
		}
		data, err := os.ReadFile(info.Path)
		if err != nil {
			continue
		}
		face, err := loadTTFFromBytes(data)
		if err != nil {
			continue
		}
		fallbackFaces.Store(info.Path, face)
		if face != primary && faceCovers(face, text) {
			return face
		}
	}
	return nil
}

func faceCovers(face *truetype.Font, text string) bool {
	if face == nil {
		return false
	}
	// Pure-ASCII fast path: this check runs on every TextWidth call,
	// so per-rune cmap walks were measurable. Verify coverage through
	// a per-face memo instead: only the first sighting of each rune
	// pays the cmap search (see asciiCoverCache).
	ascii := true
	for i := 0; i < len(text); i++ {
		if text[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return faceCoversASCII(face, text)
	}
	for _, r := range text {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			continue
		}
		if face.Index(r) == 0 {
			return false
		}
	}
	return true
}

var asciiCoverCache sync.Map // *truetype.Font -> *[128]bool (index by rune; true = covered)

func faceCoversASCII(face *truetype.Font, text string) bool {
	v, _ := asciiCoverCache.Load(face)
	var cov *[128]int8
	if v == nil {
		cov = &[128]int8{}
		asciiCoverCache.Store(face, cov)
	} else {
		cov = v.(*[128]int8)
	}
	for i := 0; i < len(text); i++ {
		r := text[i]
		if r < 32 || r == 127 {
			continue
		}
		if cov[r] == 0 {
			if face.Index(rune(r)) == 0 {
				cov[r] = 2
			} else {
				cov[r] = 1
			}
		}
		if cov[r] == 2 {
			return false
		}
	}
	return true
}

// PositionedGlyph is one shaped glyph at a pen-relative x offset. Y is the
// shaping offset from the baseline; callers add the baseline themselves.
type PositionedGlyph struct {
	Glyph textshape.Glyph
	X     float32
	Y     float32
}

// PositionedGlyphs lays a single line out in visual slots. It is the bridge
// software and GPU renderers use so they all walk the same bidi order.
func (f *FontImpl) PositionedGlyphs(text string) ([]PositionedGlyph, float32, bool) {
	if f != nil {
		f = f.ForText(text)
	}
	if f == nil || strings.ContainsRune(text, '\n') {
		return nil, 0, false
	}
	runs, err := f.ShapedText(text)
	if err != nil || len(runs) == 0 {
		return nil, 0, false
	}
	slots, total := shapedSlots(runs)
	var out []PositionedGlyph
	for _, slot := range slots {
		run := slot.run
		pen := slot.x
		if run.Direction == textshape.RTL {
			pen += run.Advance
		}
		for _, g := range run.Glyphs {
			if run.Direction == textshape.RTL {
				pen -= g.Advance
			}
			out = append(out, PositionedGlyph{Glyph: g, X: pen + g.XOffset, Y: g.YOffset})
			if run.Direction != textshape.RTL {
				pen += g.Advance
			}
		}
	}
	return out, total, true
}

// ShapedWidth returns the widest shaped line, or false when the font has no
// retained source. It is the measurement half of the shaped draw path, so
// enabling MEUI_SHAPED_TEXT keeps label sizing and glyph placement agreeing.
func (f *FontImpl) ShapedWidth(text string) (float32, bool) {
	if f != nil {
		f = f.ForText(text)
	}
	if f == nil || len(f.Source()) == 0 {
		return 0, false
	}
	widest := float32(0)
	for _, line := range strings.Split(text, "\n") {
		if line == "" {
			continue
		}
		runs, err := f.ShapedText(line)
		if err != nil {
			return 0, false
		}
		total := float32(0)
		for _, run := range runs {
			total += run.Advance
		}
		if total > widest {
			widest = total
		}
	}
	if bold, italic := f.Synthetic(); bold || italic {
		widest++
	}
	return widest, true
}

// ShapedCaretX returns the x offset of the caret before byteOffset in text.
// Mixed-direction runs are placed with the UAX #9 L2 visual order, so this is
// not limited to all-LTR or all-RTL lines.
func (f *FontImpl) ShapedCaretX(text string, byteOffset int) (float32, bool) {
	if f != nil {
		f = f.ForText(text)
	}
	if f == nil || byteOffset < 0 || byteOffset > len(text) || strings.ContainsRune(text, '\n') {
		return 0, false
	}
	runs, err := f.ShapedText(text)
	if err != nil || len(runs) == 0 {
		return 0, false
	}
	slots, total := shapedSlots(runs)
	runeIdx := utf8.RuneCountInString(text[:byteOffset])
	return shapedCaretAt(slots, runeIdx, utf8.RuneCountInString(text), total), true
}

// ShapedIndexAtX is the inverse of ShapedCaretX: the byte offset whose caret
// is nearest x.
func (f *FontImpl) ShapedIndexAtX(text string, x float32) (int, bool) {
	if f != nil {
		f = f.ForText(text)
	}
	if f == nil || strings.ContainsRune(text, '\n') {
		return 0, false
	}
	runs, err := f.ShapedText(text)
	if err != nil || len(runs) == 0 {
		return 0, false
	}
	slots, total := shapedSlots(runs)
	runeCount := utf8.RuneCountInString(text)
	type stop struct {
		byteOff int
		x       float32
	}
	var stops []stop
	i := 0
	for byteOff := range text {
		stops = append(stops, stop{byteOff, shapedCaretAt(slots, i, runeCount, total)})
		i++
	}
	stops = append(stops, stop{len(text), shapedCaretAt(slots, i, runeCount, total)})
	best := stops[0]
	bestDelta := shapeAbs(stops[0].x - x)
	for _, s := range stops[1:] {
		if d := shapeAbs(s.x - x); d < bestDelta {
			best, bestDelta = s, d
		}
	}
	return best.byteOff, true
}

type shapedSlot struct {
	run textshape.Run
	x   float32
}

func shapedSlots(runs []textshape.Run) ([]shapedSlot, float32) {
	visual := textshape.VisualRuns(runs)
	slots := make([]shapedSlot, 0, len(visual))
	cursor := float32(0)
	for _, run := range visual {
		slots = append(slots, shapedSlot{run: run, x: cursor})
		cursor += run.Advance
	}
	return slots, cursor
}

func shapedCaretAt(slots []shapedSlot, runeIdx, runeCount int, total float32) float32 {
	for _, slot := range slots {
		run := slot.run
		if runeIdx < run.Start || runeIdx > run.End {
			continue
		}
		// A boundary shared by two runs belongs to the next run; only the
		// final boundary belongs to the last run's end.
		if runeIdx == run.End && run.End != runeCount {
			continue
		}
		before := float32(0)
		for _, g := range run.Glyphs {
			if g.Cluster < runeIdx {
				before += g.Advance
			}
		}
		if run.Direction == textshape.RTL {
			return slot.x + run.Advance - before
		}
		return slot.x + before
	}
	return total
}

func shapeAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// SimpleWidth is an alias for TextWidth.
func (f *FontImpl) SimpleWidth(text string) float32 {
	return f.TextWidth(text)
}

// RasterSize is the fitted em size the renderer uses to build its glyph
// atlas. It is exported for backend adapters; widgets use Size/Baseline.
func (f *FontImpl) RasterSize() float32 {
	if f == nil {
		return 0
	}
	return f.emPx()
}

func (f *FontImpl) Descriptor() FontDescriptor {
	if f == nil {
		return FontDescriptor{}
	}
	return FontDescriptor{
		Family:  f.family,
		Weight:  f.weight,
		Spacing: f.spacing,
		Slant:   f.slant,
		Size:    f.size,
		Face:    f.face,
	}
}

// FontDescriptor describes a font by family, weight, spacing, slant,
// and size. Calling .Font() produces a Font at the given size, with
// the requested weight/spacing/slant baked in.
type FontDescriptor struct {
	Family  string
	Weight  weight.Enum
	Spacing spacing.Enum
	Slant   slant.Enum
	Size    float32
	Face    *truetype.Font // concrete face; nil = resolve by family
}

// Font returns a Font of the given size based on this descriptor.
func (fd *FontDescriptor) Font() Font {
	if fd == nil {
		return nil
	}
	f := &FontImpl{
		family:  fd.Family,
		size:    fd.Size,
		weight:  fd.Weight,
		spacing: fd.Spacing,
		slant:   fd.Slant,
		face:    fd.Face,
	}
	// Faces that can't really provide the requested style (custom
	// loaded fonts have no bold/italic companions) render SYNTHETIC
	// bold/italic in the atlas — same as Skia's fallback synthesis.
	if fd.Face != nil {
		sub := fd.Face.Name(truetype.NameIDFontSubfamily)
		wantBold := fd.Weight >= weight.SemiBold
		wantItalic := fd.Slant == slant.Italic
		f.syntheticBold = wantBold && !strings.Contains(sub, "Bold")
		f.syntheticItalic = wantItalic && !strings.Contains(sub, "Italic")
	}
	return f
}

// Synthetic reports whether the face lacks real bold/italic and the
// atlas synthesizes them (raster embolden/shear).
func (f *FontImpl) Synthetic() (bold, italic bool) {
	if f == nil {
		return false, false
	}
	return f.syntheticBold, f.syntheticItalic
}

// FontFace is our own FontFace type. It carries a descriptor; calling
// Font(size) produces a Font at the given size. Family is exposed
// via the Family() method, not a field, to match the reference FontFace
// API. face, when non-nil, is the concrete truetype font the family
// resolved to (embedded Roboto faces); nil means "use the system font".
type FontFace struct {
	family  string
	Weight  weight.Enum
	Spacing spacing.Enum
	Slant   slant.Enum
	face    *truetype.Font

	// Synthetic styles for faces without real bold/italic companions
	// (rasterized emboldened/sheared — Skia-style synthesis).
	SyntheticBold   bool
	SyntheticItalic bool
}

// Font returns a Font of the given size based on this descriptor.
func (ff *FontFace) Font(size float32) Font {
	if ff == nil {
		return nil
	}
	return &FontImpl{
		family: ff.family, size: size, face: ff.face, weight: ff.Weight, slant: ff.Slant,
		syntheticBold: ff.SyntheticBold, syntheticItalic: ff.SyntheticItalic,
	}
}

// Family returns the family name. Method form (mirrors the reference FontFace.Family()).
func (ff *FontFace) Family() string {
	if ff == nil {
		return ""
	}
	return ff.family
}

// Style returns the (weight, spacing, slant) triple. Method form
// (mirrors the reference FontFace.Style()).
func (ff *FontFace) Style() (weight.Enum, spacing.Enum, slant.Enum) {
	if ff == nil {
		return 0, 0, 0
	}
	return ff.Weight, ff.Spacing, ff.Slant
}

// Face returns this descriptor as a *FontFace. Used in code that
// iterates over `[]FontFaceDescriptor` and rebuilds fonts at a new
// size: `for _, fd := range all { f := fd.Face().Font(size) }`.
func (ff *FontFace) Face() *FontFace {
	if ff == nil {
		return nil
	}
	return ff
}

// robotoStyleName maps weight/slant enums to the embedded file style
// suffix.
func robotoStyleName(w weight.Enum, sl slant.Enum) string {
	base := "Regular"
	switch w {
	case weight.Thin:
		base = "Thin"
	case weight.ExtraLight:
		base = "ExtraLight"
	case weight.Light:
		base = "Light"
	case weight.Medium:
		base = "Medium"
	case weight.SemiBold:
		base = "SemiBold"
	case weight.Bold, weight.ExtraBold, weight.Black:
		// Black/ExtraBold fall back to Bold (closest embedded face).
		base = "Bold"
	}
	if sl == slant.Italic {
		return base + " Italic"
	}
	return base
}

// LoadFontFace loads a truetype/otf font from path and returns a
// FontFace for it — lets applications ship their own UI fonts
// (e.g. fonts/InterDisplay-Regular.otf) instead of falling through
// the system-font candidate list.
func LoadFontFace(path string) (*FontFace, error) {
	f, err := loadSystemFont(path)
	if err != nil {
		return nil, err
	}
	family := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return &FontFace{family: family, face: f}, nil
}

// WeightEnum maps a CSS-style numeric weight (100..900) to the face-weight enum.
// It is the ONE mapping: the QML `font.weight` handler and the theme presets both
// call it, so a 600 cannot mean "semibold" in a scene and "bold" in a preset.
func WeightEnum(w int) weight.Enum {
	switch {
	case w <= 250:
		return weight.Thin
	case w <= 350:
		return weight.Light
	case w <= 450:
		return weight.Regular
	case w <= 550:
		return weight.Medium
	case w <= 650:
		return weight.SemiBold
	default:
		return weight.Bold
	}
}

// registeredFonts holds app-supplied families: a face per weight and slant. It exists
// so a SCENE can ship a display face (`font.family: "Editorial"`) without the toolkit
// embedding it, and without MatchFontFace's "only Roboto resolves" rule changing for
// families nobody registered.
var (
	fontFamiliesMu sync.RWMutex
	fontFamilies   = map[string]map[fontFaceKey]*truetype.Font{}
)

type fontFaceKey struct {
	w  weight.Enum
	sl slant.Enum
}

// RegisterFontFamily parses a TTF and registers it under family at a weight and slant.
// An empty family uses the font's own name table. OTF is not accepted: the parser this
// tree uses cannot read it (that is a separate gap, recorded in WEB.md).
func RegisterFontFamily(family, path string, w weight.Enum, sl slant.Enum) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	face, err := truetype.Parse(data)
	if err != nil {
		return err
	}
	if family == "" {
		family = face.Name(truetype.NameIDFontFamily)
	}
	if family == "" {
		return fmt.Errorf("graphics: %s has no family name", path)
	}
	fontFamiliesMu.Lock()
	defer fontFamiliesMu.Unlock()
	if fontFamilies[family] == nil {
		fontFamilies[family] = map[fontFaceKey]*truetype.Font{}
	}
	fontFamilies[family][fontFaceKey{w, sl}] = face
	return nil
}

// RegisteredFamilies lists the app-supplied families, sorted.
func RegisteredFamilies() []string {
	fontFamiliesMu.RLock()
	defer fontFamiliesMu.RUnlock()
	names := make([]string, 0, len(fontFamilies))
	for n := range fontFamilies {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// lookupRegisteredFamily resolves a registered face, preferring an exact match, then
// the same slant, then upright, then whatever the family has.
func lookupRegisteredFamily(family string, w weight.Enum, sl slant.Enum) *truetype.Font {
	fontFamiliesMu.RLock()
	defer fontFamiliesMu.RUnlock()
	faces := fontFamilies[family]
	if len(faces) == 0 {
		return nil
	}
	if f := faces[fontFaceKey{w, sl}]; f != nil {
		return f
	}
	if f := faces[fontFaceKey{weight.Regular, sl}]; f != nil {
		return f
	}
	if f := faces[fontFaceKey{w, slant.Upright}]; f != nil {
		return f
	}
	if f := faces[fontFaceKey{weight.Regular, slant.Upright}]; f != nil {
		return f
	}
	for _, f := range faces {
		return f
	}
	return nil
}

// MatchFontFace resolves a family/style to a concrete font face.
// Reference parity: only the embedded Roboto family resolves (the reference
// embeds Roboto and, unlike skia's font manager here, we do not fall
// back to arbitrary system fonts); unknown families return nil so
// callers fall back exactly like production.
func MatchFontFace(family string, w weight.Enum, sp spacing.Enum, sl slant.Enum) *FontFace {
	// Unison parity: the embedded Roboto family resolves; an APP-SUPPLIED family
	// resolves if it was registered. Unknown families return nil so callers fall back
	// exactly like production.
	if family == "Roboto" {
		return &FontFace{family: family, Weight: w, Spacing: sp, Slant: sl, face: embeddedRobotoFace(robotoStyleName(w, sl))}
	}
	if face := lookupRegisteredFamily(family, w, sl); face != nil {
		return &FontFace{family: family, Weight: w, Spacing: sp, Slant: sl, face: face}
	}
	return nil
}

func AllFontFaces() (all, monospaced []FontFaceDescriptor) {
	return nil, nil
}

// FontFaceDescriptor is a placeholder for compatibility.
type FontFaceDescriptor = FontFace

// SystemFont is pre-allocated to a Font wrapping the resolved system face.
// It may be nil if no system font is loaded.
var SystemFont Font = wrapSystemFont()

// ReloadSystemFont re-resolves SystemFont (and MonospacedFont) from the platform's
// CURRENT system font.
//
// SystemFont is resolved once, at package init, and a widget captures the face it
// was built with — so installing a font later changed the underlying face without
// changing anything an app could see. That made LoadFontFace, which is documented
// as the way to ship your own UI font, silently ineffective: text already laid out
// kept the old glyphs and the theme kept pointing at them, with no error anywhere.
//
// Changing a font at runtime needs both halves: this re-resolves the font, and
// theme.UseSystemFont makes the theme use it. Neither package can do the other's
// half, because theme imports graphics and not the reverse.
func ReloadSystemFont() Font {
	SystemFont = wrapSystemFont()
	MonospacedFont = SystemFont
	return SystemFont
}

// MonospacedFont falls back to SystemFont; core has no monospace distinction.
var MonospacedFont = SystemFont

// systemFontCandidates are probed in order when the app has not loaded
// a font explicitly. Mobile backends replace this with an embedded font.
var systemFontCandidates = []string{
	"fonts/InterDisplay-Regular.otf",
	// Android: /system/fonts is the platform's own font directory, and
	// Roboto-Regular.ttf is what its fonts.xml calls the sans-serif default.
	// Without an entry here the toolkit finds no font on a device and every
	// glyph is invisible — a silent failure, because a nil font still lays out.
	"/system/fonts/Roboto-Regular.ttf",
	"/system/fonts/RobotoStatic-Regular.ttf",
	"/system/fonts/DroidSans.ttf",
	"/system/fonts/NotoSans-Regular.ttf",
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSans-Regular_0.ttf",
	"/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf",
	"/usr/share/fonts/TTF/DejaVuSans.ttf",
	"/Library/Fonts/Arial.ttf",
	"C:/Windows/Fonts/arial.ttf",
}

var systemFontOnce sync.Once

// preferredSystemFamilies are the families a UI base font should come from,
// in order. They are the default or metric-compatible sans faces of the common
// distributions; taking whichever family sorts first would hand the app a
// monospace (Adwaita Mono is first on openSUSE) or a math/T X face, which is a
// worse default than any of these.
var preferredSystemFamilies = []string{
	"DejaVu Sans",     // Debian, Ubuntu, openSUSE, Fedora
	"Carlito",         // metric-compatible with Calibri
	"Liberation Sans", // metric-compatible with Arial
	"Noto Sans",
	"Ubuntu",
	"Adwaita Sans",
}

// ensureSystemTTF lazily loads the first available system font so meui
// apps get text without explicit font setup (parity with the reference toolkit, which
// resolves system fonts internally).
func ensureSystemTTF() {
	systemFontOnce.Do(func() {
		if systemTTFFont() != nil {
			return
		}
		for _, path := range systemFontCandidates {
			if _, err := os.Stat(path); err != nil {
				continue
			}
			// LoadSystemFont (not LoadTTFFromFile) installs the global
			// that SystemFont()/SystemTTF() read.
			if _, err := loadSystemFont(path); err == nil {
				return
			}
		}
		// Nothing in that list matched. The list is one distribution's layout
		// (Debian's per-family directories, Android's /system/fonts, macOS,
		// Windows), and its first entry is an OTF that this parser cannot read
		// at all. On any other layout — openSUSE and Fedora put DejaVuSans.ttf
		// directly in /usr/share/fonts/truetype — the process was left with NO
		// face, and painting a label then dereferenced a nil *truetype.Font.
		discoverSystemFont()
	})
}

// discoverSystemFont loads a face found by scanning the standard font
// directories, for a layout the candidate list does not know. Returns whether a
// face was installed.
func discoverSystemFont() bool {
	info, ok := pickSystemFont(ListSystemFonts())
	if !ok {
		return false
	}
	_, err := loadSystemFont(info.Path)
	return err == nil
}

// systemFontFace returns the face the toolkit draws text with: the system font
// it discovered, or the face embedded in this binary when none could be found.
// It is never nil for a normal build, which is what the software device needs —
// draw2d falls back to a folder lookup that exists only in the module source tree
// and logs a miss for every string.
func systemFontFace() *truetype.Font {
	ensureSystemTTF()
	if f := systemTTFFont(); f != nil {
		return f
	}
	return embeddedRobotoFace("Regular")
}

// pickSystemFont chooses the face discovery should load: a preferred family in
// preference order, otherwise the first family the scan returned.
func pickSystemFont(fonts []SystemFontInfo) (SystemFontInfo, bool) {
	if len(fonts) == 0 {
		return SystemFontInfo{}, false
	}
	for _, want := range preferredSystemFamilies {
		for _, f := range fonts {
			if strings.EqualFold(f.Family, want) {
				return f, true
			}
		}
	}
	return fonts[0], true
}

func wrapSystemFont() *FontImpl {
	ensureSystemTTF()
	face := systemTTFFont()
	if face == nil {
		return &FontImpl{family: "system", size: 12}
	}
	return &FontImpl{family: "system", size: 14, face: face}
}

// SystemFontInfo describes one discovered outline font family.
type SystemFontInfo struct {
	Family string // family name from the font's name table
	Path   string // font file to load with LoadFontFace
}

var (
	listFontsOnce  sync.Once
	listFontsCache []SystemFontInfo
)

// ListSystemFonts scans the standard font directories (plus any extra
// dirs, e.g. an app's bundled fonts/) and returns one entry per family.
// When several faces share a family the "Regular" file wins. Family
// names come from each font's name table; unparseable files are
// skipped. The result is scanned once and cached — the first call
// reads every font file, so call it before the UI is shown.
func ListSystemFonts(extraDirs ...string) []SystemFontInfo {
	listFontsOnce.Do(func() {
		dirs := append([]string{}, extraDirs...)
		dirs = append(dirs,
			"/usr/share/fonts",
			"/usr/local/share/fonts",
			// Android system fonts. Roboto is the primary sans face, but the
			// symbol/monochrome/fallback faces live alongside it and are the
			// only source of glyphs for arrows, hearts and other UI symbols.
			// Without these directories a missing glyph stayed a tofu box.
			"/system/fonts",
			"/product/fonts",
			"/system_ext/fonts",
		)
		if home, err := os.UserHomeDir(); err == nil {
			dirs = append(dirs,
				filepath.Join(home, ".fonts"),
				filepath.Join(home, ".local", "share", "fonts"),
			)
		}
		byFamily := map[string]SystemFontInfo{}
		rank := map[string]int{}
		for _, dir := range dirs {
			_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
				if err != nil || d == nil || d.IsDir() {
					return nil
				}
				ext := strings.ToLower(filepath.Ext(path))
				if ext != ".ttf" && ext != ".otf" {
					return nil
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return nil
				}
				f, err := truetype.Parse(data)
				if err != nil {
					return nil
				}
				family := f.Name(truetype.NameIDFontFamily)
				if family == "" {
					family = strings.TrimSuffix(filepath.Base(path), ext)
				}
				s := 1 // non-regular face
				if strings.Contains(strings.ToLower(path), "regular") {
					s = 0
				}
				if _, ok := byFamily[family]; !ok || s < rank[family] {
					byFamily[family] = SystemFontInfo{Family: family, Path: path}
					rank[family] = s
				}
				return nil
			})
		}
		out := make([]SystemFontInfo, 0, len(byFamily))
		for _, info := range byFamily {
			out = append(out, info)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Family < out[j].Family })
		listFontsCache = out
	})
	return listFontsCache
}
