package ui

import (
	"fmt"

	"github.com/NikitaKissa/cvgen/internal/gui/assets"
)

var icons = map[string]*SVG{}

func init() {
	entries, err := assets.FS.ReadDir(".")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		data, err := assets.FS.ReadFile(e.Name())
		if err != nil {
			panic(err)
		}
		svg, err := ParseSVG(data)
		if err != nil {
			panic(fmt.Sprintf("icon %s: %v", e.Name(), err)) // embedded asset bug
		}
		icons[e.Name()] = svg
	}
}

// Icon returns the embedded icon by file name (see package assets).
// Unknown names yield a nil icon that renders as empty space.
func Icon(name string) *SVG { return icons[name] }
