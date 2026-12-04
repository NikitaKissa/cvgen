// Package ui contains reusable, business-logic-free Gio widgets.
package ui

import (
	"image/color"

	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/widget/material"
)

// Palette is the colour set used by all components.
type Palette struct {
	Bg, Surface, SurfaceAlt     color.NRGBA
	Border, BorderFocus         color.NRGBA
	Text, Muted                 color.NRGBA
	Primary, OnPrimary          color.NRGBA
	Pending, Error, Success     color.NRGBA
	ErrorBg, ErrorBorder        color.NRGBA
}

// Theme wraps material.Theme with our palette.
type Theme struct {
	*material.Theme
	Pal Palette
}

// NewTheme creates the default light theme with bundled Go fonts.
func NewTheme() *Theme {
	p := Palette{
		Bg:          rgb(0xF1, 0xF3, 0xF6),
		Surface:     rgb(0xFF, 0xFF, 0xFF),
		SurfaceAlt:  rgb(0xE8, 0xEE, 0xFB),
		Border:      rgb(0xD5, 0xDA, 0xE1),
		BorderFocus: rgb(0x25, 0x63, 0xEB),
		Text:        rgb(0x1F, 0x29, 0x37),
		Muted:       rgb(0x6B, 0x72, 0x80),
		Primary:     rgb(0x25, 0x63, 0xEB),
		OnPrimary:   rgb(0xFF, 0xFF, 0xFF),
		Pending:     rgb(0xD9, 0x77, 0x06),
		Error:       rgb(0xDC, 0x26, 0x26),
		Success:     rgb(0x16, 0xA3, 0x4A),
		ErrorBg:     rgb(0xFE, 0xF2, 0xF2),
		ErrorBorder: rgb(0xFC, 0xA5, 0xA5),
	}
	m := material.NewTheme()
	m.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	m.TextSize = 14
	m.Palette.Fg = p.Text
	m.Palette.Bg = p.Surface
	m.Palette.ContrastBg = p.Primary
	m.Palette.ContrastFg = p.OnPrimary
	return &Theme{Theme: m, Pal: p}
}

func rgb(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 0xFF} }

// shade darkens (f<0) or lightens (f>0) a colour.
func shade(c color.NRGBA, f float32) color.NRGBA {
	mix := func(v uint8) uint8 {
		if f < 0 {
			return uint8(float32(v) * (1 + f))
		}
		return uint8(float32(v) + (255-float32(v))*f)
	}
	return color.NRGBA{R: mix(c.R), G: mix(c.G), B: mix(c.B), A: c.A}
}
