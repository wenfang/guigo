//go:build !(darwin && !ios)

package app

import "github.com/wenfang/guigo/platform"

func enableNotificationSenders() {}

func notificationSendersSupported(platform.Backend) bool { return false }
