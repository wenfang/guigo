//go:build !android

package app

func javaVM() uintptr { return 0 }

func androidContext() uintptr { return 0 }
