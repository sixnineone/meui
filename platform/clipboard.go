package platform

import "sync"

// GlobalClipboard is the toolkit-wide clipboard. Text goes to the OS
// clipboard when the platform layer is available (SDL3 on desktop); a
// memory mirror always backs it so copy/paste works inside the app and
// in headless tests regardless of platform support.
var GlobalClipboard = &Clipboard{}

// clipboardIO is installed by a window backend. It is optional: without it the
// clipboard still works inside the app, which is what headless tests use.
var clipboardIO struct {
	get func() string
	set func(string)
}

// SetClipboardIO installs the operating-system clipboard. A backend calls this
// once during initialization; nil restores the memory-only behaviour.
func SetClipboardIO(get func() string, set func(string)) {
	clipboardIO.get, clipboardIO.set = get, set
}

// Clipboard stores text for cut/copy/paste. SetText mirrors to the OS
// clipboard; GetText prefers it and falls back to the in-memory mirror
// (e.g. headless tests, platforms without clipboard support).
type Clipboard struct {
	mu     sync.RWMutex
	memory string
}

// SetText places text on the clipboard.
func (c *Clipboard) SetText(text string) {
	c.mu.Lock()
	c.memory = text
	c.mu.Unlock()
	if clipboardIO.set != nil {
		clipboardIO.set(text)
	}
}

// GetText returns the clipboard text: the OS clipboard when it has
// content, otherwise the in-memory mirror.
func (c *Clipboard) GetText() string {
	if clipboardIO.get != nil {
		if s := clipboardIO.get(); s != "" {
			return s
		}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.memory
}
