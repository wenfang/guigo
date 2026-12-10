//go:build darwin && !ios

package app

import (
	"github.com/wenfang/guigo/app/internal/darwin"
	"github.com/wenfang/guigo/platform"
)

func newBackend() platform.Backend { return darwin.New() }

func enableNotificationSenders() { darwin.EnableNotificationSenders() }

func notificationSendersSupported(b platform.Backend) bool {
	db, ok := b.(*darwin.Backend)
	return ok && darwin.NotificationSendersSupported(db)
}

func linkNotificationImages() { darwin.LinkNotificationImages() }

func linkNowPlaying() { darwin.LinkNowPlaying() }

func linkMenuIcons() { darwin.LinkMenuIcons() }
