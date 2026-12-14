package graphics

// RecordingDevice wraps a Device, forwarding every call while also
// appending it to an op log. Replaying the log onto another device
// reproduces the frame — the raster-thread seam (FRAME-3 prototype):
// the UI thread paints into the recorder, a raster thread replays
// onto the real GL device. Opt-in; the default path paints direct.
type RecordingDevice struct {
	Device
	Ops []DeviceOp
}

// DeviceOpKind identifies a recorded operation.
type DeviceOpKind int

const (
	OpClear DeviceOpKind = iota
	OpClearWithViewport
	OpSave
	OpRestore
	OpRestoreToCount
	OpTranslate
	OpScale
	OpRotate
	OpSkew
	OpClipRect
	OpClipPath
	OpResetClip
	OpDrawRect
	OpDrawRoundedRect
	OpDrawCircle
	OpDrawOval
	OpDrawArc
	OpDrawLine
	OpDrawDashedLine
	OpDrawPath
	OpDrawImage
	OpDrawText
	OpDrawSimpleString
	OpDropShadow
)

// DeviceOp is one recorded call. Only the fields the kind needs are set.
type DeviceOp struct {
	Kind  DeviceOpKind
	U32   uint32
	I32s  [4]int32
	F     [6]float32
	Text  string
	Rect  Rect
	Paint *Paint
	Path  *Path
	Image *Image
	Font  Font
	Dash  []float32
	OK    bool
}

// NewRecordingDevice wraps target.
func NewRecordingDevice(target Device) *RecordingDevice {
	return &RecordingDevice{Device: target}
}

// Reset clears the recorded log (call at frame start).
func (r *RecordingDevice) Reset() { r.Ops = r.Ops[:0] }

// Replay executes the recorded log onto dst, in order.
func (r *RecordingDevice) Replay(dst Device) {
	for _, op := range r.Ops {
		op.apply(dst)
	}
}

func (op DeviceOp) apply(d Device) {
	switch op.Kind {
	case OpClear:
		d.Clear(op.U32)
	case OpClearWithViewport:
		d.ClearWithViewport(op.U32, op.I32s[0], op.I32s[1], op.I32s[2], op.I32s[3])
	case OpSave:
		d.Save()
	case OpRestore:
		d.Restore()
	case OpRestoreToCount:
		d.RestoreToCount(int(op.F[0]))
	case OpTranslate:
		d.Translate(op.F[0], op.F[1])
	case OpScale:
		d.Scale(op.F[0], op.F[1])
	case OpRotate:
		d.Rotate(op.F[0])
	case OpSkew:
		d.Skew(op.F[0], op.F[1])
	case OpClipRect:
		d.ClipRect(op.Rect)
	case OpClipPath:
		d.ClipPath(op.Path)
	case OpResetClip:
		d.ResetClip()
	case OpDrawRect:
		d.DrawRect(op.F[0], op.F[1], op.F[2], op.F[3], op.Paint)
	case OpDrawRoundedRect:
		d.DrawRoundedRect(op.Rect, op.F[0], op.F[1], op.Paint)
	case OpDrawCircle:
		d.DrawCircle(op.F[0], op.F[1], op.F[2], op.Paint)
	case OpDrawOval:
		d.DrawOval(op.F[0], op.F[1], op.F[2], op.F[3], op.Paint)
	case OpDrawArc:
		d.DrawArc(op.F[0], op.F[1], op.F[2], op.F[3], op.F[4], op.F[5], op.Paint)
	case OpDrawLine:
		d.DrawLine(op.F[0], op.F[1], op.F[2], op.F[3], op.Paint)
	case OpDrawDashedLine:
		d.DrawDashedLine(op.F[0], op.F[1], op.F[2], op.F[3], op.Dash, op.F[4], op.Paint)
	case OpDrawPath:
		d.DrawPath(op.Path, op.Paint)
	case OpDrawImage:
		d.DrawImage(op.Image, op.Rect, op.Paint)
	case OpDrawText:
		d.DrawText(op.Text, op.F[0], op.F[1], op.Font, op.Paint)
	case OpDrawSimpleString:
		d.DrawSimpleString(op.Text, op.F[0], op.F[1], op.Font, op.Paint)
	case OpDropShadow:
		d.DropShadow(op.Rect, op.Paint, op.F[0], op.F[1], op.F[2])
	}
}

func clonePaint(p *Paint) *Paint {
	if p == nil {
		return nil
	}
	q := *p
	return &q
}

func clonePath(p *Path) *Path {
	if p == nil {
		return nil
	}
	q := NewPath()
	q.ops = append([]PathOp(nil), p.Ops()...)
	return q
}

// --- recorded overrides (forward + append) --------------------------------

func (r *RecordingDevice) Clear(col uint32) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpClear, U32: col})
	r.Device.Clear(col)
}

func (r *RecordingDevice) ClearWithViewport(col uint32, x, y, w, h int32) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpClearWithViewport, U32: col, I32s: [4]int32{x, y, w, h}})
	r.Device.ClearWithViewport(col, x, y, w, h)
}

func (r *RecordingDevice) Save() int {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpSave})
	return r.Device.Save()
}

func (r *RecordingDevice) Restore() {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpRestore})
	r.Device.Restore()
}

func (r *RecordingDevice) RestoreToCount(n int) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpRestoreToCount, F: [6]float32{float32(n)}})
	r.Device.RestoreToCount(n)
}

func (r *RecordingDevice) Translate(dx, dy float32) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpTranslate, F: [6]float32{dx, dy}})
	r.Device.Translate(dx, dy)
}

func (r *RecordingDevice) Scale(sx, sy float32) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpScale, F: [6]float32{sx, sy}})
	r.Device.Scale(sx, sy)
}

func (r *RecordingDevice) Rotate(deg float32) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpRotate, F: [6]float32{deg}})
	r.Device.Rotate(deg)
}

func (r *RecordingDevice) Skew(kx, ky float32) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpSkew, F: [6]float32{kx, ky}})
	r.Device.Skew(kx, ky)
}

func (r *RecordingDevice) ClipRect(rect Rect) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpClipRect, Rect: rect})
	r.Device.ClipRect(rect)
}

func (r *RecordingDevice) ClipPath(path *Path) bool {
	ok := r.Device.ClipPath(path)
	r.Ops = append(r.Ops, DeviceOp{Kind: OpClipPath, Path: clonePath(path), OK: ok})
	return ok
}

func (r *RecordingDevice) ResetClip() {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpResetClip})
	r.Device.ResetClip()
}

func (r *RecordingDevice) DrawRect(x, y, w, h float32, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawRect, F: [6]float32{x, y, w, h}, Paint: clonePaint(p)})
	r.Device.DrawRect(x, y, w, h, p)
}

func (r *RecordingDevice) DrawRoundedRect(rect Rect, rx, ry float32, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawRoundedRect, Rect: rect, F: [6]float32{rx, ry}, Paint: clonePaint(p)})
	r.Device.DrawRoundedRect(rect, rx, ry, p)
}

func (r *RecordingDevice) DrawCircle(cx, cy, rad float32, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawCircle, F: [6]float32{cx, cy, rad}, Paint: clonePaint(p)})
	r.Device.DrawCircle(cx, cy, rad, p)
}

func (r *RecordingDevice) DrawOval(x, y, w, h float32, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawOval, F: [6]float32{x, y, w, h}, Paint: clonePaint(p)})
	r.Device.DrawOval(x, y, w, h, p)
}

func (r *RecordingDevice) DrawArc(x, y, w, h, start, sweep float32, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawArc, F: [6]float32{x, y, w, h, start, sweep}, Paint: clonePaint(p)})
	r.Device.DrawArc(x, y, w, h, start, sweep, p)
}

func (r *RecordingDevice) DrawLine(x1, y1, x2, y2 float32, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawLine, F: [6]float32{x1, y1, x2, y2}, Paint: clonePaint(p)})
	r.Device.DrawLine(x1, y1, x2, y2, p)
}

func (r *RecordingDevice) DrawDashedLine(x1, y1, x2, y2 float32, dash []float32, phase float32, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawDashedLine, F: [6]float32{x1, y1, x2, y2, phase}, Dash: append([]float32(nil), dash...), Paint: clonePaint(p)})
	r.Device.DrawDashedLine(x1, y1, x2, y2, dash, phase, p)
}

func (r *RecordingDevice) DrawPath(path *Path, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawPath, Path: clonePath(path), Paint: clonePaint(p)})
	r.Device.DrawPath(path, p)
}

func (r *RecordingDevice) DrawImage(img *Image, rect Rect, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawImage, Image: img, Rect: rect, Paint: clonePaint(p)})
	r.Device.DrawImage(img, rect, p)
}

func (r *RecordingDevice) DrawText(text string, x, y float32, f Font, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawText, Text: text, F: [6]float32{x, y}, Font: f, Paint: clonePaint(p)})
	r.Device.DrawText(text, x, y, f, p)
}

func (r *RecordingDevice) DrawSimpleString(text string, x, y float32, f Font, p *Paint) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDrawSimpleString, Text: text, F: [6]float32{x, y}, Font: f, Paint: clonePaint(p)})
	r.Device.DrawSimpleString(text, x, y, f, p)
}

func (r *RecordingDevice) DropShadow(rect Rect, p *Paint, dx, dy, radius float32) {
	r.Ops = append(r.Ops, DeviceOp{Kind: OpDropShadow, Rect: rect, F: [6]float32{dx, dy, radius}, Paint: clonePaint(p)})
	r.Device.DropShadow(rect, p, dx, dy, radius)
}
