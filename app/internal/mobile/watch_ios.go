//go:build ios

package mobile

import (
	"github.com/wenfang/guigo/app/internal/kqueue"
	"github.com/wenfang/guigo/platform"
)

func (*Backend) NewFileWatch(notify func(platform.FileWatchNotice)) (platform.FileWatch, error) {
	return kqueue.New(notify)
}
