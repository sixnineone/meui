package graphics

// ColorMatrix is a 4x5 colour transform (Qt QML / Flutter ColorFilter
// model): out = M * [r g b a 1]. Stored row-major, 20 floats.
// The identity matrix is all-zero with diagonal 1s — represented here
// by hasMatrix=false on Paint (zero value = no filter).
type ColorMatrix [20]float32

// IdentityColorMatrix returns the pass-through matrix.
func IdentityColorMatrix() ColorMatrix {
	return ColorMatrix{
		1, 0, 0, 0, 0,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 1, 0,
	}
}

// OpacityColorMatrix scales alpha by a (0..1), leaving colour intact.
func OpacityColorMatrix(a float32) ColorMatrix {
	m := IdentityColorMatrix()
	m[18] = a
	return m
}

// TintColorMatrix multiplies colour channels by tint (alpha preserved
// unless tint alpha < 1, then it scales too).
func TintColorMatrix(tint Color) ColorMatrix {
	m := IdentityColorMatrix()
	m[0] = float32(uint8(tint>>16)) / 255
	m[6] = float32(uint8(tint>>8)) / 255
	m[12] = float32(uint8(tint)) / 255
	m[18] = float32(uint8(tint>>24)) / 255
	return m
}

// GrayscaleColorMatrix converts to luminance (Rec. 709), alpha kept.
func GrayscaleColorMatrix() ColorMatrix {
	return ColorMatrix{
		0.2126, 0.7152, 0.0722, 0, 0,
		0.2126, 0.7152, 0.0722, 0, 0,
		0.2126, 0.7152, 0.0722, 0, 0,
		0, 0, 0, 1, 0,
	}
}

// Apply transforms an RGBA colour (0..1 channels) by the matrix.
func (m ColorMatrix) Apply(r, g, b, a float32) (float32, float32, float32, float32) {
	return m[0]*r + m[1]*g + m[2]*b + m[3]*a + m[4],
		m[5]*r + m[6]*g + m[7]*b + m[8]*a + m[9],
		m[10]*r + m[11]*g + m[12]*b + m[13]*a + m[14],
		m[15]*r + m[16]*g + m[17]*b + m[18]*a + m[19]
}

// ApplyColor transforms a packed Color, clamped to 0..255 per channel.
func (m ColorMatrix) ApplyColor(c Color) Color {
	fr, fg, fb, fa := m.Apply(
		float32(uint8(c>>16))/255, float32(uint8(c>>8))/255, float32(uint8(c))/255, float32(uint8(c>>24))/255)
	cl := func(v float32) uint32 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			v = 1
		}
		return uint32(v*255 + 0.5)
	}
	return Color(cl(fa)<<24 | cl(fr)<<16 | cl(fg)<<8 | cl(fb))
}
