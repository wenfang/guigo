//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"github.com/ebitengine/purego"

	"github.com/wenfang/guigo/platform"
)

// The web view half of platform.Window (Page) has no backing in guigo:
// windows show native UI only (WindowOptions.Content), the web view
// half of the original was left out. These stubs keep *window a
// platform.Window; each fails or answers as a page that never was.

func (w *window) LoadURL(url string)                           { panic(errBuiltWithoutWebView) }
func (w *window) LoadHTML(html, baseURL string)                { panic(errBuiltWithoutWebView) }
func (w *window) LoadFile(path, readAccessDir string)          { panic(errBuiltWithoutWebView) }
func (w *window) Reload(ignoreCache bool)                      { panic(errBuiltWithoutWebView) }
func (w *window) StopLoading()                                 {}
func (w *window) GoBack()                                      {}
func (w *window) GoForward()                                   {}
func (w *window) CanGoBack() bool                              { return false }
func (w *window) CanGoForward() bool                           { return false }
func (w *window) URL() string                                  { return "" }
func (w *window) IsLoading() bool                              { return false }
func (w *window) Eval(js string)                               { panic(errBuiltWithoutWebView) }
func (w *window) SetUserScripts(scripts []platform.UserScript) {}

func (w *window) SetContentRules(lists []any) {}

func (w *window) CallAsyncFunction(body string, cb func(result string, err error)) {
	cb("", errBuiltWithoutWebView)
}

func (w *window) SetZoom(factor float64)   {}
func (w *window) Zoom() float64            { return 1 }
func (w *window) SetUserAgent(ua string)   {}
func (w *window) UserAgent() string        { return "" }
func (w *window) ProcessID() int           { return 0 }
func (w *window) GPUProcessID() int        { return 0 }
func (w *window) IsAudible() bool          { return false }
func (w *window) SetAudioMuted(muted bool) {}
func (w *window) IsAudioMuted() bool       { return false }

func (w *window) CaptureState(kind platform.CaptureKind) platform.CaptureState {
	return platform.CaptureNone
}

func (w *window) SetCaptureState(kind platform.CaptureKind, state platform.CaptureState) {}
func (w *window) TogglePictureInPicture()                                                {}
func (w *window) PictureInPictureActive(cb func(active bool))                            { cb(false) }
func (w *window) SessionState() []byte                                                   { return nil }
func (w *window) RestoreSessionState(state []byte) bool                                  { return false }
func (w *window) OpenDevTools()                                                          {}
func (w *window) CloseDevTools()                                                         {}
func (w *window) IsDevToolsOpened() bool                                                 { return false }
func (w *window) CapturePage(cb func(png []byte, err error)) {
	cb(nil, errBuiltWithoutWebView)
}

func (w *window) PrintToPDF(opts platform.PDFOptions, cb func(pdf []byte, err error)) {
	cb(nil, errBuiltWithoutWebView)
}

func (w *window) Print() {}

// focusedWebView was a method of webview.go: the menu asked it for the
// child window whose page has the keyboard. No page exists, so none.
func (w *window) focusedWebView() *window { return nil }

// top returns the window that shows w: its host for a web view. No
// window is a web view, so w itself.
func (w *window) top() *window { return w }

// CompileContentRules compiled content rule lists for SetContentRules.
// No page loads, so done gets a nil list.
func (a appController) CompileContentRules(_, _, _ string, done func(list any, err error)) {
	done(nil, nil)
}

// clipViews found web views by their clip; no web view exists, so the
// map stays empty forever.
var clipViews = map[ptr]*window{}

// placeWebViews moved the web views where placements put them; none.
func (s *surface) placeWebViews() {}

// webViewAt returned the web view under the pointer; none.
func (s *surface) webViewAt(x, y float64) *window { return nil }

// NewWebView created a web view under the surface; guigo has none.
func (s *surface) NewWebView(opts *platform.WindowOptions, h platform.WindowHandler) (platform.WebView, error) {
	return nil, errBuiltWithoutWebView
}

// The cookie store and network session types of cookies.go/webview.go:
// data kept for pages; nothing keeps any, so the stubs answer empty.
// dataStore kept a web context and a network session for pages; a guigo
// store keeps none.
type dataStore struct {
	ctx     ptr
	session ptr
	schemes map[string]bool
}

// Close lets the store go once the backend no longer needs it.
func (s *dataStore) Close() {}

// networkSession returned the network session of store, the default one
// for others: no page used any.
func networkSession(store platform.DataStore) ptr {
	if s, ok := store.(*dataStore); ok {
		return s.session
	}
	return webkitNetworkSessionGetDefault()
}

// websiteDataTypes returns the WebKitWebsiteDataTypes of types.
func websiteDataTypes(types platform.SiteData) uint32 {
	if types.All() {
		return 1<<12 - 1 // WEBKIT_WEBSITE_DATA_ALL
	}
	var out uint32
	if types&platform.SiteDataCookies != 0 {
		out |= 1 << 6 // COOKIES
	}
	if types&platform.SiteDataLocalStorage != 0 {
		out |= 1<<3 | 1<<4 // SESSION_STORAGE, LOCAL_STORAGE
	}
	if types&platform.SiteDataIndexedDB != 0 {
		out |= 1 << 5 // INDEXEDDB
	}
	return out
}

// NewDataStore made a website data store; guigo makes one that keeps
// nothing, so every cookie or data call on it answers empty.
func (a appController) NewDataStore(opts platform.DataStoreOptions) (platform.DataStore, error) {
	return &dataStore{}, nil
}

func (a appController) ListCookies(store platform.DataStore, url string, done func([]platform.Cookie, error)) {
	done(nil, nil)
}

func (a appController) SetCookie(store platform.DataStore, cookie platform.Cookie, done func(error)) {
	done(nil)
}

func (a appController) DeleteCookie(store platform.DataStore, key platform.CookieKey, done func(error)) {
	done(nil)
}

// closeWebView destroyed the web view and its clip; none exists.
func (w *window) closeWebView() {}

// snapshotClip drew the web view of its clip inside its corners; no
// clip exists, so GTK's own snapshot runs.
func (w *window) snapshotClip(clip, snapshot ptr) {
	purego.SyscallN(parentSnapshot, clip, snapshot)
}

// clipFocus was the focus function of the clip of a web view, which GTK
// called as it moved the keyboard with Tab past the page's ends: the
// content took the keyboard back. No web view, so the keyboard never
// moves from a clip.
func (w *window) clipFocus(direction int32) (moved, ok bool) {
	return false, false
}

// The WebView half of *window (the child windows a surface's content
// placed): they report as a page that never was.

func (w *window) TabInto(back bool) {}

// PlaceWebViews shows the web views of the surface where the content's
// placements put them; none exists.
func (s *surface) PlaceWebViews(views []platform.WebViewPlacement) {}

// createWebView made the window's page (window_web.go); guigo windows
// show native UI only, so a content-less window is an error, as the
// core has no other window kind to make.
func (w *window) createWebView() { panic(errBuiltWithoutWebView) }

// closeWebViews destroyed the web views of the window; none exists.
func (w *window) closeWebViews() {}

// webViewPressed told the content that a button went down on a web view;
// none exists.
func (w *window) webViewPressed(x, y float64, button uint32, mods platform.Modifiers) {}

// initWebCallbacks connected the callbacks of pages; none loads.
func initWebCallbacks() {}
