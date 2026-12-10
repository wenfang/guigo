//go:build ios || android

package app

import (
	"github.com/wenfang/guigo/app/internal/mobile"
	"github.com/wenfang/guigo/platform"
)

func newBackend() platform.Backend { return mobile.New() }
