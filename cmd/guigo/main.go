// Command guigo hosts the generated links of Guigo's own translated strings
// (locales_gen.go, written by go generate ./l10n) so that a single binary can
// embed every locale. Guigo is a library module; its CLI has no commands yet.
package main

import "fmt"

func main() {
	fmt.Println("guigo is the UI library module; it has no commands yet.")
}
