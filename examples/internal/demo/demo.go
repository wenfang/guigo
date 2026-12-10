// Package demo runs an example's view headless: it renders a frame into a
// PNG beside the example's directory and prints what the frame cost. Guigo
// is a library without a window runtime of its own — a host application
// brings the window system — so the examples here draw to a file instead.
// Their interactive parts (clicks, drags, animations) are in the tests of
// each example, which run on the same Tester:
//
//	go run ./examples/counter-native
//	go test ./examples/counter-native
package demo

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/wenfang/guigo/ui"
)

// settle is how long the demo runs the view before it saves the frame, so
// that animated examples draw their landed state rather than their first
// one; still examples draw the same frame twice.
const settle = 1500 * time.Millisecond

// Run renders the view at width by height, writes name.png into the
// current directory, and prints the frame's stats.
func Run(name string, view func(), width, height float32) {
	RunWith(name, view, width, height, nil)
}

// RunWith renders like Run, but drives the view with drive first — moving
// the pointer, clicking — for examples that draw only once touched. The
// first frame mounts the view, so drive's events reach it.
func RunWith(name string, view func(), width, height float32, drive func(tt *ui.Tester)) {
	tt := ui.NewTester(view, width, height)
	tt.Frame()
	if drive != nil {
		drive(tt)
	}
	tt.Advance(settle)
	tt.Frame()
	path := name + ".png"
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, tt.Image()); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("rendered %s (%gx%g): %v\n", path, width, height, tt.Stats())
}
