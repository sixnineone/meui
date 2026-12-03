package platform

// VideoDriver is the backend's windowing driver name ("x11", "wayland",
// "windows", "cocoa", ...). The toolkit uses it only for behaviour that
// differs by window manager; an unset backend keeps the native-drag default.
var videoDriver string

// SetVideoDriver is installed once by the window backend during startup.
func SetVideoDriver(name string) { videoDriver = name }

// CurrentVideoDriver returns the installed driver name, or "" when no backend
// has registered one.
func CurrentVideoDriver() string { return videoDriver }
