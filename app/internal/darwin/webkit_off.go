package darwin

import "errors"

// The backend builds without web views, for apps whose windows all show
// native UI (WindowOptions.Content): WebKit is never opened, and a window
// that shows a page fails with errBuiltWithoutWebView (NewWindow errors
// with it).
const webViewBuilt = false

var errBuiltWithoutWebView = errors.New("guigo: built without web views, the app shows native UI only (WindowOptions.Content), not web pages")
