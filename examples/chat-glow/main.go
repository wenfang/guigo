// Chat-glow is an assistant's window, lit as Apple Intelligence lights its
// own: while the assistant works, the window's edges glow in flowing
// colors, the field to write in glows in its ring, and "Thinking…"
// shimmers; the assistant's orb, a glass sphere of drifting light,
// quickens as it thinks.
//
//	go run ./examples/chat-glow
//
// This headless copy renders one frame to chat-glow.png; the windowed
// original lives in mygo/examples/chat-glow, and the send and stop
// interactions in main_test.go.
//
// Each is a pattern of its own for an app, drawn by shaders written in Go
// (package ui/shader): the edges' glow over the whole window, the
// window's outline stroked inside its edge with a conic gradient of the
// glow's colors, a crisp line and blurred ones over it, as SwiftUI's
// recreations of the glow stack theirs, in a box the pointer goes
// through; a glowing focus ring drawn around a field; text filled with a
// shader (shader.Text); and an avatar drawn by one. A frame loop
// (ui.OnFrame) moves them on while the assistant works and the glow fades.
// The replies are canned; Escape stops one.
package main

import (
	"github.com/wenfang/guigo/examples/internal/demo"
)

func main() {
	a := newApp()
	demo.Run("chat-glow", a.view, 860, 700)
}
