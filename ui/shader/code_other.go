//go:build !darwin && !windows && !(linux && !android && (amd64 || arm64))

package shader

import (
	"github.com/wenfang/guigo/ui/render/scene"
	"github.com/wenfang/guigo/ui/render/shaderir"
)

// code gives fx p's code for the OpenGL and WebGL 2 renderer (glslCode).
func code(p *shaderir.Program, fx *scene.Effect) ([]int, int) { return glslCode(p, fx) }
