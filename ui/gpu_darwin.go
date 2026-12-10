//go:build darwin

package ui

import (
	"errors"

	"github.com/wenfang/guigo/ui/render/gpu/metal"
	"github.com/wenfang/guigo/platform"
)

func newGPURenderer(n platform.SurfaceNative) (gpuRenderer, error) {
	if n.Layer == 0 {
		return nil, errors.New("the surface has no layer")
	}
	return metal.New(n.Layer)
}
