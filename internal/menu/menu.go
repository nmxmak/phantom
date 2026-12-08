package menu

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"phantom/internal/modes"
	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

// Menu renders the minimalist futuristic command deck and live profile specification.
type Menu struct {
	Selected int
	Profiles []modes.Meta
	elapsed  float64
	hostname string
}

// New creates a Main Menu populated with metadata from the given modes.
func New(ms []modes.Mode) *Menu {
	metas := make([]modes.Meta, len(ms))
	for i, m := range ms {
		metas[i] = m.Meta()
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "wks-ap-east-01"
	}
	return &Menu{
		Selected: 0,
		Profiles: metas,
		hostname: host,
	}
}

// Move moves the selection cursor by delta with wraparound.
func (m *Menu) Move(delta int) {
	if len(m.Profiles) == 0 {
		return
	}
	m.Selected = (m.Selected + delta + len(m.Profiles)) % len(m.Profiles)
}

// Update advances subtle live clock/pulse state.
func (m *Menu) Update(dt float64) {
	m.elapsed += dt
}

// Render draws the full-screen Main Menu centered gracefully in the viewport.
func (m *Menu) Render(c *ui.Canvas, th theme.Theme, liveEnabled bool, snap sysinfo.Snapshot) {
	c.Clear(th.Bg)

	deckW := c.W - 4
	if deckW > 118 {
		deckW = 118
	}
	if deckW < 40 {
		deckW = c.W
	}
	deckH := c.H - 2
	if deckH > 36 {
		deckH = 36
	}
	if deckH < 18 {
		deckH = c.H
	}
	ox := (c.W - deckW) / 2
	oy := (c.H - deckH) / 2
	if ox < 0 {
		ox = 0
	}
	if oy < 0 {
		oy = 0
	}

	// Top minimalist brand bar
	topY := oy
	c.DrawText(ox+1, topY, 12, "◆ PHANTOM", ui.Style{Fg: th.Accent, Bg: th.Bg, Bold: true})
	c.DrawText(ox+12, topY, 38, "TERMINAL TELEMETRY WORKBENCH v3", ui.Style{Fg: th.TextDim, Bg: th.Bg})

	liveTag := "SIM"
	if liveEnabled {
		if snap.Available {
			liveTag = fmt.Sprintf("LIVE CPU %.0f%%", snap.CPUPct)
		} else {
			liveTag = "LIVE (N/A)"
		}
	}
	metaRight := fmt.Sprintf("[%s]  %s  %dx%d  %s", th.Name, liveTag, c.W, c.H, time.Now().Format("15:04:05"))
	c.DrawTextRight(ox+deckW-1, topY, metaRight, ui.Style{Fg: th.TextDim, Bg: th.Bg})

	// Hairline accent rule
	ruleY := topY + 1
	for x := ox; x < ox+deckW; x++ {
		ch := '─'
		col := th.Border
		if x < ox+11 {
			ch = '━'
			col = th.Accent
		}
		c.SetCell(x, ruleY, ch, ui.Style{Fg: col, Bg: th.Bg})
	}

	bodyY := ruleY + 1
	bodyH := deckH - 4
	if bodyH < 10 {
		bodyH = deckH - 3
	}

	showRight := deckW >= 78
	leftW := deckW
	if showRight {
		leftW = int(float64(deckW) * 0.48)
		if leftW < 38 {
			leftW = 38
		}
	}

	leftRect := ui.Rect{X: ox, Y: bodyY, W: leftW, H: bodyH}
	leftIn := ui.DrawBox(c, leftRect, "OPERATION PROFILES", fmt.Sprintf("%02d/%02d", m.Selected+1, len(m.Profiles)), th, true)

	itemH := 3
	if leftIn.H < len(m.Profiles)*3 {
		itemH = 2
	}
	if leftIn.H < len(m.Profiles)*2 {
		itemH = 1
	}

	for i, p := range m.Profiles {
		iy := leftIn.Y + i*itemH
		if iy >= leftIn.Y+leftIn.H {
			break
		}
		sel := i == m.Selected
		rowBg := th.Surface
		if sel {
			rowBg = th.SurfaceHi
			c.FillRect(ui.Rect{X: leftIn.X, Y: iy, W: leftIn.W, H: minMenuInt(itemH, leftIn.Y+leftIn.H-iy)}, ' ', ui.Style{Fg: th.Text, Bg: rowBg})
		}

		if sel {
			for r := 0; r < itemH && iy+r < leftIn.Y+leftIn.H; r++ {
				c.SetCell(leftIn.X, iy+r, '▍', ui.Style{Fg: th.Accent, Bg: rowBg})
			}
		}

		idxCol := th.Muted
		titleCol := th.Text
		if sel {
			idxCol = th.Accent
		}
		c.DrawText(leftIn.X+2, iy, 4, p.Index, ui.Style{Fg: idxCol, Bg: rowBg, Bold: sel})
		c.DrawText(leftIn.X+6, iy, leftIn.W-18, p.Title, ui.Style{Fg: titleCol, Bg: rowBg, Bold: sel})

		if leftIn.W > 30 {
			tagCol := th.Muted
			if sel {
				tagCol = th.Accent2
			}
			c.DrawTextRight(leftIn.X+leftIn.W-1, iy, p.Domain, ui.Style{Fg: tagCol, Bg: rowBg})
		}

		if itemH >= 2 && iy+1 < leftIn.Y+leftIn.H {
			subCol := th.TextDim
			if !sel {
				subCol = th.Muted
			}
			c.DrawText(leftIn.X+6, iy+1, leftIn.W-8, ui.Truncate(p.Subtitle, leftIn.W-8), ui.Style{Fg: subCol, Bg: rowBg})
		}
	}

	// Right technical specification & environment manifest (zero large waveform)
	if showRight && m.Selected >= 0 && m.Selected < len(m.Profiles) {
		p := m.Profiles[m.Selected]
		rightX := ox + leftW + 1
		rightW := ox + deckW - rightX
		rightRect := ui.Rect{X: rightX, Y: bodyY, W: rightW, H: bodyH}
		rIn := ui.DrawBox(c, rightRect, "SPECIFICATION // MANIFEST", p.Code, th, false)

		cy := rIn.Y
		pulseDot := "●"
		if int(m.elapsed*2)%2 == 0 {
			pulseDot = "◉"
		}
		c.DrawText(rIn.X+1, cy, 2, pulseDot, ui.Style{Fg: th.Good, Bg: th.Surface})
		c.DrawText(rIn.X+3, cy, rIn.W-4, p.Title, ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
		cy++
		c.DrawText(rIn.X+3, cy, rIn.W-4, ui.Truncate(p.Subtitle, rIn.W-4), ui.Style{Fg: th.TextDim, Bg: th.Surface})
		cy += 2

		// Compact Environment & Palette Manifest
		if cy+5 < rIn.Y+rIn.H {
			ui.DrawDivider(c, rIn.X+1, cy, rIn.W-2, th, th.Surface)
			cy++
			c.DrawText(rIn.X+1, cy, 12, "RUNTIME", ui.Style{Fg: th.Muted, Bg: th.Surface})
			c.DrawText(rIn.X+13, cy, rIn.W-14, fmt.Sprintf("%s/%s · %d CORES · %s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), ui.Truncate(m.hostname, 18)), ui.Style{Fg: th.Text, Bg: th.Surface})
			cy++
			c.DrawText(rIn.X+1, cy, 12, "TELEMETRY", ui.Style{Fg: th.Muted, Bg: th.Surface})
			if liveEnabled && snap.Available {
				c.DrawText(rIn.X+13, cy, rIn.W-14, fmt.Sprintf("LIVE HOST · CPU %4.1f%% · MEM %4.1f/%4.1fG · LD %.2f", snap.CPUPct, snap.MemUsedGiB, snap.MemTotGiB, snap.Load1), ui.Style{Fg: th.Good, Bg: th.Surface})
			} else if liveEnabled {
				c.DrawText(rIn.X+13, cy, rIn.W-14, "LIVE HOST · FALLBACK (NON-LINUX /PROC)", ui.Style{Fg: th.Warn, Bg: th.Surface})
			} else {
				c.DrawText(rIn.X+13, cy, rIn.W-14, "SYNTHETIC · PRESS L TO BLEND LIVE HOST /PROC", ui.Style{Fg: th.TextDim, Bg: th.Surface})
			}
			cy++
			c.DrawText(rIn.X+1, cy, 12, "PALETTE", ui.Style{Fg: th.Muted, Bg: th.Surface})
			c.DrawText(rIn.X+13, cy, 18, th.Name, ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
			swatches := []theme.RGB{th.Accent, th.Accent2, th.Good, th.Warn, th.TextDim}
			sx := rIn.X + rIn.W - len(swatches)*3 - 1
			if sx > rIn.X+30 {
				for idx, sw := range swatches {
					c.DrawText(sx+idx*3, cy, 2, "■■", ui.Style{Fg: sw, Bg: th.Surface})
				}
			}
			cy += 2
		}

		// Layout blueprint wireframe
		if len(p.LayoutHint) > 0 && cy+len(p.LayoutHint)+2 < rIn.Y+rIn.H-4 {
			ui.DrawDivider(c, rIn.X+1, cy, rIn.W-2, th, th.Surface)
			cy++
			c.DrawText(rIn.X+1, cy, rIn.W-2, "VIEWPORT TOPOLOGY", ui.Style{Fg: th.Muted, Bg: th.Surface})
			cy++
			for _, line := range p.LayoutHint {
				if cy >= rIn.Y+rIn.H-4 {
					break
				}
				c.DrawText(rIn.X+2, cy, rIn.W-3, line, ui.Style{Fg: th.TextDim, Bg: th.Surface})
				cy++
			}
			cy++
		}

		// Active telemetry streams
		if cy+2 < rIn.Y+rIn.H {
			ui.DrawDivider(c, rIn.X+1, cy, rIn.W-2, th, th.Surface)
			cy++
			c.DrawText(rIn.X+1, cy, rIn.W-2, "ACTIVE TELEMETRY STREAMS", ui.Style{Fg: th.Muted, Bg: th.Surface})
			cy++
			for _, st := range p.Streams {
				if cy >= rIn.Y+rIn.H {
					break
				}
				c.DrawText(rIn.X+2, cy, 2, "▸", ui.Style{Fg: th.Accent, Bg: th.Surface})
				c.DrawText(rIn.X+4, cy, rIn.W-5, ui.Truncate(st, rIn.W-5), ui.Style{Fg: th.Text, Bg: th.Surface})
				cy++
			}
		}
	}

	// Minimalist bottom control strip
	footY := bodyY + bodyH + 1
	if footY < c.H {
		leftHint := "↑/↓ SELECT   ENTER LAUNCH   1-9 DIRECT   T THEME   L LIVE"
		rightHint := "IN MODE: TAB/ENTER INSPECT · H TMUX/HIDE · ESC BACK"
		c.DrawText(ox+1, footY, deckW/2+8, leftHint, ui.Style{Fg: th.TextDim, Bg: th.Bg})
		if deckW > len(leftHint)+len(rightHint)+3 {
			c.DrawTextRight(ox+deckW-1, footY, rightHint, ui.Style{Fg: th.Muted, Bg: th.Bg})
		}
	}
}

func minMenuInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
