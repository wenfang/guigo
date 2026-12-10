// Confetti throws confetti in native UI, as canvas-confetti does on a web
// page: bursts of squares, circles, stars, hearts and emoji that fly out,
// slow down, fall, tumble and fade.
//
//	go run ./examples/confetti
//
// Pick one of canvas-confetti's demos, or click the stage to throw a burst
// of your own from the pointer. One drawing paints every piece in the
// air, each through a transform of its own (Painter.Transform), which adds
// up canvas-confetti's motions: a burst whose speed decays, along an
// easing of its own, a steady fall that fades it, and a spin in a plane
// turned away from the viewer, which makes it tumble. A frame loop
// (ui.OnFrame) paints the drawing anew while confetti flies, so hundreds
// of pieces fly without building or laying out anything.
//
// The picker and click interactions are in main_test.go; set
// GUIGO_HEADLESS=1 to render one frame after a burst has flown out to
// confetti.png instead.
package main

import (
	"github.com/wenfang/guigo/examples/internal/demo"
)

const windowW, windowH = 980, 700

func main() {
	a := newApp()
	demo.Run("confetti", a.view, windowW, windowH)
	demo.Wait()
}
