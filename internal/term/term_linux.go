package term

import (
	"fmt"
	"io"
	"syscall"
	"unsafe"
)

// RawState stores the original terminal attributes so they can always be restored.
type RawState struct {
	fd      int
	termios syscall.Termios
	active  bool
}

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

// EnableRaw puts the given file descriptor (typically stdin) into raw mode.
func EnableRaw(fd int) (*RawState, error) {
	var orig syscall.Termios
	if _, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&orig)),
	); errno != 0 {
		return nil, errno
	}

	raw := orig
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0

	if _, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&raw)),
	); errno != 0 {
		return nil, errno
	}

	return &RawState{
		fd:      fd,
		termios: orig,
		active:  true,
	}, nil
}

// Restore returns the terminal to its original settings.
func (s *RawState) Restore() error {
	if s == nil || !s.active {
		return nil
	}
	s.active = false
	if _, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(s.fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&s.termios)),
	); errno != 0 {
		return errno
	}
	return nil
}

// Size returns the current terminal dimensions (cols, rows).
func Size(fd int) (int, int) {
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 || ws.Col == 0 || ws.Row == 0 {
		return 120, 36
	}
	return int(ws.Col), int(ws.Row)
}

// EnterAltScreen switches to the alternate screen buffer and hides the cursor.
func EnterAltScreen(w io.Writer) {
	_, _ = fmt.Fprint(w, "\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H")
}

// ExitAltScreen resets attributes, shows the cursor, and leaves the alternate screen buffer.
func ExitAltScreen(w io.Writer) {
	_, _ = fmt.Fprint(w, "\x1b[0m\x1b[?25h\x1b[?1049l")
}
