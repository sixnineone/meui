package platform

// OrientationLock asks the OS to keep the app in one orientation. It is a
// request, not a guarantee: multi-window and some devices may ignore it.
type OrientationLock int

const (
	OrientationUnlocked OrientationLock = iota
	OrientationLockPortrait
	OrientationLockLandscape
	OrientationLockCurrent
)

func (o OrientationLock) String() string {
	switch o {
	case OrientationLockPortrait:
		return "portrait"
	case OrientationLockLandscape:
		return "landscape"
	case OrientationLockCurrent:
		return "current"
	default:
		return "unlocked"
	}
}

// Screen controls the device display for this app: keeping it awake and
// locking orientation. Both are best-effort and return an error when the
// platform cannot honour them.
type Screen interface {
	SetKeepAwake(on bool) error
	SetOrientationLock(lock OrientationLock) error
}
