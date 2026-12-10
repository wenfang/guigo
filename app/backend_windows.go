//go:build windows && (amd64 || arm64)

package app

import (
	win "github.com/wenfang/guigo/app/internal/windows"
	"github.com/wenfang/guigo/platform"
)

func newBackend() platform.Backend { return win.New() }

func linkNowPlaying() { win.LinkNowPlaying() }

func linkNotificationImages() { win.LinkNotificationImages() }

func linkMenuIcons() { win.LinkMenuIcons() }

func linkThumbBars() { win.LinkThumbBars() }

func linkBadges() { win.LinkBadges() }
