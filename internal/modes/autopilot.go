package modes

import (
	"fmt"
	"math/rand"

	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

// CycleController is implemented by rotation modes (08 Autopilot, 09 Full-Shift).
type CycleController interface {
	ResetCycle()
	SkipNext()
	ActiveIndex() int
	ActiveMode() Mode
}

// AutopilotMode automatically cycles smoothly across child modes on a fixed wall-clock interval.
type AutopilotMode struct {
	meta        Meta
	label       string
	children    []Mode
	active      int
	timer       float64
	interval    float64
	liveSnap    sysinfo.Snapshot
	liveEnabled bool
}

func NewAutopilotMode(children []Mode) *AutopilotMode {
	return NewAutopilotModeWithInterval(children, 45.0)
}

func NewAutopilotModeWithInterval(children []Mode, intervalSec float64) *AutopilotMode {
	if intervalSec < 5 {
		intervalSec = 45.0
	}
	return &AutopilotMode{
		label:    "◈ AUTOPILOT",
		children: children,
		interval: intervalSec,
		meta: Meta{
			Index:    "08",
			Code:     "AUTO // OPS",
			Title:    "Autopilot Multi-Workspace",
			Subtitle: fmt.Sprintf("Seamlessly rotates across consoles 01-07 every %.0fs", intervalSec),
			Domain:   "WORKSTATION",
			TmuxWin:  "ops",
			Streams: []string{
				"Autonomous rotation across Cluster, Netflow, Build, Audit, Stream, AI & DB",
				fmt.Sprintf("%.0f-second cadence ideal for secondary telemetry displays", intervalSec),
				"Full Tab/Enter Inspector & live telemetry support forwarded to active pane",
				"Press N at any time to skip immediately to the next console",
			},
			LayoutHint: []string{
				"┌────────────────────────────────────────────┐",
				"│  AUTO-CYCLE [01]→[02]→[03]→[04]→[05]→06→07 │",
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
	return NewFullShiftModeWithInterval(children, 600.0)
}

func NewFullShiftModeWithInterval(children []Mode, intervalSec float64) *AutopilotMode {
	if intervalSec < 60 {
		intervalSec = 600.0
	}
	mins := int(intervalSec / 60.0)
	totalMins := mins * len(children)
	return &AutopilotMode{
		label:    "◈ FULL-SHIFT",
		children: children,
		interval: intervalSec,
		meta: Meta{
			Index:    "09",
			Code:     "AUTO // SHIFT",
			Title:    fmt.Sprintf("Full-Shift %dm Rotation", mins),
			Subtitle: fmt.Sprintf("Auto-runs 01 through 08 for %dm each, looping continuously", mins),
			Domain:   fmt.Sprintf("SHIFT / %dm", totalMins),
			TmuxWin:  "shift",
			Streams: []string{
				fmt.Sprintf("Sequential %d-minute deep runs: 01 → 02 → 03 → 04 → 05 → 06 → 07 → 08 → 01", mins),
				fmt.Sprintf("Wall-clock %.0fs timer independent of simulation pace ([ / ])", intervalSec),
				"Clean MM:SS countdown ribbon with progress bar & step index",
				"Press N to advance early, SPACE to pause, or ESC for main menu",
			},
			LayoutHint: []string{
				"┌────────────────────────────────────────────┐",
				"│  SHIFT 10m: 01→02→03→04→05→06→07→08 ↻      │",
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

func (m *AutopilotMode) closeCurrentInspector() {
	if len(m.children) == 0 {
		return
	}
	if im, ok := m.children[m.active].(Interactive); ok {
		im.CloseInspector()
	}
}

func (m *AutopilotMode) ResetCycle() {
	m.closeCurrentInspector()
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
	m.closeCurrentInspector()
	m.timer = 0
	m.active = (m.active + 1) % len(m.children)
	if cc, ok := m.children[m.active].(CycleController); ok {
		cc.ResetCycle()
	}
}

func (m *AutopilotMode) ActiveIndex() int {
	return m.active
}

func (m *AutopilotMode) ActiveMode() Mode {
	if len(m.children) == 0 {
		return m
	}
	cur := m.children[m.active]
	if cc, ok := cur.(CycleController); ok {
		return cc.ActiveMode()
	}
	return cur
}

func (m *AutopilotMode) SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool) {
	m.liveSnap = snap
	m.liveEnabled = enabled
	for _, ch := range m.children {
		if la, ok := ch.(LiveAware); ok {
			la.SetLiveTelemetry(snap, enabled)
		}
	}
}

func (m *AutopilotMode) CycleFocus() {
	if len(m.children) == 0 {
		return
	}
	if im, ok := m.children[m.active].(Interactive); ok {
		im.CycleFocus()
	}
}

func (m *AutopilotMode) MoveSelection(delta int) {
	if len(m.children) == 0 {
		return
	}
	if im, ok := m.children[m.active].(Interactive); ok {
		im.MoveSelection(delta)
	}
}

func (m *AutopilotMode) ToggleInspector() bool {
	if len(m.children) == 0 {
		return false
	}
	if im, ok := m.children[m.active].(Interactive); ok {
		return im.ToggleInspector()
	}
	return false
}

func (m *AutopilotMode) InspectorOpen() bool {
	if len(m.children) == 0 {
		return false
	}
	if im, ok := m.children[m.active].(Interactive); ok {
		return im.InspectorOpen()
	}
	return false
}

func (m *AutopilotMode) CloseInspector() {
	m.closeCurrentInspector()
}

func (m *AutopilotMode) Update(dt float64, pace float64) {
	if len(m.children) == 0 {
		return
	}
	m.timer += dt
	for m.timer >= m.interval {
		m.closeCurrentInspector()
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
