package ui

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/NikitaKissa/cvgen/internal/gui/assets"
)

// CardData is the plain view model of a task card (no business types).
type CardData struct {
	Position, Company string
	Meta              string // e.g. "Started 12:03:05"
	Path              string // generated file (Generated cards)
	Err               string // full error text (Error cards)
	Note              string // optional red hint, e.g. "could not open file"
}

// CardState keeps per-card widget state; keep one per task between frames.
type CardState struct {
	Toggle   widget.Clickable // error card header
	Open     widget.Clickable // "Open file" button
	Expanded bool
	Text     widget.Selectable // selectable error text
}

func cardFrame(gtx layout.Context, th *Theme, bg, border color.NRGBA, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return Surface(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
		return widget.Border{Color: border, CornerRadius: 8, Width: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(12).Layout(gtx, w)
		})
	})
}

func titleBlock(gtx layout.Context, th *Theme, d CardData, extra layout.Widget) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := material.Body1(th.Theme, d.Position)
			l.Font.Weight = font.Bold
			l.MaxLines = 1
			return l.Layout(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := material.Body2(th.Theme, d.Company)
			l.Color = th.Pal.Muted
			l.MaxLines = 1
			return l.Layout(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if extra == nil {
				return layout.Dimensions{}
			}
			return extra(gtx)
		}),
	)
}

func caption(th *Theme, s string, col color.NRGBA, lines int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if s == "" {
			return layout.Dimensions{}
		}
		return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			l := material.Caption(th.Theme, s)
			l.Color = col
			l.MaxLines = lines
			return l.Layout(gtx)
		})
	}
}

// PendingCard shows a running task with a spinner.
func PendingCard(gtx layout.Context, th *Theme, d CardData) layout.Dimensions {
	return cardFrame(gtx, th, th.Pal.Surface, th.Pal.Border, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				sz := gtx.Dp(22)
				gtx.Constraints = layout.Exact(image.Pt(sz, sz))
				l := material.Loader(th.Theme)
				l.Color = th.Pal.Pending
				return l.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Width: 12}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return titleBlock(gtx, th, d, caption(th, d.Meta, th.Pal.Muted, 1))
			}),
		)
	})
}

// ErrorCard shows a failed task; clicking the header expands the full text.
func ErrorCard(gtx layout.Context, th *Theme, st *CardState, d CardData) layout.Dimensions {
	for st.Toggle.Clicked(gtx) {
		st.Expanded = !st.Expanded
	}
	return cardFrame(gtx, th, th.Pal.ErrorBg, th.Pal.ErrorBorder, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return st.Toggle.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					chevron := assets.ChevronDown
					if st.Expanded {
						chevron = assets.ChevronUp
					}
					summary := firstLine(d.Err)
					if st.Expanded {
						summary = "Click to collapse"
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return Icon(assets.Error).Layout(gtx, 22, th.Pal.Error)
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return titleBlock(gtx, th, d, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(caption(th, summary, th.Pal.Error, 1)),
									layout.Rigid(caption(th, d.Meta, th.Pal.Muted, 1)),
								)
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return Icon(chevron).Layout(gtx, 22, th.Pal.Muted)
						}),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !st.Expanded {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(Divider(th)),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							l := material.Label(th.Theme, 12, d.Err)
							l.Font.Typeface = "Go Mono"
							l.Color = th.Pal.Text
							l.State = &st.Text // selectable, so it can be copied
							return l.Layout(gtx)
						}),
					)
				})
			}),
		)
	})
}

// GeneratedCard shows a finished CV with an "Open file" button. Poll
// st.Open.Clicked(gtx) before laying out to react to clicks.
func GeneratedCard(gtx layout.Context, th *Theme, st *CardState, d CardData) layout.Dimensions {
	return cardFrame(gtx, th, th.Pal.Surface, th.Pal.Border, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Icon(assets.Generated).Layout(gtx, 22, th.Pal.Success)
			}),
			layout.Rigid(layout.Spacer{Width: 12}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return titleBlock(gtx, th, d, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(caption(th, d.Path, th.Pal.Muted, 1)),
						layout.Rigid(caption(th, d.Meta, th.Pal.Muted, 1)),
						layout.Rigid(caption(th, d.Note, th.Pal.Error, 2)),
					)
				})
			}),
			layout.Rigid(layout.Spacer{Width: 12}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Button(gtx, th, &st.Open, "Open file", assets.Open, ButtonSecondary)
			}),
		)
	})
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return s[:i]
	}
	return s
}
