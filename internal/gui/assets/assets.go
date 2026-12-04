// Package assets holds the embedded SVG icons used by the GUI.
package assets

import "embed"

// FS contains every *.svg file of this directory.
//
//go:embed *.svg
var FS embed.FS

// Icon file names.
const (
	Pending     = "pending.svg"
	Error       = "error.svg"
	Generated   = "generated.svg"
	Open        = "open.svg"
	Generate    = "generate.svg"
	ChevronDown = "chevron_down.svg"
	ChevronUp   = "chevron_up.svg"
)
