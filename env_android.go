//go:build android

package meui

/*
#include <stdlib.h>
#include <string.h>
static int meui_sysprop(const char* name, char* buf, int bufsz) {
	extern int __system_property_get(const char*, char*);
	if (!name || !buf || bufsz <= 0) return 0;
	int n = __system_property_get(name, buf);
	if (n >= bufsz) n = bufsz - 1;
	buf[n] = 0;
	return n;
}
*/
import "C"
import (
	"os"
	"strings"
	"unsafe"
)

// envFlag returns os.Getenv(name), falling back to the
// debug.meui.<lowername> system property on Android (zygote-launched
// processes never see shell env vars; adb setprop is the way in).
func envFlag(name string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	prop := "debug.meui." + strings.ToLower(strings.TrimPrefix(name, "MEUI_"))
	cname := C.CString(prop)
	defer C.free(unsafe.Pointer(cname))
	var buf [128]C.char
	if C.meui_sysprop(cname, (*C.char)(unsafe.Pointer(&buf[0])), 128) > 0 {
		return C.GoString(&buf[0])
	}
	return ""
}
