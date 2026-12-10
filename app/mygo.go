// Package mygo is a desktop application framework written in pure Go,
// without cgo. Each window shows a user interface that Guigo draws itself,
// on the GPU where it can, with package
// [github.com/wenfang/guigo/ui].
//
// A window takes a view, a function of the app's state that builds its
// interface each frame:
//
//	mygo.NewWindow(mygo.WindowOptions{Title: "Counter", Content: ui.View(app.view)})
//
// The rest of the package covers the desktop: App (the lifecycle, deep
// links, file associations, the Dock), Window, NewMenu and NewTray, Dialog,
// NewNotification, Clipboard, Shell, Screen, Theme, Power, GlobalShortcut,
// Protocol (custom URL schemes served by an http.Handler) and Updater. The
// guides in the repository's docs directory show how they fit together.
//
// # Threading
//
// The system's UI toolkits (AppKit, GTK, Win32) must be driven from the
// process' main thread. MyGo locks the main goroutine to the main thread
// during package initialization, so App.Run must be called from main().
// Every other function and method in this package is safe to call from any
// goroutine: calls made off the main thread are forwarded to it and wait for
// the result.
//
// Before App.Run, main sets the app up: it binds services, adds listeners
// and makes settings, such as Theme.SetSource, which apply once the app
// starts. Calls that need the running app, such as the clipboard, displays
// or dialogs, panic when main makes them before Run; other goroutines wait
// for the app to start.
//
// Event listeners (OnClose, OnFocus, ...) run on the main thread; keep them
// short and move slow work to a goroutine. Methods of bound services run on
// goroutines of their own, one per call, so they may block.
package app

import (
	"runtime"
	"sync"

	"github.com/wenfang/guigo/platform"
)

// Version is the MyGo version.
const Version = "1.0.0-beta.10"

func init() {
	// Cocoa, GTK and Win32 all require the UI to live on the thread that
	// started the process. Keep the main goroutine there.
	runtime.LockOSThread()
}

var (
	backendOnce sync.Once
	theBackend  platform.Backend
)

// backend returns the platform backend, creating it on first use.
func backend() platform.Backend {
	backendOnce.Do(func() { theBackend = newBackend() })
	return theBackend
}
