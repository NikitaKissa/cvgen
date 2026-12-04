package ui

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// segment is one absolute path command ('M', 'L', 'C' or 'Z').
type segment struct {
	op byte
	p  [3]f32.Point
}

// SVG is a tiny SVG renderer: it understands <svg viewBox> and <path d>
// with the commands M L H V C Z (absolute and relative). That is enough for
// flat single-colour icons, which are filled with the colour you pass in.
type SVG struct {
	w, h float32
	segs []segment
}

// ParseSVG parses icon data.
func ParseSVG(data []byte) (*SVG, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	s := &SVG{w: 24, h: 24}
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "svg":
			for _, a := range se.Attr {
				if a.Name.Local != "viewBox" {
					continue
				}
				f := strings.Fields(strings.ReplaceAll(a.Value, ",", " "))
				if len(f) == 4 {
					w, e1 := strconv.ParseFloat(f[2], 32)
					h, e2 := strconv.ParseFloat(f[3], 32)
					if e1 == nil && e2 == nil && w > 0 && h > 0 {
						s.w, s.h = float32(w), float32(h)
					}
				}
			}
		case "path":
			for _, a := range se.Attr {
				if a.Name.Local != "d" {
					continue
				}
				segs, err := parsePath(a.Value)
				if err != nil {
					return nil, err
				}
				s.segs = append(s.segs, segs...)
			}
		}
	}
	if len(s.segs) == 0 {
		return nil, errors.New("svg: no path data")
	}
	return s, nil
}

func isSep(c byte) bool { return c == ' ' || c == ',' || c == '\t' || c == '\n' || c == '\r' }
func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func parsePath(d string) ([]segment, error) {
	var (
		segs       []segment
		cur, start f32.Point
		cmd        byte
		i, n       = 0, len(d)
	)
	skip := func() {
		for i < n && isSep(d[i]) {
			i++
		}
	}
	num := func() (float32, error) {
		skip()
		j := i
		if j < n && (d[j] == '+' || d[j] == '-') {
			j++
		}
		dot := false
		for j < n {
			c := d[j]
			if c >= '0' && c <= '9' {
				j++
			} else if c == '.' && !dot {
				dot = true
				j++
			} else {
				break
			}
		}
		if j == i {
			return 0, fmt.Errorf("svg: number expected at %d in %q", i, d)
		}
		v, err := strconv.ParseFloat(d[i:j], 32)
		if err != nil {
			return 0, err
		}
		i = j
		return float32(v), nil
	}
	pt := func(rel bool) (f32.Point, error) {
		x, err := num()
		if err != nil {
			return f32.Point{}, err
		}
		y, err := num()
		if err != nil {
			return f32.Point{}, err
		}
		if rel {
			x += cur.X
			y += cur.Y
		}
		return f32.Pt(x, y), nil
	}

	for {
		skip()
		if i >= n {
			break
		}
		if c := d[i]; isLetter(c) {
			cmd = c
			i++
			if cmd == 'Z' || cmd == 'z' {
				segs = append(segs, segment{op: 'Z'})
				cur = start
			}
			continue
		}
		if cmd == 0 || cmd == 'Z' || cmd == 'z' {
			return nil, fmt.Errorf("svg: unexpected data at %d in %q", i, d)
		}
		rel := cmd >= 'a'
		switch cmd &^ 0x20 { // upper-case
		case 'M':
			p, err := pt(rel)
			if err != nil {
				return nil, err
			}
			segs = append(segs, segment{op: 'M', p: [3]f32.Point{p}})
			cur, start = p, p
			if rel { // further pairs are implicit line-tos
				cmd = 'l'
			} else {
				cmd = 'L'
			}
		case 'L':
			p, err := pt(rel)
			if err != nil {
				return nil, err
			}
			segs = append(segs, segment{op: 'L', p: [3]f32.Point{p}})
			cur = p
		case 'H':
			x, err := num()
			if err != nil {
				return nil, err
			}
			if rel {
				x += cur.X
			}
			cur = f32.Pt(x, cur.Y)
			segs = append(segs, segment{op: 'L', p: [3]f32.Point{cur}})
		case 'V':
			y, err := num()
			if err != nil {
				return nil, err
			}
			if rel {
				y += cur.Y
			}
			cur = f32.Pt(cur.X, y)
			segs = append(segs, segment{op: 'L', p: [3]f32.Point{cur}})
		case 'C':
			var c3 [3]f32.Point
			base := cur // relative control points are all relative to the start point
			for k := 0; k < 3; k++ {
				cur = base
				p, err := pt(rel)
				if err != nil {
					return nil, err
				}
				c3[k] = p
			}
			segs = append(segs, segment{op: 'C', p: c3})
			cur = c3[2]
		default:
			return nil, fmt.Errorf("svg: unsupported command %q", cmd)
		}
	}
	return segs, nil
}

// Layout fills the icon with col into a square of the given size.
func (s *SVG) Layout(gtx layout.Context, size unit.Dp, col color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	if s == nil || len(s.segs) == 0 {
		return layout.Dimensions{Size: image.Pt(px, px)}
	}
	sc := float32(px) / max(s.w, s.h)
	var p clip.Path
	p.Begin(gtx.Ops)
	open := false
	for _, sg := range s.segs {
		switch sg.op {
		case 'M':
			if open {
				p.Close()
			}
			p.MoveTo(sg.p[0].Mul(sc))
			open = true
		case 'L':
			p.LineTo(sg.p[0].Mul(sc))
		case 'C':
			p.CubeTo(sg.p[0].Mul(sc), sg.p[1].Mul(sc), sg.p[2].Mul(sc))
		case 'Z':
			p.Close()
			open = false
		}
	}
	if open {
		p.Close()
	}
	defer clip.Outline{Path: p.End()}.Op().Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, col)
	return layout.Dimensions{Size: image.Pt(px, px)}
}
