
package linux

import "errors"

// The tag guigo_nowebview builds the backend without web views, for apps
// whose windows all show native UI (WindowOptions.Content): webKit fails
// with errBuiltWithoutWebView, so WebKitGTK is never loaded, a window or
// web view that shows a page fails (NewWindow panics with it), as do the
// cookie and browsing-data calls, and WebViewAvailable is false.
const webViewBuilt = false

var errBuiltWithoutWebView = errors.New("guigo: built with the tag guigo_nowebview, the app shows native UI only (WindowOptions.Content), not web pages")
