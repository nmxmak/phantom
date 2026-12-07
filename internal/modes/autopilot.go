package modes

import (
	"fmt"
	"math/rand"

	"phantom/internal/theme"
	"phantom/internal/ui"
)

// CycleController is implemented by rotation modes (06 Autopilot, 07 Full-Shift).
type CycleController interface {
	ResetCycle()
	SkipNext()
	ActiveIndex() int
}

// AutopilotMode automatically cycles smoothly across child modes on a fixed wall-clock interval.
type AutopilotMode struct {
	meta     Meta
	label    string
	children []Mode
	active   int
	timer    float64
	interval float64
}

func NewAutopilotMode(children []Mode) *AutopilotMode {
	return &AutopilotMode{
		label:    "◈ AUTOPILOT",
		children: children,
		interval: 45.0,
		meta: Meta{
			Index:    "06",
			Code:     "AUTO // OPS",
			Title:    "Autopilot Multi-Workspace",
			Subtitle: "Seamlessly rotates across consoles 01-05 every 45s",
			Domain:   "WORKSTATION",
			Streams: []string{
				"Autonomous rotation across Cluster, Netflow, Build, Audit & Stream",
				"45-second fast cadence ideal for secondary status displays",
				"Subtle countdown progress ribbon along the top workspace bar",
				"Press N at any time to skip immediately to the next console",
			},
			LayoutHint: []string{
				"┌────────────────────────────────────────────┐",
				"│  AUTO-CYCLE [01] → [02] → [03] → [04] → 05 │",
				"├────────────────────────────────────────────┤",
				"│                                            │",
				"│         ACTIVE WORKSPACE VIEWPORT          │",
				"│                                            │",
				"└────────────────────────────────────────────┘",
			},
		},
	}
}

func NewFullShiftMode(children []Mode) *AutopilotMode {
	return &AutopilotMode{
		label:    "◈ FULL-SHIFT",
		children: children,
		interval: 600.0, // 10 minutes per profile
		meta: Meta{
			Index:    "07",
			Code:     "AUTO // SHIFT",
			Title:    "Full-Shift 10m Rotation",
			Subtitle: "Auto-runs 01 through 06 for 10m each, looping continuously",
			Domain:   "SHIFT / 60m",
			Streams: []string{
				"Sequential 10-minute deep runs: 01 → 02 → 03 → 04 → 05 → 06 → 01",
				"Wall-clock 600s timer independent of simulation pace ([ / ])",
				"Clean MM:SS countdown ribbon with progress bar & step index",
				"Press N to advance early, SPACE to pause, or ESC for main menu",
			},
			LayoutHint: []string{
				"┌────────────────────────────────────────────┐",
				"│  SHIFT 10m: 01 → 02 → 03 → 04 → 05 → 06 ↻  │",
				"├────────────────────────────────────────────┤",
				"│                                            │",
				"│      CURRENT 10-MIN WORKSPACE CONSOLE      │",
				"│                                            │",
				"└────────────────────────────────────────────┘",
			},
		},
	}
}

func (m *AutopilotMode) Meta() Meta {
	return m.meta
}

func (m *AutopilotMode) Init(rng *rand.Rand) {
	m.active = 0
	m.timer = 0
	for _, ch := range m.children {
		ch.Init(rng)
	}
}

func (m *AutopilotMode) ResetCycle() {
	m.active = 0
	m.timer = 0
	if len(m.children) > 0 {
		if cc, ok := m.children[0].(CycleController); ok {
			cc.ResetCycle()
		}
	}
}

func (m *AutopilotMode) SkipNext() {
	if len(m.children) == 0 {
		return
	}
	m.timer = 0
	m.active = (m.active + 1) % len(m.children)
	if cc, ok := m.children[m.active].(CycleController); ok {
		cc.ResetCycle()
	}
}

func (m *AutopilotMode) ActiveIndex() int {
	return m.active
}

func (m *AutopilotMode) Update(dt float64, pace float64) {
	if len(m.children) == 0 {
		return
	}
	m.timer += dt
	for m.timer >= m.interval {
		m.timer -= m.interval
		m.active = (m.active + 1) % len(m.children)
		if cc, ok := m.children[m.active].(CycleController); ok {
			cc.ResetCycle()
		}
	}
	m.children[m.active].Update(dt, pace)
}

func (m *AutopilotMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if len(m.children) == 0 || area.H < 4 {
		return
	}
	cur := m.children[m.active]
	meta := cur.Meta()
	rem := int(m.interval - m.timer + 0.999)
	if rem < 0 {
		rem = 0
	}

	strip := ui.Rect{X: area.X, Y: area.Y, W: area.W, H: 1}
	c.FillRect(strip, ' ', ui.Style{Fg: th.Text, Bg: th.Bg})
	c.DrawText(area.X+1, area.Y, 15, m.label, ui.Style{Fg: th.Accent, Bg: th.Bg, Bold: true})
	c.DrawText(area.X+16, area.Y, 38,
		fmt.Sprintf("ACTIVE [%02d/%02d] %s", m.active+1, len(m.children), meta.Code),
		ui.Style{Fg: th.Text, Bg: th.Bg})

	var nextLabel string
	if m.interval >= 60 {
		nextLabel = fmt.Sprintf("NEXT IN %02d:%02d", rem/60, rem%60)
	} else {
		nextLabel = fmt.Sprintf("NEXT IN %02ds", rem)
	}

	barW := 20
	if area.W > 78 {
		bx := area.X + area.W - barW - len(nextLabel) - 3
		ui.DrawBar(c, bx, area.Y, barW, m.timer/m.interval, th.AccentDim, th.Accent, th.Grid, th.Bg)
	}
	c.DrawTextRight(area.X+area.W-1, area.Y, nextLabel, ui.Style{Fg: th.TextDim, Bg: th.Bg})

	childArea := ui.Rect{
		X: area.X,
		Y: area.Y + 1,
		W: area.W,
		H: area.H - 1,
	}
	cur.Render(c, childArea, th)
}
