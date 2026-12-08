package term

import (
	"fmt"
	"io"
)

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

// EnterAltScreen switches to the alternate screen buffer and hides the cursor.
func EnterAltScreen(w io.Writer) {
	_, _ = fmt.Fprint(w, "\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H")
}

// ExitAltScreen resets attributes, shows the cursor, and leaves the alternate screen buffer.
func ExitAltScreen(w io.Writer) {
	_, _ = fmt.Fprint(w, "\x1b[0m\x1b[?25h\x1b[?1049l")
}
