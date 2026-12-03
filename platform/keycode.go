package platform

// KeyCode is the toolkit's keyboard vocabulary. The values are USB HID
// usages, matching the input pump; a backend converts its native codes before
// delivering a platform.Event.
type KeyCode int

// Modifiers is a bit set of held modifier and lock keys.
type Modifiers int

const (
	ModNone  Modifiers = 0
	ModShift Modifiers = 1
	ModCtrl  Modifiers = 2
	ModAlt   Modifiers = 4
	ModMeta  Modifiers = 8
	ModCaps  Modifiers = 16
)

// ShiftDown, ControlDown, AltDown, MetaDown and OptionDown report held
// modifiers.
func (m Modifiers) ShiftDown() bool   { return m&ModShift != 0 }
func (m Modifiers) ControlDown() bool { return m&ModCtrl != 0 }
func (m Modifiers) AltDown() bool     { return m&ModAlt != 0 }
func (m Modifiers) MetaDown() bool    { return m&ModMeta != 0 }
func (m Modifiers) OptionDown() bool  { return m&ModAlt != 0 }

const (
	KeyUnknown      KeyCode = 0
	KeyA            KeyCode = 4
	KeyB            KeyCode = 5
	KeyC            KeyCode = 6
	KeyD            KeyCode = 7
	KeyE            KeyCode = 8
	KeyG            KeyCode = 10
	KeyH            KeyCode = 11
	KeyI            KeyCode = 12
	KeyJ            KeyCode = 13
	KeyK            KeyCode = 14
	KeyL            KeyCode = 15
	KeyM            KeyCode = 16
	KeyN            KeyCode = 17
	KeyO            KeyCode = 18
	KeyP            KeyCode = 19
	KeyQ            KeyCode = 20
	KeyR            KeyCode = 21
	KeyS            KeyCode = 22
	KeyT            KeyCode = 23
	KeyU            KeyCode = 24
	KeyV            KeyCode = 25
	KeyW            KeyCode = 26
	KeyX            KeyCode = 27
	KeyY            KeyCode = 28
	KeyZ            KeyCode = 29
	KeyUp           KeyCode = 200
	KeyDown         KeyCode = 208
	KeyLeft         KeyCode = 203
	KeyRight        KeyCode = 205
	KeySpace        KeyCode = 44
	KeyTab          KeyCode = 43
	KeyEscape       KeyCode = 41
	KeyBackspace    KeyCode = 42
	KeyEnter        KeyCode = 40
	Key0            KeyCode = 39
	Key1            KeyCode = 30
	Key2            KeyCode = 31
	Key3            KeyCode = 32
	Key4            KeyCode = 33
	Key5            KeyCode = 34
	Key6            KeyCode = 35
	Key7            KeyCode = 36
	Key8            KeyCode = 37
	Key9            KeyCode = 38
	KeyLeftShift    KeyCode = 225
	KeyRightShift   KeyCode = 229
	KeyLeftCtrl     KeyCode = 224
	KeyRightCtrl    KeyCode = 228
	KeyLeftAlt      KeyCode = 226
	KeyRightAlt     KeyCode = 230
	KeyLeftMeta     KeyCode = 227
	KeyRightMeta    KeyCode = 231
	KeyReturn       KeyCode = 40
	KeyNumPadEnter  KeyCode = 88
	KeyHome         KeyCode = 199
	KeyEnd          KeyCode = 213
	KeyInsert       KeyCode = 210
	KeyDelete       KeyCode = 212
	KeyPageUp       KeyCode = 211
	KeyPageDown     KeyCode = 214
	KeyF            KeyCode = 9
	KeyF1           KeyCode = 58
	KeyF2           KeyCode = 59
	KeyF3           KeyCode = 60
	KeyF4           KeyCode = 61
	KeyF5           KeyCode = 62
	KeyF6           KeyCode = 63
	KeyF7           KeyCode = 64
	KeyF8           KeyCode = 65
	KeyF9           KeyCode = 66
	KeyF10          KeyCode = 67
	KeyF11          KeyCode = 68
	KeyF12          KeyCode = 69
	KeyBackslash    KeyCode = 49
	KeyOpenBracket  KeyCode = 47
	KeyCloseBracket KeyCode = 48
	KeySemicolon    KeyCode = 51
	KeyApostrophe   KeyCode = 52
	KeyGrave        KeyCode = 53
	KeyComma        KeyCode = 54
	KeyPeriod       KeyCode = 55
	KeySlash        KeyCode = 56
	KeyMinus        KeyCode = 45
	KeyEqual        KeyCode = 46
	KeypadPlus      KeyCode = 87
	KeypadMinus     KeyCode = 78
	KeypadEquals    KeyCode = 103
)
