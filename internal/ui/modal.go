package ui

import (
	"phantom/internal/theme"
)

// ModalTone controls restrained semantic tinting inside an Inspector modal.
type ModalTone int

const (
	ToneNormal ModalTone = iota
	ToneDim
	ToneAccent
	ToneAccent2
	ToneGood
	ToneWarn
	ToneSection
)

// ModalLine represents a single formatted row inside a centered Inspector modal.
type ModalLine struct {
	Key   string
	Value string
	Tone  ModalTone
}

// DrawModal renders a centered, rounded-hairline Inspector overlay over the active canvas.
func DrawModal(c *Canvas, area Rect, title, badge, subtitle string, lines []ModalLine, th theme.Theme) {
	if area.W < 34 || area.H < 10 {
		return
	}

	mw := int(float64(area.W) * 0.72)
	if mw > 84 {
		mw = 84
	}
	if mw < 46 {
		mw = area.W - 4
	}
	if mw > area.W-2 {
		mw = area.W - 2
	}

	wantH := len(lines) + 6
	if subtitle != "" {
		wantH++
	}
	mh := wantH
	if mh > area.H-2 {
		mh = area.H - 2
	}
	if mh < 9 {
		mh = 9
	}

	mx := area.X + (area.W-mw)/2
	my := area.Y + (area.H-mh)/2

	// Subtle 1-cell border margin backdrop around modal so underlying dense text stays quiet
	outer := Rect{
		X: maxInt(area.X, mx-1),
		Y: maxInt(area.Y, my-1),
		W: minInt(area.X+area.W-maxInt(area.X, mx-1), mw+2),
		H: minInt(area.Y+area.H-maxInt(area.Y, my-1), mh+2),
	}
	c.FillRect(outer, ' ', Style{Fg: th.Muted, Bg: th.Bg})

	box := Rect{X: mx, Y: my, W: mw, H: mh}
	in := DrawBox(c, box, title, badge, th, true)
	if in.W < 10 || in.H < 4 {
		return
	}

	cy := in.Y
	if subtitle != "" {
		c.DrawText(in.X+1, cy, in.W-2, Truncate(subtitle, in.W-2), Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
		cy++
		DrawDivider(c, in.X+1, cy, in.W-2, th, th.Surface)
		cy++
	}

	maxRowY := in.Y + in.H - 2
	keyW := 16
	if in.W < 52 {
		keyW = 12
	}

	for _, ln := range lines {
		if cy >= maxRowY {
			break
		}
		if ln.Tone == ToneSection {
			c.DrawText(in.X+1, cy, in.W-2, Truncate(ln.Key, in.W-2), Style{Fg: th.Accent2, Bg: th.Surface, Bold: true})
			cy++
			continue
		}

		valCol := th.Text
		bold := false
		switch ln.Tone {
		case ToneDim:
			valCol = th.TextDim
		case ToneAccent:
			valCol = th.Accent
			bold = true
		case ToneAccent2:
			valCol = th.Accent2
		case ToneGood:
			valCol = th.Good
		case ToneWarn:
			valCol = th.Warn
			bold = true
		}

		if ln.Key == "" {
			c.DrawText(in.X+1, cy, in.W-2, Truncate(ln.Value, in.W-2), Style{Fg: valCol, Bg: th.Surface, Bold: bold})
		} else {
			c.DrawText(in.X+1, cy, keyW, Truncate(ln.Key, keyW), Style{Fg: th.Muted, Bg: th.Surface})
			vx := in.X + 2 + keyW
			vw := in.X + in.W - vx - 1
			if vw > 2 {
				c.DrawText(vx, cy, vw, Truncate(ln.Value, vw), Style{Fg: valCol, Bg: th.Surface, Bold: bold})
			}
		}
		cy++
	}

	// Footer strip inside modal
	fy := in.Y + in.H - 1
	DrawDivider(c, in.X+1, fy-1, in.W-2, th, th.Surface)
	c.DrawText(in.X+1, fy, in.W-18, "↑/↓ SWITCH ITEM · TAB PANE", Style{Fg: th.Muted, Bg: th.Surface})
	c.DrawTextRight(in.X+in.W-1, fy, "ESC / ENTER CLOSE", Style{Fg: th.TextDim, Bg: th.Surface})
}
