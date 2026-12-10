//go:build windows && (amd64 || arm64)

package windows

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"github.com/wenfang/guigo/platform"
)

// The web view half of platform.Window (Page) has no backing in guigo:
// windows show native UI only (WindowOptions.Content), the web view
// half of the original was left out. These stubs keep *window a
// platform.Window; each fails or answers as a page that never was.

// webViewBuilt tells that the app was built without its web views.
const webViewBuilt = false

// backendName is the backend's Name (app.go).
const backendName = "windows"

// Vtable slots of WebView2's interfaces that the native half still
// touches: the zoom of a window's content (testhooks.go) and the bounds
// of its accessibility tree (abi_amd64.go). The rest of the slots left
// with the web view files.
const (
	ctlPutBounds     = 6
	ctlGetZoomFactor = 7
	ctlPutZoomFactor = 8
)

// Roots of the registry (deeplink.go, login.go, and the defaults the
// web view files read).
const (
	hkeyCurrentUser  = 0x80000001
	hkeyLocalMachine = 0x80000002
	keyQueryValue    = 0x0001
)

// timerWebView is the window's timer that asks a page again to load
// (webview.go's); no page asks again, and nothing sets the timer.
const timerWebView = 2

// Vtable slots of WebView2's interfaces that kept files still name: the
// environment's provider of a page's accessibility tree
// (surface_access.go, which a nil env never reaches), the drag slots of
// a page's composition controller (surface_drop.go, which a nil web
// view never reaches), the profile's color scheme (system.go, a nil
// webview skips it) and the page settings of the test hooks
// (testhooks.go, which a nil webview skips).
const (
	env4GetAutomationProviderForWindow      = 11 // ICoreWebView2Environment4
	comp3DragEnter                          = 12
	comp3DragLeave                          = 13
	comp3DragOver                           = 14
	comp3Drop                               = 15
	ctlNotifyParentWindowPositionChanged    = 23 // ICoreWebView2Controller
	ctlClose                                = 24 // ICoreWebView2Controller
	ctlMoveFocus                            = 12 // ICoreWebView2Controller (activation_test.go)
	ctl2PutDefaultBackgroundColor           = 27 // ICoreWebView2Controller2
	profilePutPreferredColorScheme          = 9  // ICoreWebView2Profile
	setGetIsZoomControlEnabled              = 17
	set3GetAreBrowserAcceleratorKeysEnabled = 23
	set4GetIsGeneralAutofillEnabled         = 27
	set5GetIsPinchZoomEnabled               = 29
	set6GetIsSwipeNavigationEnabled         = 31
	wv13GetProfile                          = 105 // ICoreWebView2_13
)

// IIDs of the interfaces above.
var (
	iidICoreWebView2Environment4 = guid("20944379-6dcf-41d6-a0a0-abc0fc50de0d")
	iidICoreWebView2Controller2  = guid("c979903e-d4ca-4228-92eb-47ee3fa96eab")
	iidICoreWebView2Settings3    = guid("fdb5ab74-af33-4854-84f0-0a631deb5eba")
	iidICoreWebView2Settings4    = guid("cb56846c-4168-4d53-b04f-03b6d6796ff2")
	iidICoreWebView2Settings6    = guid("11cb3acd-9bc8-43b8-83bf-f40753714f87")
	iidICoreWebView2_13          = guid("f75f09a8-667e-4983-88d6-c8773f315e84")
)

// errBuiltWithoutWebView is what a window or a web view that shows a
// page reports: no page exists to show.
var errBuiltWithoutWebView = errors.New("guigo: built with the tag guigo_nowebview, the app shows native UI only (WindowOptions.Content), not web pages")

// startEnvironment prepares the page host of a window; guigo has none,
// so a window that shows a page reports errBuiltWithoutWebView
// (NewWindow returns it).
func (b *Backend) startEnvironment(*platform.WindowOptions) error {
	return errBuiltWithoutWebView
}

// WebViewAvailable reports whether the app's web views are usable; they
// are not in guigo.
func (b *Backend) WebViewAvailable() bool { return false }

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

// DroppedFiles returns the paths of the files of the latest drop on the
// window, once the app asks. The drop handlers of surface_drop.go keep
// them; the app takes them once.
func (w *window) DroppedFiles() []string {
	paths := w.dropped
	w.dropped = nil
	return paths
}

// focusedWebView was the child window whose page has the keyboard, which
// the menus asked for. No page exists, so none.
func (w *window) focusedWebView() *window { return nil }

// top returns the window that shows w: its host for a web view. No
// window is a web view, so w itself.
func (w *window) top() *window { return w }

// focusWebView gave the keyboard to the window's page; none exists.
func (w *window) focusWebView() {}

// withWebView ran fn once the window's page existed; none does, so fn
// never runs.
func (w *window) withWebView(fn func()) {}

// failPending failed the calls a page never answered; none was made.
func (w *window) failPending(err error) {}

// asksAgain told that the window's page wants asking again to load; none
// loads.
func (w *window) asksAgain() bool { return false }

// createWebView made the window's page; guigo windows show native UI
// only, so a content-less window is an error, as the core has no other
// window kind to make.
func (w *window) createWebView() { panic(errBuiltWithoutWebView) }

// resizeWebView laid the window's page out at the window's size; none
// exists.
func (w *window) resizeWebView() {}

// placeEmbedded put the embedded views of the window where the content
// placed them; none exists.
func (w *window) placeEmbedded() {}

// closeWebView destroyed the window's page; none exists.
func (w *window) closeWebView() {}

// closeWebViews destroyed the window's pages; none exists.
func (w *window) closeWebViews() {}

// leavePageFullScreen left the page's full screen; no page goes to one.
func (w *window) leavePageFullScreen() {}

// zoomFactorChanged told the app that the page's zoom changed; no page
// zooms.
func (w *window) zoomFactorChanged() {}

// pageAccelerator told whether an accelerator belongs to the window's
// page, as its id; no page holds any.
func (w *window) pageAccelerator(key accelKey) (uint16, bool) { return 0, false }

// devtools called a devtools method of the window's page; none exists,
// so done gets errBuiltWithoutWebView.
func (w *window) devtools(method, params string, done func(answer string, err error)) {
	if done != nil {
		done("", errBuiltWithoutWebView)
	}
}

// TabInto gave the page the keyboard as Tab does; no page takes it.
func (w *window) TabInto(back bool) {}

// pagePoint turned pixels in the window into coordinates of its page;
// no page keeps any.
func (w *window) pagePoint(pt uintptr) uintptr { return pt }

// automationProvider was the UI Automation provider of the window's
// page, which the window's own offers fell through to; none exists, so
// the fall-through stops (surface_access.go checks for 0).
func (w *window) automationProvider() uintptr { return 0 }

// pinching reports whether a wheel message is a touchpad's pinch, which
// Windows sends as scrolling by less than a notch with Ctrl held.
func pinching(m uint32, wp uintptr) bool {
	return m == wmMouseWheel && int16(hiword(wp))%120 != 0 && loword(wp)&0x0008 != 0 // MK_CONTROL
}

// webViewAt returned the web view under the pointer; none.
func (s *surface) webViewAt(x, y float64) *window { return nil }

// NewWebView created a web view under the surface; guigo has none.
func (s *surface) NewWebView(opts *platform.WindowOptions, h platform.WindowHandler) (platform.WebView, error) {
	return nil, errBuiltWithoutWebView
}

// PlaceWebViews shows the web views of the surface where the content's
// placements put them; none exists.
func (s *surface) PlaceWebViews(views []platform.WebViewPlacement) {}

// forwardMouse gave a mouse message to the web view under the pointer;
// none exists, so the surface keeps every message.
func (s *surface) forwardMouse(m uint32, wp, lp uintptr) bool { return false }

// mouseLeft told the web view the pointer was over that it left; none
// was.
func (s *surface) mouseLeft() {}

// webCursor reported that the pointer shows a page's cursor; no page
// chooses one.
func (s *surface) webCursor() bool { return false }

// webLayer was the DirectComposition tree that put the web views under
// the surface's content; no web view shows, so the layer never is.
type webLayer struct {
	dcomp uintptr
}

// commit applied the layer's changes; there are none.
func (l *webLayer) commit() {}

// pendingCall was a call that waited for a page's answer; none is made.
type pendingCall struct{}

// schemeResponse was the answer of the app to a page's request; no page
// requests.
type schemeResponse struct{}

// keptDownloads kept the page downloads the app watched; none starts.
var keptDownloads struct {
	clear func(*window)
}

// checkCookieViews re-checked the windows of cookie prompts; no cookie
// store keeps any.
var checkCookieViews func(*Backend)

// timerCookieView is the application window's timer that checks the
// windows of cookie prompts again (app.go's wmTimer); it never fires,
// as checkCookieViews stays nil.
const timerCookieView = 4

// closeCookieViewNow closed the hidden window that waited for a cookie
// prompt; no cookie store keeps one, so there is nothing to close.
func (b *Backend) closeCookieViewNow() {}

// regDWORD reads a DWORD value, reporting whether it exists.
func regDWORD(root uintptr, path, name string) (uint32, bool) {
	var key uintptr
	if r, _, _ := procRegOpenKeyExW.Call(root, uintptr(unsafe.Pointer(u16(path))), 0, keyQueryValue, uintptr(unsafe.Pointer(&key))); r != 0 {
		return 0, false
	}
	defer procRegCloseKey.Call(key)
	var typ, v uint32
	size := uint32(4)
	if r, _, _ := procRegQueryValueExW.Call(key, uintptr(unsafe.Pointer(u16(name))), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&size))); r != 0 {
		return 0, false
	}
	return v, true
}

// withoutAmpersands strips the ampersands of a menu label's mnemonics:
// &File becomes File, and && keeps one ampersand.
func withoutAmpersands(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '&' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// devtoolsFailure is the error of method, which failed with err and
// answer, the protocol's: {"error":{"code":…,"message":…},"id":…}, with
// its message. An evaluation whose document went away is ErrNavigated:
// Chromium fails what it waits for then, before the next document
// commits. The callers that tell apps their errors call it, not devtools,
// which the default menus' Paste reaches in every app.
func devtoolsFailure(method, answer string, err error) error {
	var a any
	_ = json.Unmarshal([]byte(answer), &a)
	top, _ := a.(map[string]any)
	e, _ := top["error"].(map[string]any)
	code, _ := e["code"].(float64)
	message, _ := e["message"].(string)
	switch {
	case method == "Runtime.evaluate" && code == -32000 && message == "Inspected target navigated or closed":
		return platform.ErrNavigated
	case message != "":
		return fmt.Errorf("%w: %s", err, message)
	}
	return err
}

// The cookie store and network session of cookies.go: data kept for
// pages; nothing keeps any, so the stubs answer empty. cookieStore was
// the backend's stores of cookie prompts; a guigo backend keeps none.
type cookieStore struct{}

type dataStore struct{}

// Close lets the store go once the backend no longer needs it.
func (s *dataStore) Close() {}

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

func (a appController) ClearCookies(store platform.DataStore, done func(error)) {
	done(nil)
}

// CompileContentRules compiled content rule lists for SetContentRules.
// No page loads, so done gets a nil list.
func (a appController) CompileContentRules(_, _, _ string, done func(list any, err error)) {
	done(nil, nil)
}
