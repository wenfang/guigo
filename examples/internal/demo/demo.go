// Package demo opens an example's view in a native window. Guigo is a
// library — a host application brings the window system — so the examples
// run through guigo/app: Run opens a window on the view, and Wait runs the
// app until all its windows have closed. Set GUIGO_HEADLESS=1 (or run
// without a display) to render one frame into a PNG beside the example's
// directory instead, the way the examples drew before guigo had a window
// runtime; their interactive parts (clicks, drags, animations) live in the
// tests of each example, which run on the same Tester:
//
//	go run ./examples/counter-native
//	GUIGO_HEADLESS=1 go run ./examples/counter-native
//	go test ./examples/counter-native
package demo

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"time"
	"unicode"

	"github.com/wenfang/guigo/app"
	"github.com/wenfang/guigo/ui"
)

// settle is how long the headless demo runs the view before it saves the
// frame, so that animated examples draw their landed state rather than
// their first one; still examples draw the same frame twice.
const settle = 1500 * time.Millisecond

// opened counts the windows Run has opened, to place them side by side:
// the first window is centered by the system, the next ones cascade.
var opened int

// headless tells whether to draw to a file rather than to a window: when
// GUIGO_HEADLESS is set, or when no display is connected.
func headless() bool {
	if os.Getenv("GUIGO_HEADLESS") != "" {
		return true
	}
	return os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == ""
}

// Run opens the view at width by height in a native window, or, headless,
// renders it into name.png and prints what the frame cost. All the windows
// an example opens show at once; Wait runs the app until they have closed.
func Run(name string, view func(), width, height float32) {
	RunWith(name, view, width, height, nil)
}

// RunWith runs like Run, but headless it drives the view with drive first
// — moving the pointer, clicking — for examples that draw only once
// touched. The first frame mounts the view, so drive's events reach it. A
// windowed demo ignores drive: the pointer and keys of the user drive it.
func RunWith(name string, view func(), width, height float32, drive func(tt *ui.Tester)) {
	if headless() {
		runHeadless(name, view, width, height, drive)
		return
	}
	i, ap := opened, app.App
	opened++
	ap.WhenReady(func() {
		opts := app.WindowOptions{
			Title:  title(name),
			Width:  int(width),
			Height: int(height),
		}
		if i > 0 {
			// Cascade the second and later windows, so that an example
			// that opens several — drag-drop — shows them side by side.
			opts.X = 60 * i
			opts.Y = 60 * i
		}
		opts.Content = ui.View(view)
		if w := app.NewWindow(opts); w == nil {
			log.Fatal("demo: the window did not open")
		}
	})
}

// Wait runs the app until all its windows have closed. It is the last
// call of an example's main.
func Wait() {
	if headless() || opened == 0 {
		return
	}
	if err := app.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// title capitalizes a window name: counter-native → Counter-native.
func title(name string) string {
	if name == "" {
		return name
	}
	r := []rune(name)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// runHeadless is the pre-window way: a frame into a PNG.
func runHeadless(name string, view func(), width, height float32, drive func(tt *ui.Tester)) {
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
