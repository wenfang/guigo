// Wind is the texture behind the composer of the Claude desktop app's
// Code tab, redrawn in native UI: a field of monospaced characters that a
// wind lights in passing gusts, curling, streaked and thinning around the
// content, while each character steps through a set of its own. Moving
// the pointer warms the air along its path; a click blows a ripple out
// from it, tinted, and every third click blows a heart.
//
//	go run ./examples/wind
//
// This headless copy renders one frame to wind.png; the windowed original
// lives in mygo/examples/wind, and the pointer and keyboard interactions in
// main_test.go.
//
// It draws as the app's WebGL does, with two shaders (package ui/shader)
// in Go's syntax: wind.kage works out the wind at two samples a cell, a
// pixel each of a canvas, and glyphs.kage lights each pixel of the
// glyphs' ink, from an atlas the system's text engine rasterizes
// (ui.Render), by the wind's samples around it, more where its edge faces
// the wind. The CPU only moves the clock and the pointer's blows on, a few
// hundred numbers a frame. Every visit has a wind of its own, picked by a
// random seed; ⌘R (Ctrl+R) starts another.
// After three minutes without input the wind settles and the texture
// fades out, to come back at the next move.
package main

import (
	"math/rand/v2"
	"time"

	"github.com/wenfang/guigo/examples/internal/demo"
	"github.com/wenfang/guigo/ui"
)

const windowW, windowH = 1100, 720

func main() {
	a := newApp(rand.Uint32())
	// The tester's painter is not GPU-accelerated, so the texture draws
	// softly, as the tests draw it; and the atlas is built before the
	// first frame rather than between the window's frames, which draws
	// without one — with none, the texture returns after asking for it
	// and nothing asks again.
	a.tex.soft = true
	if g, ok := gridOf(windowW, windowH, 1); ok {
		a.tex.atlases[atlasKey{g.cellW, g.scale}] = newAtlas(g.cellW, g.scale)
	}
	// The wind lights where the pointer has moved; headless, sweep it
	// across the pane and blow one ripple, so the texture shows.
	demo.RunWith("wind", a.view, windowW, windowH, func(tt *ui.Tester) {
		for x := float32(120); x <= 1000; x += 40 {
			tt.MoveTo(ui.Point{X: x, Y: 420})
			tt.Advance(20 * time.Millisecond)
		}
		tt.ClickAt(ui.Point{X: 550, Y: 420})
		tt.Advance(200 * time.Millisecond)
	})
}
