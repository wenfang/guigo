//go:build darwin && !ios

package darwin

import (
	"github.com/ebitengine/purego/objc"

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
func (w *window) SetContentRules(lists []any)                  {}

func (w *window) CallAsyncFunction(body string, cb func(result string, err error)) {
	cb("", errBuiltWithoutWebView)
}

func (w *window) SetZoom(factor float64) {}
func (w *window) Zoom() float64          { return 1 }
func (w *window) SetUserAgent(ua string) {}
func (w *window) UserAgent() string      { return "" }

func (w *window) ProcessID() int    { return 0 }
func (w *window) GPUProcessID() int { return 0 }

func (w *window) IsAudible() bool    { return false }
func (w *window) SetAudioMuted(bool) {}
func (w *window) IsAudioMuted() bool { return false }

func (w *window) CaptureState(platform.CaptureKind) platform.CaptureState {
	return platform.CaptureNone
}
func (w *window) SetCaptureState(platform.CaptureKind, platform.CaptureState) {}
func (w *window) TogglePictureInPicture()                                     {}
func (w *window) PictureInPictureActive(cb func(active bool))                 { cb(false) }

func (w *window) SessionState() []byte            { return nil }
func (w *window) RestoreSessionState([]byte) bool { return false }

func (w *window) OpenDevTools()          {}
func (w *window) CloseDevTools()         {}
func (w *window) IsDevToolsOpened() bool { return false }

func (w *window) CapturePage(cb func(png []byte, err error)) { cb(nil, errBuiltWithoutWebView) }
func (w *window) PrintToPDF(opts platform.PDFOptions, cb func(pdf []byte, err error)) {
	cb(nil, errBuiltWithoutWebView)
}
func (w *window) Print() {}

// The pieces the kept native code calls of the web view half, stubbed to
// their never-was answers.

// webKitClass tells that no class of WebKit is there.
func webKitClass(name string) bool { return false }

// openWebKit would load the WebKit framework; without it a page cannot
// be shown.
func openWebKit() { panic(errBuiltWithoutWebView) }

// webViewOf finds the window of a web view; there are none.
func webViewOf(view id) *window { return nil }

// tabOut would give the keyboard from a web view back to the content.
func (w *window) tabOut(back bool) {}

// registerClipViewClass would register the view class that clips a web
// view's scrolls; there are none.
func registerClipViewClass() {}

// clipBackground would paint a web view's background; a surface paints
// its own.
func (w *window) clipBackground(c platform.Color) {}

// closeWebView would close a window's web view; there is none.
func (w *window) closeWebView() {}

// closeWebViews would close a window's web views; there are none.
func (w *window) closeWebViews() {}

// webViewAt finds the web view under a point of the surface; there are
// none.
func (s *surface) webViewAt(x, y float64) *window { return nil }

// contextItemClicked would answer a click on an item of a page's context
// menu; pages have none.
func contextItemClicked(self id, _ objc.SEL, item id) {}

// CompileContentRules makes a content rule list of rules, in WebKit's
// format; pages load none, so it is done at once with no list.
func (a appController) CompileContentRules(_, _, _ string, done func(list any, err error)) {
	done(nil, nil)
}

// NewWebView would make a web view under the surface; there are none.
func (s *surface) NewWebView(opts *platform.WindowOptions, h platform.WindowHandler) (platform.WebView, error) {
	return nil, errBuiltWithoutWebView
}

// PlaceWebViews would show the surface's web views where the content's
// last frame shows them; there are none.
func (s *surface) PlaceWebViews(views []platform.WebViewPlacement) {}

// registerSchemeHandler would register the app's URL schemes with
// WebKit; no page loads from them.
func registerSchemeHandler() {}

// nsWindowBelow is NSWindowBelow, for addSubview:positioned:relativeTo:.
const nsWindowBelow = ^uintptr(0)

// dataStore is a website data store; pages store nothing.
type dataStore struct{}

// Close lets the store go once the backend no longer needs it.
func (s *dataStore) Close() {}

func (a appController) NewDataStore(opts platform.DataStoreOptions) (platform.DataStore, error) {
	return nil, errBuiltWithoutWebView
}

// removeData would delete the data of types pages stored in store; they
// store none, so it is done at once.
func (a appController) removeData(store platform.DataStore, types platform.SiteData, done func(error)) {
	done(nil)
}

func (a appController) ListCookies(s platform.DataStore, rawURL string, done func([]platform.Cookie, error)) {
	done(nil, nil)
}

func (a appController) SetCookie(s platform.DataStore, c platform.Cookie, done func(error)) {
	done(nil)
}

func (a appController) DeleteCookie(s platform.DataStore, key platform.CookieKey, done func(error)) {
	done(nil)
}

func (a appController) ClearCookies(s platform.DataStore, done func(error)) { done(nil) }
