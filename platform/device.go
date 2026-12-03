package platform

// DeviceInfo is the stable, app-facing description of the running device and
// application. OS-specific implementation names stay out of it.
type DeviceInfo struct {
	Manufacturer string
	Model        string
	OSName       string
	OSVersion    string
	Locale       string
	AppID        string
	AppVersion   string
}
