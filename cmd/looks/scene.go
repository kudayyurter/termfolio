package main

import (
	"math"
	"strings"
)

// scene is look C: a lit, spinning torus knot behind a frosted glass panel.
type scene struct {
	geoU, geoV int
	pos, nrm   []vec
	us         []float64
	zbuf       []float64
}

func (*scene) name() string { return "3d scene" }

type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) sub(b vec) vec       { return vec{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec) scale(k float64) vec { return vec{a.x * k, a.y * k, a.z * k} }
func (a vec) dot(b vec) float64   { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) cross(b vec) vec {
	return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x}
}
func (a vec) norm() vec { return a.scale(1 / math.Sqrt(a.dot(a))) }

func knot(u float64) vec {
	const p, q = 2.0, 3.0
	r := 2 + math.Cos(q*u)
	return vec{r * math.Cos(p*u), r * math.Sin(p*u), -math.Sin(q*u) * 1.2}.scale(0.38)
}

// build samples the knot's tube surface: U points along it, V around it.
func (s *scene) build(U, V int) {
	if s.geoU == U && s.geoV == V {
		return
	}
	s.geoU, s.geoV = U, V
	s.pos, s.nrm, s.us = s.pos[:0], s.nrm[:0], s.us[:0]
	const a = 0.17
	e := 1e-3
	for i := 0; i < U; i++ {
		u := float64(i) / float64(U) * 2 * math.Pi
		c := knot(u)
		T := knot(u + e).sub(knot(u - e)).norm()
		N := knot(u + e).add(knot(u - e)).sub(c.scale(2)).norm()
		N = N.sub(T.scale(N.dot(T))).norm()
		B := T.cross(N)
		for j := 0; j < V; j++ {
			v := float64(j) / float64(V) * 2 * math.Pi
			n := N.scale(math.Cos(v)).add(B.scale(math.Sin(v)))
			s.pos = append(s.pos, c.add(n.scale(a)))
			s.nrm = append(s.nrm, n)
			s.us = append(s.us, u)
		}
	}
}

// palette is Inigo Quilez's cosine palette.
func palette(t float64, shift float64) rgb {
	f := func(d float64) float64 { return 0.5 + 0.5*math.Cos(2*math.Pi*(t+d+shift)) }
	return rgb{f(0.0), f(0.33), f(0.67)}
}

var (
	scBg0   = hex("#04050c")
	scBg1   = hex("#0e1233")
	scGlass = hex("#111830")
)

func (s *scene) draw(c *canvas, st *state) {
	pw, ph := c.pw(), c.ph()
	t := st.t
	open := clamp(st.openS.pos, 0, 1.05)
	shift := st.cursorS.pos * 0.17
	wide := c.w >= 90

	// layout
	ocx, ocy := float64(pw)*0.36, float64(ph)*0.5
	size := math.Min(float64(pw)*0.17, float64(ph)*0.30)
	if !wide {
		ocx, ocy = float64(pw)*0.5, float64(ph)*0.30
		size = math.Min(float64(pw)*0.22, float64(ph)*0.20)
	}
	ocx -= open * float64(pw) * 0.12 * boolF(wide)
	size *= 1 - 0.28*open
	intro := introSpring(t)
	size *= intro

	// background: deep space gradient, a halo in the knot's color, stars
	halo := palette(0.15, shift)
	for y := 0; y < ph; y++ {
		for x := 0; x < pw; x++ {
			dx, dy := (float64(x)-ocx)/float64(pw), (float64(y)-ocy)/float64(ph)
			d := math.Sqrt(dx*dx + dy*dy)
			col := mix(scBg1, scBg0, smooth(0, 0.75, d))
			col = col.add(halo.mul(0.16 * math.Exp(-d*d*28) * intro))
			// slow nebula
			n := math.Sin(float64(x)*0.045) * math.Sin(float64(y)*0.07+math.Sin(float64(x)*0.02))
			col = col.add(palette(0.6, shift).mul(0.025 * (n + 1)))
			// stars drifting at two depths
			for layer := 1; layer <= 2; layer++ {
				if h := hash(x/layer, y+layer*977); h > 0.992 {
					tw := 0.6 + 0.4*math.Sin(t*3+h*100)
					col = col.add(rgb{0.8, 0.85, 1}.mul((h - 0.992) / 0.008 * tw * 0.7 / float64(layer)))
				}
			}
			c.set(x, y, col)
		}
	}

	// the knot
	U := int(clamp(size*42, 400, 4000))
	V := int(clamp(size*2.6, 24, 160))
	s.build(U, V)
	if len(s.zbuf) != pw*ph {
		s.zbuf = make([]float64, pw*ph)
	}
	for i := range s.zbuf {
		s.zbuf[i] = math.Inf(1)
	}
	ay := t*0.55 + (1-intro)*3
	ax := 0.5 + math.Sin(t*0.31)*0.25
	az := math.Sin(t*0.17) * 0.2
	sy, cy := math.Sincos(ay)
	sx, cx := math.Sincos(ax)
	sz, cz := math.Sincos(az)
	rot := func(p vec) vec {
		x, z := p.x*cy+p.z*sy, -p.x*sy+p.z*cy
		y, z2 := p.y*cx-z*sx, p.y*sx+z*cx
		x2, y2 := x*cz-y*sz, x*sz+y*cz
		return vec{x2, y2, z2}
	}
	L := vec{-0.55, -0.65, -0.55}.norm()
	const D = 4.0
	for i, p0 := range s.pos {
		p := rot(p0)
		zc := p.z + D
		f := D / zc
		px := int(ocx + p.x*size*f)
		py := int(ocy + p.y*size*f)
		if px < 0 || py < 0 || px >= pw || py >= ph {
			continue
		}
		k := py*pw + px
		if zc >= s.zbuf[k] {
			continue
		}
		n := rot(s.nrm[i])
		view := p.add(vec{0, 0, D}).norm().scale(-1)
		if n.dot(view) < -0.05 {
			continue
		}
		s.zbuf[k] = zc
		diff := math.Max(0, n.dot(L))
		h := L.add(view).norm()
		spec := math.Pow(math.Max(0, n.dot(h)), 40)
		rim := math.Pow(1-math.Abs(n.dot(view)), 3)
		base := palette(s.us[i]/(2*math.Pi)+t*0.03, shift)
		col := base.mul(0.10 + 0.85*diff).add(rgb{1, 1, 1}.mul(spec * 0.95)).add(palette(0.5, shift).mul(rim * 0.55))
		// depth fog
		col = mix(col, scBg1, clamp((zc-D+0.6)/3, 0, 0.45))
		c.set(px, py, col)
	}

	// glass panel
	pa := smooth(0.7, 1.5, t)
	if pa <= 0 {
		return
	}
	pwid := 40 + int(open*float64(min(78, c.w-8)-40))
	phgt := 18
	left := c.w - pwid - max(3, c.w/14)
	top := (c.h - phgt) / 2
	if !wide {
		pwid = min(c.w-4, 40+int(open*float64(c.w-44)))
		left = (c.w - pwid) / 2
		top = c.h - phgt - 2
		if open > 0.05 {
			top = max(1, c.h-phgt-2-int(open*float64(c.h/3)))
		}
	}
	top += int((1 - pa) * 3)
	glass(c, left, top, pwid, phgt, pa)

	ink := mix(scGlass, rgb{0.96, 0.97, 1}, pa)
	mute := mix(scGlass, hex("#8b93b8"), pa)
	acc := palette(0.05, shift)
	ix := left + 3
	c.text(ix, top+2, "Kuday Yurter", ink, nil, true)
	c.text(ix, top+3, "CS student · data science intern", mute, nil, false)
	c.text(ix, top+5, strings.Repeat("─", pwid-6), mix(scGlass, hex("#3a4370"), pa), nil, false)

	if st.open && open > 0.6 {
		lines := pages[menu[st.cursor]]
		since := st.t - st.openAt
		c.text(ix, top+7, "‹ "+menu[st.cursor], acc.mul(pa), nil, true)
		for i, l := range lines {
			a := smooth(0.1+float64(i)*0.06, 0.4+float64(i)*0.06, since)
			c.text(ix+int((1-a)*4), top+9+i, typedRunes(l, since, 0.0, 400), mix(scGlass, ink, a), nil, false)
		}
		return
	}

	// menu with a spring-driven highlight
	my := top + 7
	hy := float64(my) + st.cursorS.pos*2
	for yy := my - 1; yy <= my+(len(menu)-1)*2+1; yy++ {
		w := clamp(1-math.Abs(float64(yy)-hy), 0, 1)
		if w <= 0 {
			continue
		}
		for xx := left + 2; xx < left+pwid-2; xx++ {
			if yy < 0 || yy >= c.h || xx < 0 || xx >= c.w || c.cells[yy*c.w+xx].ch == 0 {
				continue
			}
			old := c.cells[yy*c.w+xx]
			bg := mix(old.bg, acc.mul(0.55), 0.55*w*pa)
			c.text(xx, yy, string(old.ch), old.fg, &bg, false)
		}
	}
	for i, m := range menu {
		y := my + i*2
		d := clamp(1-math.Abs(st.cursorS.pos-float64(i)), 0, 1)
		label := m
		mark := "  "
		if i == st.cursor {
			mark = "› "
		}
		c.text(ix+int(d*1.5), y, mark+label, mix(mute, ink, d), nil, d > 0.5)
	}
	foot := "ssh term.kudayyurter.dev"
	c.text(ix, top+phgt-2, foot, mute.mul(0.8), nil, false)
}

// glass draws a frosted panel: blurred, tinted backdrop and a thin bright edge.
func glass(c *canvas, left, top, w, h int, a float64) {
	for yy := top; yy < top+h; yy++ {
		for xx := left; xx < left+w; xx++ {
			if xx < 0 || yy < 0 || xx >= c.w || yy >= c.h {
				continue
			}
			var sum rgb
			n := 0.0
			for dy := -3; dy <= 3; dy++ {
				for dx := -3; dx <= 3; dx++ {
					sum = sum.add(c.get(xx+dx, 2*yy+dy))
					n++
				}
			}
			blur := sum.mul(1 / n)
			bg := mix(c.under(xx, yy), mix(blur.mul(1.25), scGlass, 0.62), a)
			ch, fg := " ", mix(bg, rgb{1, 1, 1}, 0.28*a)
			switch {
			case yy == top && xx == left:
				ch = "╭"
			case yy == top && xx == left+w-1:
				ch = "╮"
			case yy == top+h-1 && xx == left:
				ch = "╰"
			case yy == top+h-1 && xx == left+w-1:
				ch = "╯"
			case yy == top || yy == top+h-1:
				ch = "─"
			case xx == left || xx == left+w-1:
				ch = "│"
			}
			if yy == top {
				fg = mix(bg, rgb{1, 1, 1}, 0.45*a) // light catches the top edge
			}
			c.text(xx, yy, ch, fg, &bg, false)
		}
	}
}

// introSpring overshoots slightly as the knot pops in.
func introSpring(t float64) float64 {
	if t <= 0 {
		return 0
	}
	return 1 - math.Exp(-6*t)*math.Cos(7*t)
}

func boolF(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
