package app

import "github.com/wenfang/guigo/platform"

// flyoutOptions configured a flyout: a panel window that sizes itself to
// its content.
type flyoutOptions struct {
	flyout *platform.Flyout
	tray   *Tray
	fit    *fitContent
}

// setFlyoutSize sized the window of a flyout to its content.
func (w *Window) setFlyoutSize(width, height int) bool { return false }

// top is the top window of a flyout's session.
func (w *Window) top() *Window { return w }

// placeFlyouts kept a flyout's windows over it.
func (w *Window) placeFlyouts() {}

// sendTitleBar told the page of a title bar change; there are no pages.
func (w *Window) sendTitleBar() {}
