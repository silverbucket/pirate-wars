//go:build capture || play

package main

import (
	"fmt"
	"os"
)

// toolWindow is the window the picture tools open. Set WINDOW=1920x1080 to
// try another size.
func toolWindow() (w, h int) {
	if _, err := fmt.Sscanf(os.Getenv("WINDOW"), "%dx%d", &w, &h); err != nil {
		return 1280, 800
	}
	return w, h
}
