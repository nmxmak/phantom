//go:build darwin

package term

import (
	"syscall"
	"unsafe"
)

// RawState stores the original macOS terminal attributes so they can always be restored.
type RawState struct {
	fd      int
	termios syscall.Termios
	active  bool
}

// EnableRaw puts the given file descriptor (typically stdin) into raw mode on macOS.
func EnableRaw(fd int) (*RawState, error) {
	var orig syscall.Termios
	if _, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TIOCGETA),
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
		uintptr(syscall.TIOCSETA),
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

// Restore returns the terminal to its original settings on macOS.
func (s *RawState) Restore() error {
	if s == nil || !s.active {
		return nil
	}
	s.active = false
	if _, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(s.fd),
		uintptr(syscall.TIOCSETA),
		uintptr(unsafe.Pointer(&s.termios)),
	); errno != 0 {
		return errno
	}
	return nil
}

// Size returns the current terminal dimensions (cols, rows) on macOS.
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
