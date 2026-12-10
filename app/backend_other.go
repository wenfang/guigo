//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64)) && !(windows && (amd64 || arm64)) && !js && !ios && !android

package app

import (
	"github.com/wenfang/guigo/app/internal/unsupported"
	"github.com/wenfang/guigo/platform"
)

func newBackend() platform.Backend { return unsupported.New() }
