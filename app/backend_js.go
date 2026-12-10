//go:build js

package app

import (
	"github.com/wenfang/guigo/app/internal/web"
	"github.com/wenfang/guigo/platform"
)

func newBackend() platform.Backend { return web.New() }
