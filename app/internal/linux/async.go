//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"sync"

	"github.com/ebitengine/purego"

	"github.com/wenfang/guigo/platform"
)

// The async helpers and callbacks here were in window_web.go in the
// original: asynchronous GIO calls are general, the web-specific ones are
// stubbed out — guigo's windows show native UI only.

// pending holds callbacks of asynchronous GIO operations by id.
var pending = &asyncCalls{m: map[ptr]func(source, res ptr){}}

type asyncCalls struct {
	mu   sync.Mutex
	next ptr
	m    map[ptr]func(source, res ptr)
}

func (a *asyncCalls) add(fn func(source, res ptr)) ptr {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.next++
	a.m[a.next] = fn
	return a.next
}

func (a *asyncCalls) take(id ptr) func(source, res ptr) {
	a.mu.Lock()
	defer a.mu.Unlock()
	fn := a.m[id]
	delete(a.m, id)
	return fn
}

// cbAsyncReady runs the pending call an async GIO operation finished.
var cbAsyncReady = purego.NewCallback(func(source, res, data ptr) {
	if fn := pending.take(data); fn != nil {
		fn(source, res)
	}
})

// The web-only callback initializers are no-ops: guigo builds without
// WebKitGTK (the tag guigo_nowebview is always in force).
func initDownloadCallbacks()    {}
func initAuthCallbacks()        {}
func initContextMenuCallbacks() {}
func initWebViewCallbacks()     {}

// ClearCookies does nothing: there are no web views to clear.
func (a appController) ClearCookies(_ platform.DataStore, done func(error)) { done(nil) }
