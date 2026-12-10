//go:build linux && !android && (amd64 || arm64)

package app

import (
	"github.com/wenfang/guigo/app/internal/linux"
	"github.com/wenfang/guigo/platform"
)

func newBackend() platform.Backend { return linux.New() }

func linkNowPlaying() { linux.LinkNowPlaying() }

func linkNotificationImages() { linux.LinkNotificationImages() }

func linkMenuIcons() { linux.LinkMenuIcons() }

func linkDMABUFProbe() { linux.LinkDMABUFProbe() }

func linkTrays() { linux.LinkTrays() }
