//go:build darwin && !ios

package darwin

import "github.com/wenfang/guigo/platform"

// The core reaches a window's input region through the interface alone.
var _ platform.InputRegionWindow = (*window)(nil)
