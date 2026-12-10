// Effort-slider redraws ozzy's "galaxy brain effort slider" demo
// (https://x.com/ozzyxs1a/status/2107523169649389677) in native UI: a
// card whose slider steps from Low to Max with a brain for a thumb, and
// past Max into Galaxy, where the brain bursts, the card shakes, the track
// fills with twinkling pixels and dotted rays stream out of the brain.
//
//	go run ./examples/effort-slider
//
// Drag the brain, click the track or press the arrow keys. The demo is a
// web page, so the card draws as Chrome draws it: the system font without
// font smoothing (Font.Antialiased), CSS's round corners, filter: blur()
// on the letters of the level as they change. It is dark whatever the
// system's appearance. The drag and key interactions are in main_test.go;
// set GUIGO_HEADLESS=1 to render one frame to effort-slider.png instead.
package main

import (
	"github.com/wenfang/guigo/app"
	"github.com/wenfang/guigo/examples/internal/demo"
)

func main() {
	app.Theme.SetSource(app.ThemeDark)
	s := newSlider()
	demo.Run("effort-slider", s.view, windowW, windowH)
	demo.Wait()
}
