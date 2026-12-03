package graphics

// Renderer adapters that need the same blur kernel as the software device use
// these wrappers; the seam keeps the implementation private.
func BlurHorizontal(pix []uint32, w, h int) { blurH(pix, w, h) }
func BlurVertical(pix []uint32, w, h int)   { blurV(pix, w, h) }
func MaskRoundedCorners(pix []uint32, w, h int, radius float32) {
	maskRoundedCorners(pix, w, h, radius)
}
