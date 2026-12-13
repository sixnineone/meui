package meui

import (
	"fmt"
	"os"
	"time"

	"github.com/sixnineone/meui/platform"
)

func appDataDirPath() (string, error) {
	ref, err := platform.AppDataDir("meui-trace")
	if err != nil {
		return "", err
	}
	return ref.DisplayPath(), nil
}

// traceFocusHit appends one line per press to the app trace file when
// MEUI_EVENT_DEBUG is on. It exists to diagnose the soft-keyboard
// focus handoff (why focusedChild is not the tapped field); remove
// once the handoff is verified on device.
func traceFocusHit(hit, focus Widget, x, y float32) {
	path := "meui-trace.txt"
	if ref, err := appDataDirPath(); err == nil && ref != "" {
		path = ref + "/meui-trace.txt"
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s hit=%T focus=%T at (%.0f,%.0f)\n",
		time.Now().Format("15:04:05.000"), hit, focus, x, y)
}
