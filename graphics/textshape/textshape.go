// Package textshape provides the pure-Go shaping foundation for MeUI.
//
// It turns a UTF-8 string into visual runs with bidi levels, script
// segmentation, glyph IDs, advances and clusters. It deliberately has no
// renderer or widget dependency: the toolkit can use it for measurement and
// selection today, and renderer backends can grow a glyph-ID draw path later.
package textshape

import (
	"bytes"
	"fmt"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
)

// Direction is the paragraph's base direction.
type Direction uint8

const (
	LTR Direction = iota
	RTL
)

// Glyph is one shaped glyph. Cluster is a rune index into the original string
// (global across runs), not a byte offset.
type Glyph struct {
	GlyphID  uint16  `json:"glyph_id"`
	Cluster  int     `json:"cluster"`
	Runes    int     `json:"runes"`
	Advance  float32 `json:"advance"`
	XOffset  float32 `json:"x_offset"`
	YOffset  float32 `json:"y_offset"`
	XBearing float32 `json:"x_bearing"`
	YBearing float32 `json:"y_bearing"`
	Width    float32 `json:"width"`
	Height   float32 `json:"height"`
}

// Run is a visually contiguous run with one direction and one script.
type Run struct {
	Text      string    `json:"text"`
	Start     int       `json:"start"` // rune index into the input
	End       int       `json:"end"`   // exclusive rune index
	Direction Direction `json:"direction"`
	Level     uint8     `json:"level"`
	Script    string    `json:"script"`
	Advance   float32   `json:"advance"`
	Glyphs    []Glyph   `json:"glyphs"`
}

// Shaper owns a parsed font and reusable shaping/bidi state. It is safe for
// reuse, but callers should not use one Shaper concurrently.
type Shaper struct {
	face *font.Face
	hb   shaping.HarfbuzzShaper
	bidi bidi.Paragraph
}

// New parses a TTF and returns a Shaper. OTF/CFF support follows the
// typesetting parser; MeUI's core font loader still accepts TTF only.
func New(data []byte) (*Shaper, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("textshape: empty font")
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("textshape: parse font: %w", err)
	}
	return &Shaper{face: face}, nil
}

// Face exposes the parsed face for future fallback/font-map work.
func (s *Shaper) Face() *font.Face {
	if s == nil {
		return nil
	}
	return s.face
}

// Shape shapes text at size pixels. base is the paragraph direction; bidi
// overrides it when the text contains strong directional characters.
//
// Runs are returned in logical order (bidi levels are preserved on each run).
// A renderer laying out a line reorders runs by level for visual placement.
// Glyph clusters remain indices into the original text, so selection and
// cursor mapping do not need a second rune-to-glyph table.
func (s *Shaper) Shape(text string, size float32, base Direction) ([]Run, error) {
	if s == nil || s.face == nil {
		return nil, fmt.Errorf("textshape: nil shaper")
	}
	if size <= 0 {
		return nil, fmt.Errorf("textshape: size must be positive")
	}
	if text == "" {
		return nil, nil
	}
	runes := []rune(text)
	baseDir := di.DirectionLTR
	bidiBase := bidi.LeftToRight
	if base == RTL {
		baseDir = di.DirectionRTL
		bidiBase = bidi.RightToLeft
	}

	levels := s.bidi.Segment(runes, bidiBase)
	var runs []Run
	for i := 0; i < levels.NumRuns(); i++ {
		br := levels.Run(i)
		dir := baseDir
		if !br.IsLeftToRight() {
			dir = di.DirectionRTL
		}
		start := br.Start
		for start < br.End {
			script := runeScript(runes[start])
			end := start + 1
			for end < br.End && runeScript(runes[end]) == script {
				end++
			}
			out := s.hb.Shape(shaping.Input{
				Text:      runes,
				RunStart:  start,
				RunEnd:    end,
				Direction: dir,
				Face:      s.face,
				Size:      fixed.Int26_6(size * 64),
				Script:    script,
				Language:  language.DefaultLanguage(),
			})
			r := Run{
				Text:      string(runes[start:end]),
				Start:     start,
				End:       end,
				Direction: directionFromDi(dir),
				Level:     uint8(br.Level),
				Script:    script.String(),
				Advance:   float32(out.Advance) / 64,
				Glyphs:    make([]Glyph, len(out.Glyphs)),
			}
			for j, g := range out.Glyphs {
				r.Glyphs[j] = Glyph{
					GlyphID:  uint16(g.GlyphID),
					Cluster:  g.TextIndex(),
					Runes:    g.RunesCount(),
					Advance:  float32(g.Advance) / 64,
					XOffset:  float32(g.XOffset) / 64,
					YOffset:  float32(g.YOffset) / 64,
					XBearing: float32(g.XBearing) / 64,
					YBearing: float32(g.YBearing) / 64,
					Width:    float32(g.Width) / 64,
					Height:   float32(g.Height) / 64,
				}
			}
			runs = append(runs, r)
			start = end
		}
	}
	return runs, nil
}

func runeScript(r rune) language.Script {
	script := language.LookupScript(r)
	if script.Strong() {
		return script
	}
	return language.Unknown
}

func directionFromDi(d di.Direction) Direction {
	if d == di.DirectionRTL {
		return RTL
	}
	return LTR
}
