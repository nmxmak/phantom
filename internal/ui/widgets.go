package ui

import (
	"math"

	"phantom/internal/theme"
)

// Rect represents a rectangular screen region.
type Rect struct {
	X, Y, W, H int
}

// Inner returns the interior rectangle shrunk by 1 cell on every edge.
func (r Rect) Inner() Rect {
	return Rect{
		X: r.X + 1,
		Y: r.Y + 1,
		W: maxInt(0, r.W-2),
		H: maxInt(0, r.H-2),
	}
}

// DrawBox draws a clean rounded-hairline panel with optional title and right badge.
func DrawBox(c *Canvas, r Rect, title, badge string, th theme.Theme, focused bool) Rect {
	if r.W < 2 || r.H < 2 {
		return Rect{}
	}
	bg := th.Surface
	c.FillRect(r, ' ', Style{Fg: th.Text, Bg: bg})

	bCol := th.Border
	if focused {
		bCol = th.BorderHi
	}
	bSt := Style{Fg: bCol, Bg: bg}

	x1 := r.X + r.W - 1
	y1 := r.Y + r.H - 1

	c.SetCell(r.X, r.Y, '╭', bSt)
	c.SetCell(x1, r.Y, '╮', bSt)
	c.SetCell(r.X, y1, '╰', bSt)
	c.SetCell(x1, y1, '╯', bSt)

	for x := r.X + 1; x < x1; x++ {
		c.SetCell(x, r.Y, '─', bSt)
		c.SetCell(x, y1, '─', bSt)
	}
	for y := r.Y + 1; y < y1; y++ {
		c.SetCell(r.X, y, '│', bSt)
		c.SetCell(x1, y, '│', bSt)
	}

	if title != "" && r.W > 6 {
		tSt := Style{Fg: th.Text, Bg: bg, Bold: true}
		if focused {
			tSt.Fg = th.Accent
		}
		maxTitle := r.W - 6
		if badge != "" && len(badge)+4 < maxTitle {
			maxTitle -= len(badge) + 3
		}
		t := " " + Truncate(title, maxTitle) + " "
		c.DrawText(r.X+2, r.Y, r.W-4, t, tSt)
	}

	if badge != "" && r.W > len(badge)+8 {
		bText := " " + badge + " "
		c.DrawTextRight(x1-1, r.Y, bText, Style{Fg: th.TextDim, Bg: bg})
	}

	return r.Inner()
}

// DrawDivider draws a subtle horizontal hairline separator inside a panel.
func DrawDivider(c *Canvas, x, y, w int, th theme.Theme, bg theme.RGB) {
	st := Style{Fg: th.Grid, Bg: bg}
	for i := 0; i < w; i++ {
		c.SetCell(x+i, y, '─', st)
	}
}

var fracBlocks = []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉', '█'}

// DrawBar draws a smooth 8-subpixel horizontal progress bar with gradient fill.
func DrawBar(c *Canvas, x, y, w int, ratio float64, startCol, endCol, trackCol, bg theme.RGB) {
	if w <= 0 {
		return
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filledExact := ratio * float64(w)
	fullCells := int(math.Floor(filledExact))
	rem := int(math.Round((filledExact - float64(fullCells)) * 8))

	for i := 0; i < w; i++ {
		t := 0.0
		if w > 1 {
			t = float64(i) / float64(w-1)
		}
		col := theme.Lerp(startCol, endCol, t)
		if i < fullCells {
			c.SetCell(x+i, y, '█', Style{Fg: col, Bg: bg})
		} else if i == fullCells && rem > 0 && rem <= 8 {
			c.SetCell(x+i, y, fracBlocks[rem], Style{Fg: col, Bg: bg})
		} else {
			c.SetCell(x+i, y, '┄', Style{Fg: trackCol, Bg: bg})
		}
	}
}

var sparkRunes = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// DrawSparkline renders a compact single-row sparkline from the tail of data.
func DrawSparkline(c *Canvas, x, y, w int, data []float64, minV, maxV float64, fg, bg theme.RGB) {
	if w <= 0 || len(data) == 0 {
		return
	}
	span := maxV - minV
	if span <= 1e-9 {
		span = 1
	}
	start := len(data) - w
	if start < 0 {
		start = 0
	}
	slice := data[start:]
	offset := w - len(slice)
	for i := 0; i < offset; i++ {
		c.SetCell(x+i, y, '·', Style{Fg: bg, Bg: bg})
	}
	for i, v := range slice {
		norm := (v - minV) / span
		if norm < 0 {
			norm = 0
		}
		if norm > 1 {
			norm = 1
		}
		idx := int(math.Round(norm * float64(len(sparkRunes)-1)))
		c.SetCell(x+offset+i, y, sparkRunes[idx], Style{Fg: fg, Bg: bg})
	}
}

// Braille dot bit mapping for a 2x4 sub-pixel cell:
// (0,0)=0x01  (1,0)=0x08
// (0,1)=0x02  (1,1)=0x10
// (0,2)=0x04  (1,2)=0x20
// (0,3)=0x40  (1,3)=0x80
var brailleBit = [4][2]uint8{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

// DrawBrailleChart renders up to two high-resolution (2x4 sub-pixel) continuous waveforms.
func DrawBrailleChart(
	c *Canvas,
	r Rect,
	s1, s2 []float64,
	minV, maxV float64,
	col1, col2, gridCol, bg theme.RGB,
	subtleFill bool,
) {
	if r.W < 2 || r.H < 1 {
		return
	}
	pxW := r.W * 2
	pxH := r.H * 4
	span := maxV - minV
	if span <= 1e-9 {
		span = 1
	}

	// Draw subtle horizontal baseline guide lines at 25%, 50%, 75%
	for _, frac := range []float64{0.25, 0.5, 0.75} {
		gy := r.Y + int(math.Round(frac*float64(r.H-1)))
		for x := r.X; x < r.X+r.W; x++ {
			c.SetCell(x, gy, '·', Style{Fg: gridCol, Bg: bg})
		}
	}

	grid1 := make([]uint8, r.W*r.H)
	grid2 := make([]uint8, r.W*r.H)

	plotPixel := func(grid []uint8, px, py int) {
		if px < 0 || px >= pxW || py < 0 || py >= pxH {
			return
		}
		cx := px / 2
		cy := py / 4
		grid[cy*r.W+cx] |= brailleBit[py%4][px%2]
	}

	plotSeries := func(grid []uint8, data []float64, fill bool) {
		if len(data) == 0 {
			return
		}
		sampleAt := func(px int) float64 {
			if len(data) == 1 {
				return data[0]
			}
			pos := float64(px) * float64(len(data)-1) / float64(maxInt(1, pxW-1))
			i0 := int(math.Floor(pos))
			i1 := minInt(len(data)-1, i0+1)
			f := pos - float64(i0)
			return data[i0]*(1-f) + data[i1]*f
		}

		prevY := -1
		for px := 0; px < pxW; px++ {
			v := sampleAt(px)
			norm := (v - minV) / span
			if norm < 0 {
				norm = 0
			}
			if norm > 1 {
				norm = 1
			}
			py := pxH - 1 - int(math.Round(norm*float64(pxH-1)))

			if prevY >= 0 {
				y0, y1 := prevY, py
				if y0 > y1 {
					y0, y1 = y1, y0
				}
				for yy := y0; yy <= y1; yy++ {
					plotPixel(grid, px, yy)
				}
			} else {
				plotPixel(grid, px, py)
			}
			prevY = py

			if fill && px%2 == 0 {
				for yy := py + 2; yy < pxH; yy += 3 {
					plotPixel(grid, px, yy)
				}
			}
		}
	}

	plotSeries(grid2, s2, false)
	plotSeries(grid1, s1, subtleFill)

	for cy := 0; cy < r.H; cy++ {
		for cx := 0; cx < r.W; cx++ {
			m1 := grid1[cy*r.W+cx]
			m2 := grid2[cy*r.W+cx]
			if m1 == 0 && m2 == 0 {
				continue
			}
			combined := m1 | m2
			fg := col1
			if m1 == 0 {
				fg = col2
			} else if m2 != 0 {
				fg = theme.Lerp(col1, col2, 0.35)
			}
			c.SetCell(r.X+cx, r.Y+cy, rune(0x2800)+rune(combined), Style{Fg: fg, Bg: bg})
		}
	}
}

// Truncate clips s to maxLen runes, appending an ellipsis if shortened.
func Truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen == 1 {
		return "…"
	}
	return string(runes[:maxLen-1]) + "…"
}

// PadRight pads or truncates s to exact width w.
func PadRight(s string, w int) string {
	if w <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) >= w {
		return string(runes[:w])
	}
	out := make([]rune, w)
	copy(out, runes)
	for i := len(runes); i < w; i++ {
		out[i] = ' '
	}
	return string(out)
}
