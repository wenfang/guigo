//go:build !(windows && (amd64 || arm64))

package app

// linkThumbBars is a no-op away from 64-bit Windows.
func linkThumbBars() {}
