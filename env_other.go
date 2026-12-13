//go:build !android

package meui

import "os"

func envFlag(name string) string { return os.Getenv(name) }
