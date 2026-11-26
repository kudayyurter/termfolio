package main

import (
	"math"
	"strings"

	"github.com/kudayyurter/termfolio/internal/pixelfont"
)

// synth is look A: a synthwave sunset over a rushing neon grid.
type synth struct{}

func (synth) name() string { return "synthwave" }

var (
	synSkyTop  = hex("#07021a")
	synSkyMid  = hex("#2a0b52")
	synSkyLow  = hex("#8c1d74")
	synHorizon = hex("#ff5f9e")
	synSunTop  = hex("#ffe66b")
	synSunBot  = hex("#ff2d7a")
	synGround  = hex("#090118")
	synHaze    = hex("#4a0d5e")
	synGrid    = hex("#ff3bd4")
	synGridFar = hex("#7a2cff")
	synCyan    = hex("#3ff3ff")
	synMount   = hex("#14052c")
	synRidge   = hex("#c13cff")
)

func (synth) draw(c *canvas, s *state) {
	pw, ph := c.pw(), c.ph()
	t := s.t
	intro := smooth(0, 1.6, t)

	horizon := int(float64(ph) * 0.60)
	cx := float64(pw) / 2
	R := math.Min(float64(ph)*0.30, float64(pw)*0.20)
	sunY := float64(horizon) - R*0.30 + (1-intro)*R*1.3 // rises in

	for y := 0; y < ph; y++ {
		for x := 0; x < pw; x++ {
			var col rgb
			if y < horizon {
				// sky
				v := float64(y) / float64(horizon)
				switch {
				case v < 0.5:
					col = mix(synSkyTop, synSkyMid, v/0.5)
				case v < 0.88:
					col = mix(synSkyMid, synSkyLow, (v-0.5)/0.38)
				default:
					col = mix(synSkyLow, synHorizon, (v-0.88)/0.12)
				}
				// stars
				if v < 0.7 {
					if h := hash(x, y); h > 0.985 {
						tw := 0.5 + 0.5*math.Sin(t*2.3+h*80)
						col = mix(col, rgb{1, 0.9, 1}, (h-0.985)/0.015*tw*(1-v/0.7))
					}
				}
				// sun
				dx, dy := float64(x)-cx, float64(y)-sunY
				d := math.Hypot(dx, dy)
				if d < R {
					sv := (float64(y) - (sunY - R)) / (2 * R)
					sc := mix(synSunTop, synSunBot, clamp(sv*1.1, 0, 1))
					// scrolling stripes in the lower half, widening downward
					gap := false
					if sv > 0.45 {
						period := R * 0.16
						ph := math.Mod(float64(y)-sunY+t*4, period)
						if ph < 0 {
							ph += period
						}
						gw := (sv - 0.45) / 0.55 * period * 0.62
						gap = ph < gw
					}
					if !gap {
						edge := smooth(R, R-1.2, d)
						col = mix(col, sc, edge)
					}
				} else {
					glow := math.Exp(-(d-R)/(R*0.35)) * 0.55
					col = col.add(synSunBot.mul(glow * 0.6))
				}
				// mountains in front of the sun
				mx := float64(x) / float64(pw)
				centre := 1 - 0.75*math.Exp(-math.Pow((mx-0.5)/0.18, 2))
				hgt := (math.Sin(mx*17+1.3)*0.5 + math.Sin(mx*41+0.4)*0.25 + math.Sin(mx*93)*0.12 + 0.9) * float64(ph) * 0.085 * centre
				top := float64(horizon) - hgt
				if float64(y) >= top {
					col = synMount
					if float64(y)-top < 1.2 {
						col = mix(synMount, synRidge, 0.8)
					} else {
						// faint wireframe on the slopes
						if int(float64(x)*0.5+float64(y))%9 == 0 {
							col = mix(col, synRidge, 0.18)
						}
					}
				}
			} else {
				// ground with perspective grid
				d := float64(y-horizon) + 0.5
				K := float64(ph) * 0.9
				z := K / d
				col = mix(synHaze, synGround, smooth(0, float64(ph)*0.18, d))
				fade := smooth(0, float64(ph)*0.25, d)

				// horizontal lines scroll toward the viewer; box-filtered so
				// lines thin into haze near the horizon instead of banding
				zz := z*0.35 - t*1.6
				fz := math.Abs(zz - math.Round(zz))
				fpz := 0.35 * K / (d * d) // world units per pixel row
				hl := coverage(fz, fpz, 0.07)
				glowH := coverage(fz, fpz, 0.35) * 0.25

				// vertical lines converge on the vanishing point
				wx := (float64(x) - cx) / d * 0.9
				fx := math.Abs(wx - math.Round(wx))
				fpx := 0.9 / d
				vl := coverage(fx, fpx, 0.05)
				glowV := coverage(fx, fpx, 0.25) * 0.25

				line := math.Min(1, hl+vl)
				gc := mix(synGridFar, synGrid, fade)
				col = mix(col, gc, line*(0.45+0.55*fade))
				col = col.add(gc.mul((glowH + glowV) * fade))
				// horizon glow line
				col = col.add(synHorizon.mul(math.Exp(-d/2.0) * 0.9))
			}
			// scanlines and vignette
			if y%2 == 1 {
				col = col.mul(0.84)
			}
			vx := (float64(x)/float64(pw) - 0.5) * 2
			vy := (float64(y)/float64(ph) - 0.5) * 2
			col = col.mul(1 - 0.28*(vx*vx*0.6+vy*vy*0.5))
			c.set(x, y, col.mul(0.25+0.75*intro))
		}
	}

	// chrome title
	title := pixelfont.MustText("KUDAY YURTER")
	scale := 2
	if title.Width()*2+4 > pw || ph < 40 {
		scale = 1
	}
	title = pixelfont.Scale(title, scale)
	if title.Width() <= pw-2 {
		tw, th := title.Width(), len(title)
		ox := (pw - tw) / 2
		oy := int(sunY-R) - th - 2
		if oy < 2 {
			oy = 2
		}
		drop := smooth(0.3, 1.4, t)
		oy -= int((1 - drop) * 8)
		for ty, row := range title {
			v := float64(ty) / float64(th-1)
			var chrome rgb
			switch {
			case v < 0.48:
				chrome = mix(hex("#ffffff"), hex("#8fe3ff"), v/0.48)
			case v < 0.55:
				chrome = hex("#2b1460")
			default:
				chrome = mix(hex("#ff7ad9"), hex("#ffd36b"), (v-0.55)/0.45)
			}
			for tx, b := range row {
				if b != '1' {
					continue
				}
				// pink outline shadow
				c.set(ox+tx+1, oy+ty+1, mix(c.get(ox+tx+1, oy+ty+1), hex("#ff2d7a"), 0.85*drop))
			}
			for tx, b := range row {
				if b == '1' {
					// a specular glint sweeps across
					g := math.Exp(-math.Pow((float64(tx)-math.Mod(t*40, float64(tw)*3)+float64(ty)*0.6)/3, 2))
					c.set(ox+tx, oy+ty, mix(mix(c.get(ox+tx, oy+ty), chrome, drop), rgb{1, 1, 1}, g*0.8))
				}
			}
		}
		// subtitle under the title
		sub := spaced("DATA · CODE · SYSTEMS")
		sy := (oy+th)/2 + 1
		if sy < c.h && smooth(1.0, 1.8, t) > 0 {
			n := int(float64(len([]rune(sub))) * smooth(1.0, 1.8, t))
			r := []rune(sub)[:n]
			c.text((c.w-len([]rune(sub)))/2, sy, string(r), synCyan, nil, true)
		}
	}

	// menu on the grid
	my := int(float64(horizon)/2) + (c.h-horizon/2)/2 + 1
	if s.openS.pos > 0.02 {
		my = c.h - 2
	}
	labels := make([]string, len(menu))
	widths := 0
	for i, m := range menu {
		labels[i] = spaced(strings.ToUpper(m))
		widths += len([]rune(labels[i]))
	}
	gap := 6
	total := widths + gap*(len(menu)-1)
	x := (c.w - total) / 2
	xs := make([]float64, len(menu))
	ws := make([]float64, len(menu))
	mi := smooth(1.4, 2.2, t)
	for xx := x - 4; xx < x+total+4; xx++ {
		for _, yy := range []int{my - 1, my, my + 1} {
			edge := smooth(0, 6, float64(min(xx-(x-4), x+total+4-xx)))
			bg := mix(c.under(xx, yy), hex("#07021a"), 0.75*mi*edge)
			c.text(xx, yy, " ", bg, &bg, false)
		}
	}
	for i, l := range labels {
		xs[i], ws[i] = float64(x), float64(len([]rune(l)))
		fg := mix(hex("#07021a"), hex("#b89cff"), mi)
		if i == s.cursor {
			fg = mix(hex("#07021a"), hex("#ffffff"), mi)
		}
		c.text(x, my, l, fg, nil, i == s.cursor)
		x += len([]rune(l)) + gap
	}
	// sliding neon underline
	if mi > 0 {
		p := s.cursorS.pos
		i0 := int(math.Floor(clamp(p, 0, float64(len(menu)-1))))
		i1 := min(i0+1, len(menu)-1)
		f := p - float64(i0)
		ux := xs[i0] + (xs[i1]-xs[i0])*f - 1
		uw := ws[i0] + (ws[i1]-ws[i0])*f + 2
		for k := 0; k < int(uw); k++ {
			pulse := 0.75 + 0.25*math.Sin(t*5+float64(k)*0.4)
			c.text(int(ux)+k, my+1, "▀", mix(synGrid, synCyan, float64(k)/uw).mul(pulse*mi), nil, false)
		}
	}

	// page panel rising from the grid
	if o := clamp(s.openS.pos, 0, 1.1); o > 0.01 {
		lines := pages[menu[s.cursor]]
		pwid := min(c.w-4, 76)
		phgt := len(lines) + 4
		top := c.h - 4 - int(float64(phgt)*o)
		left := (c.w - pwid) / 2
		for yy := top; yy < c.h-4 && yy < top+phgt; yy++ {
			for xx := left; xx < left+pwid; xx++ {
				bg := mix(c.under(xx, yy), hex("#0b0320"), 0.82)
				ch := " "
				fg := synCyan
				switch {
				case yy == top && xx == left:
					ch = "╔"
				case yy == top && xx == left+pwid-1:
					ch = "╗"
				case yy == top:
					ch = "═"
				case xx == left || xx == left+pwid-1:
					ch = "║"
				}
				if yy == top || xx == left || xx == left+pwid-1 {
					fg = mix(synGrid, synCyan, float64(xx-left)/float64(pwid))
				}
				c.text(xx, yy, ch, fg, &bg, false)
			}
		}
		head := " " + spaced(strings.ToUpper(menu[s.cursor])) + " "
		bg := hex("#0b0320")
		c.text(left+3, top, head, hex("#ffffff"), &bg, true)
		typed := int((s.t - s.openAt) * 90)
		for i, l := range lines {
			yy := top + 2 + i
			if yy >= c.h-4 {
				break
			}
			r := []rune(l)
			n := clamp(float64(typed-i*20), 0, float64(len(r)))
			bgc := mix(c.under(left+3, yy), hex("#0b0320"), 0.82)
			_ = bgc
			c.textFn(left+3, yy, string(r[:int(n)]), nil, false, func(int) rgb { return hex("#f2e9ff") })
		}
	}

	hint := "←→ move · ↵ open · esc back · q quit"
	c.text((c.w-len([]rune(hint)))/2, c.h-1, hint, hex("#8a6fb0"), nil, false)
}

func spaced(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i, ch := range r {
		if i > 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// coverage is the fraction of a pixel of width fp, centred at distance f
// from a line of width th, that the line covers.
func coverage(f, fp, th float64) float64 {
	lo, hi := math.Max(f-fp/2, -th/2), math.Min(f+fp/2, th/2)
	return clamp((hi-lo)/math.Max(fp, 1e-6), 0, 1)
}
