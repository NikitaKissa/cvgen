package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Surface draws w on top of a rounded, filled background.
func Surface(gtx layout.Context, bg color.NRGBA, radius unit.Dp, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	dims := w(gtx)
	call := m.Stop()
	defer clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(radius)).Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, bg)
	call.Add(gtx.Ops)
	return dims
}

// VGap returns a widget that is an empty vertical gap.
func VGap(h unit.Dp) layout.Widget { return layout.Spacer{Height: h}.Layout }

// Divider returns a 1px horizontal rule.
func Divider(th *Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w, h := gtx.Constraints.Max.X, gtx.Dp(1)
		paint.FillShape(gtx.Ops, th.Pal.Border, clip.Rect{Max: image.Pt(w, h)}.Op())
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

// Heading renders a section title.
func Heading(gtx layout.Context, th *Theme, s string) layout.Dimensions {
	l := material.H6(th.Theme, s)
	l.Color = th.Pal.Text
	return l.Layout(gtx)
}

// EmptyState renders a muted placeholder line.
func EmptyState(gtx layout.Context, th *Theme, s string) layout.Dimensions {
	return layout.Inset{Top: 4, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		l := material.Body2(th.Theme, s)
		l.Color = th.Pal.Muted
		return l.Layout(gtx)
	})
}

// SectionHeader renders "<icon> Title  (count)".
func SectionHeader(gtx layout.Context, th *Theme, title, icon string, col color.NRGBA, count int) layout.Dimensions {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(icon).Layout(gtx, 20, col) }),
		layout.Rigid(layout.Spacer{Width: 8}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Heading(gtx, th, title) }),
		layout.Rigid(layout.Spacer{Width: 8}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Surface(gtx, th.Pal.SurfaceAlt, 10, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 2, Bottom: 2, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					l := material.Caption(th.Theme, itoa(count))
					l.Color = th.Pal.Muted
					return l.Layout(gtx)
				})
			})
		}),
	)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// MaterialList draws a vertically scrolling list with a scrollbar.
func MaterialList(gtx layout.Context, th *Theme, l *widget.List, n int, el layout.ListElement) layout.Dimensions {
	return material.List(th.Theme, l).Layout(gtx, n, el)
}

// ColorLabel draws a small wrapped caption in the given colour.
func ColorLabel(gtx layout.Context, th *Theme, s string, c color.NRGBA) layout.Dimensions {
	l := material.Caption(th.Theme, s)
	l.Color = c
	return l.Layout(gtx)
}
