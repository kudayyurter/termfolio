// Command looks is a throwaway spike: three candidate home screens for
// termfolio. Tab or 1/2/3 switches look, ↑↓ moves, Enter opens, Esc backs,
// q quits. Run locally with `go run ./cmd/looks`, or serve over SSH with
// `go run ./cmd/looks -ssh :2222` and `ssh -p 2222 localhost`.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	bm "charm.land/wish/v2/bubbletea"
	"github.com/charmbracelet/colorprofile"
)

var menu = []string{"About", "Work", "Projects", "Contact"}

var pages = map[string][]string{
	"About": {
		"I'm Kuday, a Computer Science student at Texas A&M University–Victoria.",
		"I build software that replaces slow, manual work with tools people use.",
		"",
		"Data science intern at Cummins: dashboards, a machine learning model,",
		"AI assistants and internal apps.",
	},
	"Work": {
		"Cummins ............... Data Science Intern      2026 —",
		"Engrave Me Now ........ Operations Manager       2025 — 2026",
		"University of Houston . IT Support Specialist    2023 — 2024",
		"iFixandRepair ......... Store Manager            2020 — 2022",
	},
	"Projects": {
		"Kessler ......... live 3D globe of everything in Earth orbit",
		"Dispatch ........ coding agents side by side in one terminal",
		"RL Racer ........ cars that learn to race, from scratch",
		"Clash of Valor .. a duel game in ASCII 3D",
	},
	"Contact": {
		"web ....... kudayyurter.dev",
		"github .... github.com/kudayyurter",
		"linkedin .. linkedin.com/in/kudayyurter",
	},
}

// state is everything a look draws from.
type state struct {
	t       float64 // seconds since start
	dt      float64
	cursor  int
	open    bool
	openAt  float64 // when open last changed
	cursorS spring  // eased cursor position
	openS   spring  // 0 closed .. 1 open
}

type look interface {
	name() string
	draw(c *canvas, s *state)
}

type model struct {
	w, h  int
	looks []look
	cur   int
	start time.Time
	last  time.Time
	s     state
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second/20, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func newModel(first int) model {
	now := time.Now()
	return model{w: 80, h: 24, looks: []look{&synth{}, &editorial{}, &scene{}}, cur: first, start: now, last: now}
}

func (m model) Init() tea.Cmd { return tick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tickMsg:
		now := time.Time(msg)
		m.s.dt = min(now.Sub(m.last).Seconds(), 0.1)
		m.last = now
		m.s.t = now.Sub(m.start).Seconds()
		m.s.cursorS.step(float64(m.s.cursor), m.s.dt)
		target := 0.0
		if m.s.open {
			target = 1
		}
		m.s.openS.step(target, m.s.dt)
		return m, tick()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.switchTo((m.cur + 1) % len(m.looks))
		case "shift+tab":
			m.switchTo((m.cur + len(m.looks) - 1) % len(m.looks))
		case "1", "2", "3":
			m.switchTo(int(msg.String()[0] - '1'))
		case "up", "k":
			if !m.s.open {
				m.s.cursor = (m.s.cursor + len(menu) - 1) % len(menu)
			}
		case "down", "j":
			if !m.s.open {
				m.s.cursor = (m.s.cursor + 1) % len(menu)
			}
		case "left", "h":
			if !m.s.open && m.cur == 0 {
				m.s.cursor = (m.s.cursor + len(menu) - 1) % len(menu)
			} else {
				m.setOpen(false)
			}
		case "right", "l":
			if !m.s.open && m.cur == 0 {
				m.s.cursor = (m.s.cursor + 1) % len(menu)
			}
		case "enter", "space":
			m.setOpen(!m.s.open)
		case "esc", "backspace":
			m.setOpen(false)
		}
	}
	return m, nil
}

func (m *model) switchTo(i int) {
	m.cur = i
	m.start = time.Now() // replay the intro
	m.s.t = 0
	m.s.open = false
	m.s.openS = spring{}
}

func (m *model) setOpen(v bool) {
	if m.s.open != v {
		m.s.open = v
		m.s.openAt = m.s.t
	}
}

func (m model) View() tea.View {
	c := newCanvas(max(m.w, 1), max(m.h, 1))
	m.looks[m.cur].draw(c, &m.s)
	// look switcher, bottom right
	label := fmt.Sprintf(" %d/3 %s · tab ", m.cur+1, m.looks[m.cur].name())
	dim := rgb{0.55, 0.55, 0.6}
	c.text(c.w-len([]rune(label))-1, c.h-1, label, dim, nil, false)
	v := tea.NewView(c.render())
	v.AltScreen = true
	return v
}

func main() {
	addr := flag.String("ssh", "", "serve over SSH on this address instead of running locally")
	first := flag.Int("look", 1, "look to start on (1-3)")
	dump := flag.Float64("dump", -1, "print one frame at this time (seconds) and exit")
	dw := flag.Int("w", 190, "dump width")
	dh := flag.Int("h", 52, "dump height")
	cur := flag.Int("cursor", 0, "dump: menu cursor")
	openFor := flag.Float64("open", -1, "dump: seconds since a page opened (<0: closed)")
	flag.Parse()
	start := max(0, min(2, *first-1))

	if *dump >= 0 {
		m := newModel(start)
		st := state{t: *dump, dt: 0.05, cursor: *cur}
		st.cursorS.pos = float64(*cur)
		if *openFor >= 0 {
			st.open, st.openAt, st.openS.pos = true, *dump-*openFor, 1
		}
		c := newCanvas(*dw, *dh)
		m.looks[start].draw(c, &st)
		fmt.Print(c.render())
		return
	}

	if *addr == "" {
		p := tea.NewProgram(newModel(start), tea.WithColorProfile(colorprofile.TrueColor))
		if _, err := p.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	srv, err := wish.NewServer(
		wish.WithAddress(*addr),
		wish.WithHostKeyPath(".data/looks_ed25519"),
		wish.WithMiddleware(bm.Middleware(func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
			pty, _, _ := s.Pty()
			m := newModel(start)
			m.w, m.h = pty.Window.Width, pty.Window.Height
			return m, []tea.ProgramOption{tea.WithColorProfile(colorprofile.TrueColor)}
		})),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("serving on", *addr, "— ssh -p", (*addr)[1:], "localhost")
	go func() { _ = srv.ListenAndServe() }()
	<-context.Background().Done()
}
