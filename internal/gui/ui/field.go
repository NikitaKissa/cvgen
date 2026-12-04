package ui

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Field is a labelled, bordered text input. Lines <= 1 gives a single-line
// editor; Lines > 1 gives a multi-line editor that is exactly that many text
// lines high and scrolls vertically when the text is longer.
type Field struct {
	Editor      widget.Editor
	Label, Hint string
	Lines       int
}

// NewField creates a field.
func NewField(label, hint string, lines int) *Field {
	f := &Field{Label: label, Hint: hint, Lines: lines}
	f.Editor.SingleLine = lines <= 1
	return f
}

// Text returns the current value.
func (f *Field) Text() string { return f.Editor.Text() }

// SetText replaces the value.
func (f *Field) SetText(s string) { f.Editor.SetText(s) }

// Layout draws label + input.
func (f *Field) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := material.Caption(th.Theme, f.Label)
			l.Color = th.Pal.Muted
			return l.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: 4}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			border := th.Pal.Border
			if gtx.Focused(&f.Editor) {
				border = th.Pal.BorderFocus
			}
			return Surface(gtx, th.Pal.Surface, 6, func(gtx layout.Context) layout.Dimensions {
				return widget.Border{Color: border, CornerRadius: 6, Width: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						ed := material.Editor(th.Theme, &f.Editor, f.Hint)
						ed.TextSize = 14
						if f.Lines > 1 {
							ed.LineHeight = 20
							ed.LineHeightScale = 1
							h := gtx.Sp(20) * f.Lines
							gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = h, h
						}
						return ed.Layout(gtx)
					})
				})
			})
		}),
	)
}
