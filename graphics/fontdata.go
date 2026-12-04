package graphics

// Font data lives in core so the toolkit can measure and resolve faces without
// importing the renderer. The renderer still owns glyph rasterization; it gets
// the face and fitted em size from FontImpl.

import (
	"embed"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

var (
	systemTTF  *truetype.Font
	fontLoadMu sync.Mutex
	fontSource sync.Map // *truetype.Font -> []byte, for shaping/measurement
)

// capHeightPx measures the 'H' cap height in px at the given em size.
func capHeightPx(f *truetype.Font, size float32) float32 {
	if f == nil || size <= 0 {
		return 0
	}
	scale := fixed.Int26_6(size * 64)
	idx := f.Index('H')
	if idx == 0 {
		return 0
	}
	var gb truetype.GlyphBuf
	if err := gb.Load(f, scale, idx, font.HintingNone); err != nil {
		return 0
	}
	top := fixed.Int26_6(0)
	for _, p := range gb.Points {
		if p.Y > top {
			top = p.Y
		}
	}
	return float32(top) / 64
}

type fontMetricsRatios struct {
	ascentRatio  float32
	descentRatio float32
}

var fontMetrics sync.Map // *truetype.Font -> fontMetricsRatios

func parseTTFMetrics(data []byte) fontMetricsRatios {
	var r fontMetricsRatios
	if len(data) < 16 {
		return r
	}
	numTables := int(binary.BigEndian.Uint16(data[4:6]))
	var ascent, descent, upem float32
	for i := 0; i < numTables; i++ {
		rec := data[12+16*i : 12+16*i+16]
		if len(rec) < 16 {
			return r
		}
		tag := string(rec[0:4])
		off := int(binary.BigEndian.Uint32(rec[8:12]))
		switch tag {
		case "hhea":
			if off+10 <= len(data) {
				ascent = float32(int16(binary.BigEndian.Uint16(data[off+4 : off+6])))
				descent = float32(-int16(binary.BigEndian.Uint16(data[off+6 : off+8])))
			}
		case "head":
			if off+20 <= len(data) {
				upem = float32(int16(binary.BigEndian.Uint16(data[off+18 : off+20])))
			}
		}
	}
	if upem > 0 {
		r.ascentRatio = ascent / upem
		r.descentRatio = descent / upem
	}
	return r
}

// descentPx returns the font's descent below the baseline at the given em size.
func descentPx(f *truetype.Font, size float32) float32 {
	if f == nil || size <= 0 {
		return 0
	}
	if m, ok := fontMetrics.Load(f); ok {
		if r := m.(fontMetricsRatios).descentRatio; r > 0 {
			return r * size
		}
	}
	b := f.Bounds(fixed.Int26_6(size * 64))
	return float32(-b.Min.Y) / 64
}

func loadSystemFont(path string) (*truetype.Font, error) {
	fontLoadMu.Lock()
	defer fontLoadMu.Unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load font %s: %w", path, err)
	}
	f, err := truetype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse font %s: %w", path, err)
	}
	systemTTF = f
	fontMetrics.Store(f, parseTTFMetrics(data))
	fontSource.Store(f, data)
	return f, nil
}

func systemTTFFont() *truetype.Font { return systemTTF }

func loadTTFFromBytes(data []byte) (*truetype.Font, error) {
	f, err := truetype.Parse(data)
	if err == nil {
		fontMetrics.Store(f, parseTTFMetrics(data))
		fontSource.Store(f, data)
	}
	return f, err
}

var (
	embeddedFontsOnce sync.Once
	robotoFaces       map[string]*truetype.Font
)

//go:embed resources/fonts
var fontResourcesFS embed.FS

func robotoStyleFromName(name string) string {
	base := name
	if i := strings.LastIndex(base, "- "); i >= 0 {
		base = base[i+2:]
	}
	return strings.TrimSuffix(base, ".ttf")
}

func registerEmbeddedRoboto() {
	embeddedFontsOnce.Do(func() {
		robotoFaces = make(map[string]*truetype.Font)
		entries, err := fontResourcesFS.ReadDir("resources/fonts")
		if err != nil {
			return
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".ttf") {
				continue
			}
			data, err := fontResourcesFS.ReadFile("resources/fonts/" + e.Name())
			if err != nil {
				continue
			}
			f, err := loadTTFFromBytes(data)
			if err != nil {
				continue
			}
			robotoFaces[robotoStyleFromName(e.Name())] = f
		}
	})
}

func embeddedRobotoFace(style string) *truetype.Font {
	registerEmbeddedRoboto()
	if f, ok := robotoFaces[style]; ok {
		return f
	}
	return robotoFaces["Regular"]
}

// fontBytesFor returns the raw TTF for a parsed face when it was loaded
// through this package. It is the bridge a shaping engine needs: a
// *truetype.Font does not expose its source table.
func fontBytesFor(face *truetype.Font) []byte {
	if face == nil {
		return nil
	}
	v, ok := fontSource.Load(face)
	if !ok {
		return nil
	}
	return v.([]byte)
}
