package app

import (
	"errors"
	"io"
	"os"
)

// Stubs for the document framework of the original, which guigo builds
// without: its windows showed pages.

var ErrDocumentChanged = errors.New("guigo: the file was changed by another application")

func documentExtensions() map[string]bool { return nil }

func writeAppFile(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = write(f)
	if err2 := f.Close(); err == nil {
		err = err2
	}
	return err
}

func linkedDocuments() (func(MenuRole, *Window), func(string)) { return nil, nil }

// The document menus the original built from its document framework.

func hasDocuments() bool { return false }

func recentMenuItems() []*MenuItem { return nil }

func updateRecentMenus() {}
