package main

import (
	"math"
	"strconv"
	"strings"
)

// rgb is a linear-ish 0..1 color.
type rgb struct{ r, g, b float64 }

func hex(s string) rgb {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return rgb{float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255}
}

func (c rgb) add(o rgb) rgb           { return rgb{c.r + o.r, c.g + o.g, c.b + o.b} }
func (c rgb) mul(k float64) rgb       { return rgb{c.r * k, c.g * k, c.b * k} }
func (c rgb) tint(o rgb) rgb          { return rgb{c.r * o.r, c.g * o.g, c.b * o.b} }
func mix(a, b rgb, t float64) rgb     { return a.mul(1 - t).add(b.mul(t)) }
func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }
func smooth(e0, e1, x float64) float64 {
	t := clamp((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}

func (c rgb) bytes() (int, int, int) {
	// quantize to 6 bits per channel so tiny drifts don't repaint cells
	f := func(x float64) int { return int(clamp(x, 0, 1)*63+0.5) * 255 / 63 }
	return f(c.r), f(c.g), f(c.b)
}

// cell is one terminal cell. A cell with ch == 0 shows the two pixels behind
// it as a half block; otherwise ch is drawn in fg over bg.
type cell struct {
	ch   rune
	fg   rgb
	bg   rgb
	bold bool
}

// canvas is a pixel buffer two pixels tall per terminal row, plus a text
// layer drawn on top.
type canvas struct {
	w, h  int // terminal cells
	px    []rgb
	cells []cell
}

func newCanvas(w, h int) *canvas {
	return &canvas{w: w, h: h, px: make([]rgb, w*h*2), cells: make([]cell, w*h)}
}

func (c *canvas) pw() int { return c.w }
func (c *canvas) ph() int { return c.h * 2 }

func (c *canvas) set(x, y int, col rgb) {
	if x >= 0 && y >= 0 && x < c.w && y < c.h*2 {
		c.px[y*c.w+x] = col
	}
}

func (c *canvas) get(x, y int) rgb {
	if x >= 0 && y >= 0 && x < c.w && y < c.h*2 {
		return c.px[y*c.w+x]
	}
	return rgb{}
}

// under is the average color of the two pixels behind a cell.
func (c *canvas) under(x, y int) rgb {
	return mix(c.get(x, 2*y), c.get(x, 2*y+1), 0.5)
}

// text writes s at cell (x, y). bg nil keeps the pixels behind as the
// background (their average).
func (c *canvas) text(x, y int, s string, fg rgb, bg *rgb, bold bool) int {
	for _, r := range s {
		if x >= 0 && y >= 0 && x < c.w && y < c.h {
			b := c.under(x, y)
			if old := c.cells[y*c.w+x]; old.ch != 0 {
				b = old.bg // keep a panel's background under new text
			}
			if bg != nil {
				b = *bg
			}
			c.cells[y*c.w+x] = cell{ch: r, fg: fg, bg: b, bold: bold}
		}
		x++
	}
	return x
}

// textFn writes s with a per-column foreground.
func (c *canvas) textFn(x, y int, s string, bg *rgb, bold bool, fg func(i int) rgb) {
	i := 0
	for _, r := range s {
		c.text(x+i, y, string(r), fg(i), bg, bold)
		i++
	}
}

func (c *canvas) render() string {
	var sb strings.Builder
	sb.Grow(c.w * c.h * 24)
	var lf, lb [3]int
	lbold := false
	first := true
	for y := 0; y < c.h; y++ {
		if y > 0 {
			sb.WriteString("\x1b[0m\n")
			first = true
		}
		for x := 0; x < c.w; x++ {
			cl := c.cells[y*c.w+x]
			var ch rune
			var f, b rgb
			if cl.ch == 0 {
				ch, f, b = '▀', c.px[2*y*c.w+x], c.px[(2*y+1)*c.w+x]
			} else {
				ch, f, b = cl.ch, cl.fg, cl.bg
			}
			fr, fg, fb := f.bytes()
			br, bg, bb := b.bytes()
			nf, nb := [3]int{fr, fg, fb}, [3]int{br, bg, bb}
			if first || cl.bold != lbold {
				if cl.bold {
					sb.WriteString("\x1b[0;1m")
				} else {
					sb.WriteString("\x1b[0m")
				}
				first, lbold = true, cl.bold
			}
			if first || nf != lf {
				sb.WriteString("\x1b[38;2;" + strconv.Itoa(fr) + ";" + strconv.Itoa(fg) + ";" + strconv.Itoa(fb) + "m")
				lf = nf
			}
			if first || nb != lb {
				sb.WriteString("\x1b[48;2;" + strconv.Itoa(br) + ";" + strconv.Itoa(bg) + ";" + strconv.Itoa(bb) + "m")
				lb = nb
			}
			first = false
			sb.WriteRune(ch)
		}
	}
	sb.WriteString("\x1b[0m")
	return sb.String()
}

// hash gives a stable pseudo-random 0..1 value for an integer pair.
func hash(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return float64(h^(h>>16)) / float64(math.MaxUint32)
}

// spring is a critically-ish damped spring toward target.
type spring struct{ pos, vel float64 }

func (s *spring) step(target, dt float64) {
	const k, d = 180.0, 22.0
	a := k*(target-s.pos) - d*s.vel
	s.vel += a * dt
	s.pos += s.vel * dt
}
