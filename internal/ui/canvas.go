package ui

import (
	"bytes"
	"io"
	"strconv"

	"phantom/internal/theme"
)

// Style controls the foreground, background, and font attributes of a cell.
type Style struct {
	Fg   theme.RGB
	Bg   theme.RGB
	Bold bool
	Dim  bool
}

// Cell is one terminal character cell.
type Cell struct {
	Ch    rune
	Style Style
}

// Canvas is a double-buffered cell grid with diff-based ANSI TrueColor flushing.
type Canvas struct {
	W, H       int
	back       []Cell
	front      []Cell
	fullRedraw bool
	buf        bytes.Buffer
}

// NewCanvas allocates a new double-buffered canvas of size w x h.
func NewCanvas(w, h int) *Canvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	c := &Canvas{
		W:          w,
		H:          h,
		back:       make([]Cell, w*h),
		front:      make([]Cell, w*h),
		fullRedraw: true,
	}
	c.buf.Grow(w * h * 8)
	return c
}

// Resize reallocates buffers when terminal dimensions change.
func (c *Canvas) Resize(w, h int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if w == c.W && h == c.H {
		return
	}
	c.W = w
	c.H = h
	c.back = make([]Cell, w*h)
	c.front = make([]Cell, w*h)
	c.fullRedraw = true
}

// Invalidate forces the next flush to emit every cell.
func (c *Canvas) Invalidate() {
	c.fullRedraw = true
}

// Clear fills the entire back buffer with spaces using the given background color.
func (c *Canvas) Clear(bg theme.RGB) {
	blank := Cell{
		Ch:    ' ',
		Style: Style{Fg: bg, Bg: bg},
	}
	for i := range c.back {
		c.back[i] = blank
	}
}

// SetCell writes a single rune with styling if within bounds.
func (c *Canvas) SetCell(x, y int, ch rune, st Style) {
	if x < 0 || x >= c.W || y < 0 || y >= c.H {
		return
	}
	if ch == 0 {
		ch = ' '
	}
	c.back[y*c.W+x] = Cell{Ch: ch, Style: st}
}

// FillRect fills a rectangular region with a character and style.
func (c *Canvas) FillRect(r Rect, ch rune, st Style) {
	x0 := maxInt(0, r.X)
	y0 := maxInt(0, r.Y)
	x1 := minInt(c.W, r.X+r.W)
	y1 := minInt(c.H, r.Y+r.H)
	cell := Cell{Ch: ch, Style: st}
	for y := y0; y < y1; y++ {
		row := y * c.W
		for x := x0; x < x1; x++ {
			c.back[row+x] = cell
		}
	}
}

// DrawText draws a single-line string clipped to maxW (or canvas width if maxW <= 0).
func (c *Canvas) DrawText(x, y, maxW int, text string, st Style) {
	if y < 0 || y >= c.H {
		return
	}
	limit := c.W
	if maxW > 0 && x+maxW < limit {
		limit = x + maxW
	}
	col := x
	for _, ch := range text {
		if col >= limit {
			break
		}
		if col >= 0 {
			c.back[y*c.W+col] = Cell{Ch: ch, Style: st}
		}
		col++
	}
}

// DrawTextRight draws text right-aligned ending at xRight (exclusive).
func (c *Canvas) DrawTextRight(xRight, y int, text string, st Style) {
	runes := []rune(text)
	start := xRight - len(runes)
	c.DrawText(start, y, len(runes), text, st)
}

// DiffFlush writes only changed cells to w inside a DEC 2026 synchronized output frame.
func (c *Canvas) DiffFlush(w io.Writer) error {
	c.buf.Reset()
	// Begin synchronized update (eliminates tearing in supported modern terminals)
	c.buf.WriteString("\x1b[?2026h")

	curX, curY := -1, -1
	var curStyle Style
	hasStyle := false

	for y := 0; y < c.H; y++ {
		row := y * c.W
		for x := 0; x < c.W; x++ {
			idx := row + x
			cell := c.back[idx]
			if !c.fullRedraw && cell == c.front[idx] {
				continue
			}
			c.front[idx] = cell

			if x != curX || y != curY {
				c.writeMove(x+1, y+1)
				curX = x
				curY = y
			}
			if !hasStyle || cell.Style != curStyle {
				c.writeStyle(cell.Style)
				curStyle = cell.Style
				hasStyle = true
			}
			c.buf.WriteRune(cell.Ch)
			curX++
		}
	}

	c.buf.WriteString("\x1b[?2026l")
	c.fullRedraw = false

	_, err := w.Write(c.buf.Bytes())
	return err
}

func (c *Canvas) writeMove(col, row int) {
	c.buf.WriteString("\x1b[")
	c.buf.WriteString(strconv.Itoa(row))
	c.buf.WriteByte(';')
	c.buf.WriteString(strconv.Itoa(col))
	c.buf.WriteByte('H')
}

func (c *Canvas) writeStyle(st Style) {
	c.buf.WriteString("\x1b[0")
	if st.Bold {
		c.buf.WriteString(";1")
	}
	if st.Dim {
		c.buf.WriteString(";2")
	}
	c.buf.WriteString(";38;2;")
	c.buf.WriteString(strconv.Itoa(int(st.Fg.R)))
	c.buf.WriteByte(';')
	c.buf.WriteString(strconv.Itoa(int(st.Fg.G)))
	c.buf.WriteByte(';')
	c.buf.WriteString(strconv.Itoa(int(st.Fg.B)))
	c.buf.WriteString(";48;2;")
	c.buf.WriteString(strconv.Itoa(int(st.Bg.R)))
	c.buf.WriteByte(';')
	c.buf.WriteString(strconv.Itoa(int(st.Bg.G)))
	c.buf.WriteByte(';')
	c.buf.WriteString(strconv.Itoa(int(st.Bg.B)))
	c.buf.WriteByte('m')
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
