//go:build android

package mobile

import (
	"github.com/wenfang/guigo/app/internal/inotify"
	"github.com/wenfang/guigo/platform"
)

func (*Backend) NewFileWatch(notify func(platform.FileWatchNotice)) (platform.FileWatch, error) {
	return inotify.New(notify)
}
