//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"github.com/wenfang/guigo/app/internal/inotify"
	"github.com/wenfang/guigo/platform"
)

func (*Backend) NewFileWatch(notify func(platform.FileWatchNotice)) (platform.FileWatch, error) {
	return inotify.New(notify)
}
