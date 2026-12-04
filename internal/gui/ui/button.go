package ui

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/io/pointer"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// ButtonKind selects the button look.
type ButtonKind int

const (
	ButtonPrimary ButtonKind = iota
	ButtonSecondary
)

// Button draws a clickable button with an optional icon (file name from
// package assets, "" for none). Poll clk.Clicked(gtx) for clicks.
func Button(gtx layout.Context, th *Theme, clk *widget.Clickable, label, icon string, kind ButtonKind) layout.Dimensions {
	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg, fg := th.Pal.Primary, th.Pal.OnPrimary
		if kind == ButtonSecondary {
			bg, fg = th.Pal.SurfaceAlt, th.Pal.Primary
		}
		switch {
		case clk.Pressed():
			bg = shade(bg, -0.18)
		case clk.Hovered():
			bg = shade(bg, -0.08)
		}
		return Surface(gtx, bg, 6, func(gtx layout.Context) layout.Dimensions {
			dims := layout.Inset{Top: 10, Bottom: 10, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceSides}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if icon == "" {
							return layout.Dimensions{}
						}
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return Icon(icon).Layout(gtx, 18, fg)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body1(th.Theme, label)
						l.Color = fg
						l.Font.Weight = font.Bold
						return l.Layout(gtx)
					}),
				)
			})
			defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
			pointer.CursorPointer.Add(gtx.Ops)
			return dims
		})
	})
}
