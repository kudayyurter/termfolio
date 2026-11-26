package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kudayyurter/termfolio/internal/pixelfont"
)

// editorial is look B: big type, lots of room, one accent color.
type editorial struct{}

func (editorial) name() string { return "editorial" }

var (
	edPaper  = hex("#0f0f0e")
	edInk    = hex("#ecebe4")
	edMuted  = hex("#6f6e69")
	edFaint  = hex("#3a3936")
	edHair   = hex("#2a2927")
	edAccent = hex("#ff4d2e")
)

func (editorial) draw(c *canvas, s *state) {
	t := s.t
	for i := range c.px {
		c.px[i] = edPaper
	}
	mx := max(2, c.w/14)
	right := c.w - mx
	open := clamp(s.openS.pos, 0, 1)

	// top bar
	head := spaced("KY") + "   " + "PORTFOLIO — VOL. 26"
	c.text(mx, 1, typedRunes(head, t, 0.1, 60), edMuted, nil, false)
	clock := strings.ToUpper(time.Now().Format("Mon 02 Jan · 15:04:05"))
	c.text(right-len([]rune(clock)), 1, typedRunes(clock, t, 0.3, 60), edMuted, nil, false)
	hairline(c, mx, right, 2, smooth(0.2, 1.1, t))

	// the name, revealed letter by letter from a baseline mask
	wide := c.w >= 100
	scale := 2
	if c.h < 30 || c.w < 70 {
		scale = 1
	}
	words := []string{"KUDAY", "YURTER"}
	nameTop := 3*2 + 2
	if !wide {
		nameTop = 3 * 2
	}
	gh := pixelfont.Height * scale
	letter := 0
	for wi, word := range words {
		x := mx
		y := nameTop + wi*(gh+scale*2)
		for _, r := range word {
			g := pixelfont.Scale(pixelfont.MustText(string(r)), scale)
			start := 0.35 + float64(letter)*0.07
			p := smooth(start, start+0.55, t)
			// rise: rows appear from the bottom up with a small slide
			show := int(float64(gh) * p)
			slide := int((1 - p) * float64(scale*3))
			ink := mix(edInk, edFaint, open*0.75)
			blit(c, g, x, y+slide, func(px, py int) (rgb, bool) {
				return ink, py >= gh-show
			})
			x += g.Width() + scale
			letter++
		}
	}
	nameBottom := nameTop + 2*gh + scale*2

	// tagline with a blinking caret
	tagRow := nameBottom/2 + 2
	tag := "Builds tools that replace slow, manual work."
	typed := typedRunes(tag, t, 1.3, 45)
	end := c.text(mx, tagRow, typed, mix(edInk, edMuted, open), nil, false)
	if math.Mod(t, 1.0) < 0.55 {
		c.text(end, tagRow, "▍", edAccent, nil, false)
	}
	c.text(mx, tagRow+1, typedRunes("Computer Science · Texas A&M–Victoria · Data Science at Cummins", t, 1.9, 70), edMuted, nil, false)

	// menu: right column when wide, under the tagline when narrow
	menuX, menuY := mx, tagRow+4
	if wide {
		menuX, menuY = right-26, nameTop/2+1
	}
	for i, m := range menu {
		appear := smooth(1.0+float64(i)*0.12, 1.5+float64(i)*0.12, t)
		if appear <= 0 {
			continue
		}
		y := menuY + i*2
		d := math.Abs(s.cursorS.pos - float64(i))
		sel := clamp(1-d, 0, 1) // 1 at the cursor, eased by the spring
		num := fmt.Sprintf("%02d", i+1)
		c.text(menuX, y, num, mix(edMuted, edAccent, sel).mul(appear), nil, false)
		dash := int(math.Round(sel * 4))
		x := menuX + 3
		c.text(x, y, strings.Repeat("─", dash), edAccent.mul(appear), nil, false)
		lab := strings.ToUpper(m)
		c.text(x+dash+boolInt(dash > 0), y, spaced(lab), mix(edMuted, edInk, sel).mul(appear), nil, sel > 0.5)
	}

	// the open page: big index number + text typed in
	if open > 0.01 {
		// the page takes the lower half, under the name
		px, py := mx, tagRow+4
		if !wide {
			py = menuY + len(menu)*2 + 1
		}
		numBig := pixelfont.MustText(fmt.Sprintf("%02d", s.cursor+1))
		since := s.t - s.openAt
		if s.open {
			blit(c, numBig, px, py*2, func(x, y int) (rgb, bool) {
				return edAccent, float64(y) < since*40
			})
			c.text(px+12, py+1, typedRunes(spaced(strings.ToUpper(menu[s.cursor])), since, 0.1, 60), edInk, nil, true)
			hairline(c, px, right, py+5, smooth(0.15, 0.6, since))
			for i, l := range pages[menu[s.cursor]] {
				c.text(px, py+7+i, typedRunes(l, since, 0.35+float64(i)*0.08, 140), edInk, nil, false)
			}
		}
	}

	// selected work: a three-column grid above the footer
	if !s.open && open < 0.05 && wide && c.h >= 34 {
		gy := c.h - 12
		colW := (right - mx) / 3
		c.text(mx, gy, typedRunes("SELECTED WORK", t, 2.2, 40), edMuted, nil, false)
		hairline(c, mx, right, gy+1, smooth(2.2, 2.9, t))
		items := [][3]string{
			{"01", "Kessler", "Every tracked object in orbit, live on a 3D globe."},
			{"02", "Dispatch", "Coding agents side by side in tiled terminals."},
			{"03", "RL Racer", "Cars that learn to race, every algorithm from scratch."},
		}
		for i, it := range items {
			x := mx + i*colW
			a := smooth(2.5+float64(i)*0.15, 3.1+float64(i)*0.15, t)
			c.text(x, gy+3, it[0], edAccent.mul(a), nil, false)
			c.text(x+4, gy+3, it[1], mix(edPaper, edInk, a), nil, true)
			for j, l := range wrap(it[2], colW-6) {
				c.text(x+4, gy+5+j, l, mix(edPaper, edMuted, a), nil, false)
			}
		}
	}

	// footer
	hairline(c, mx, right, c.h-3, smooth(0.6, 1.6, t))
	coords := "29.76°N 95.36°W"
	c.text(mx, c.h-2, typedRunes(coords, t, 1.6, 50), edMuted, nil, false)
	avail := "OPEN TO 2027 INTERNSHIPS"
	ax := (c.w - len(avail) - 2) / 2
	pulse := 0.55 + 0.45*math.Sin(t*3)
	if t > 1.8 {
		c.text(ax, c.h-2, "●", edAccent.mul(pulse), nil, false)
	}
	c.text(ax+2, c.h-2, typedRunes(avail, t, 1.8, 50), edInk, nil, false)
	keys := "↑↓ ↵ ESC Q"
	c.text(right-len([]rune(keys))-18, c.h-2, typedRunes(keys, t, 2.0, 50), edMuted, nil, false)
}

// hairline draws a thin rule on row y from x0 to x1, grown to fraction p.
func hairline(c *canvas, x0, x1, y int, p float64) {
	n := int(float64(x1-x0) * p)
	c.text(x0, y, strings.Repeat("─", n), edHair, nil, false)
}

// typedRunes is s typed out at cps characters per second from start.
func typedRunes(s string, t, start, cps float64) string {
	r := []rune(s)
	n := int(clamp((t-start)*cps, 0, float64(len(r))))
	return string(r[:n])
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func wrap(s string, w int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		if line != "" && len([]rune(line))+1+len([]rune(word)) > w {
			lines = append(lines, line)
			line = word
			continue
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	return append(lines, line)
}
