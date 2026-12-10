//go:build windows && (amd64 || arm64)

package windows

import (
	"runtime"
	"testing"
)

// comInit initializes COM on the test's thread, as a window's thread
// runs; the test releases it once done.
func comInit(t *testing.T) {
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	procCoInitializeEx.Call(0, coinitApartmentThreaded)
}
