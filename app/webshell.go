package app

import (
	"errors"

	"github.com/wenfang/guigo/platform"
)

// The web half of the original's root package: the bridge, the TypeScript
// client, the page callbacks of WindowHandler. Guigo builds without web
// views, so these answer as pages that never were, and the generation of
// a client does nothing.

// writeClient wrote the TypeScript client of the bridge; there is no
// bridge, so it writes nothing.
func writeClient(path string) error { return nil }

// sendActive told the page of a window whether it is drawn as active;
// there are no pages, and a window with native UI starts active.
func (w *Window) sendActive() {}

var errNoPage = errors.New("guigo: the window shows Content, not a web page")

// The web callbacks of platform.WindowHandler. No page ever loads, so
// none of them has anything to tell the app: navigations, loads, titles
// and permissions never happen; downloads and schemes do not exist.

func (h *windowHandler) Message(msg string) {}

func (h *windowHandler) WillNavigate(nav platform.Navigation) bool { return true }

func (h *windowHandler) NavigationStarted(url string) {}

func (h *windowHandler) NavigationCommitted(url string) {}

func (h *windowHandler) LoadFinished() {}

func (h *windowHandler) LoadFailed(url string, code int, description string) {}

func (h *windowHandler) TitleChanged(title string) {}

func (h *windowHandler) NewWindow(req platform.NewWindowRequest) platform.Window {
	return nil // window.open() has no page to open into
}

func (h *windowHandler) ClosedByPage() {}

func (h *windowHandler) RenderProcessGone(reason string) {}

func (h *windowHandler) AudibleChanged(audible bool) {}

func (h *windowHandler) ZoomChanged() {}

func (h *windowHandler) CaptureStateChanged(kind platform.CaptureKind, state platform.CaptureState) {
}

func (h *windowHandler) SchemeRequest(req *platform.SchemeRequest) {}

func (h *windowHandler) DownloadStarted(url, suggestedName string) string { return "" }

func (h *windowHandler) DownloadFinished(url, path string, err error) {}

func (h *windowHandler) SchemeDownload(url string) {}

func (h *windowHandler) PermissionRequested(kinds []string, origin string) bool { return false }

func (h *windowHandler) AuthRequested(req platform.AuthRequest) platform.AuthResponse {
	return platform.AuthResponse{}
}

func (h *windowHandler) ClientCertificateRequested(req platform.ClientCertificateRequest) platform.ClientCertificateResponse {
	return platform.ClientCertificateResponse{}
}

func (h *windowHandler) HandlesClientCertificates() bool { return false }

func (h *windowHandler) CertificateError(e platform.CertificateError) bool { return false }

func (h *windowHandler) HandlesCertificateErrors() bool { return false }

func (h *windowHandler) ContextMenu(m *platform.ContextMenu) platform.ContextMenuResponse {
	return platform.ContextMenuResponse{}
}

func (h *windowHandler) HandlesContextMenu() bool { return false }

// Stubs of the window methods the page half of the original defined.

// escape told the page of an Escape key press; there are no pages, and
// the content of a guigo window hears keys itself.
func (w *Window) escape() bool { return false }

// placeWebViews placed the web views of a content window; there are none.
func (w *Window) placeWebViews(_ []platform.WebViewPlacement) {}

// setFlyoutSize sized the window of a flyout to its content; guigo has no
// flyouts.
func (w *Window) setFlyoutSize(width, height int) bool { return false }

// top is the window itself: the original returned the top window of the
// page session a flyout belonged to.
func (w *Window) top() *Window { return w }

// zoomChanged told the page of a zoom change; there are no pages.
func (w *Window) zoomChanged() {}

// stopNativeCalls failed the page calls of the bridge pending on the
// event loop; there is no bridge.
func stopNativeCalls() {}

// pagesLocaleChanged told the pages of a locale change; there are no
// pages.
func pagesLocaleChanged(locale string) {}

// flyoutOptions configured a flyout: a panel window that sizes itself to
// its content. The original flew them out of pages; guigo keeps the type
// for the window plumbing, but nothing creates one.
type flyoutOptions struct {
	flyout *platform.Flyout
	tray   *Tray
	fit    *fitContent
}

// placeFlyouts kept a flyout's windows over it; guigo has no flyouts.
func (w *Window) placeFlyouts() {}

// sendTitleBar told the page of a title bar change; there are no pages.
func (w *Window) sendTitleBar() {}
