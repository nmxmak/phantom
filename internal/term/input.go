package term

import (
	"io"
	"time"
)

// KeyType identifies a normalized keyboard event.
type KeyType int

const (
	KeyNone KeyType = iota
	KeyRune
	KeyEsc
	KeyEnter
	KeySpace
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyTab
	KeyBackspace
	KeyCtrlC
)

// KeyEvent represents a decoded user key press.
type KeyEvent struct {
	Type KeyType
	Rune rune
}

// StartInputReader reads bytes from r and emits decoded KeyEvents on the returned channel.
// Escape sequences (arrow keys, etc.) are disambiguated from a lone ESC press using a
// short timeout so pressing ESC alone responds immediately (~25ms).
func StartInputReader(r io.Reader) <-chan KeyEvent {
	rawCh := make(chan byte, 64)
	evCh := make(chan KeyEvent, 32)

	go func() {
		defer close(rawCh)
		buf := make([]byte, 32)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				for i := 0; i < n; i++ {
					rawCh <- buf[i]
				}
			}
			if err != nil {
				return
			}
		}
	}()

	go func() {
		defer close(evCh)
		const escTimeout = 15 * time.Millisecond

		nextByteTimeout := func(d time.Duration) (byte, bool) {
			timer := time.NewTimer(d)
			defer timer.Stop()
			select {
			case b, ok := <-rawCh:
				return b, ok
			case <-timer.C:
				return 0, false
			}
		}

		emitByte := func(ch byte) {
			switch ch {
			case 0x03:
				evCh <- KeyEvent{Type: KeyCtrlC}
			case '\r', '\n':
				evCh <- KeyEvent{Type: KeyEnter}
			case ' ':
				evCh <- KeyEvent{Type: KeySpace, Rune: ' '}
			case '\t':
				evCh <- KeyEvent{Type: KeyTab}
			case 0x7f, 0x08:
				evCh <- KeyEvent{Type: KeyBackspace}
			default:
				if ch >= 0x20 && ch <= 0x7e {
					evCh <- KeyEvent{Type: KeyRune, Rune: rune(ch)}
				}
			}
		}

		for b := range rawCh {
			if b != 0x1b {
				emitByte(b)
				continue
			}

			// ESC or escape sequence
			b2, ok := nextByteTimeout(escTimeout)
			if !ok {
				evCh <- KeyEvent{Type: KeyEsc}
				continue
			}
			if b2 == '[' || b2 == 'O' {
				b3, ok3 := nextByteTimeout(escTimeout)
				if !ok3 {
					evCh <- KeyEvent{Type: KeyEsc}
					continue
				}
				switch b3 {
				case 'A':
					evCh <- KeyEvent{Type: KeyUp}
				case 'B':
					evCh <- KeyEvent{Type: KeyDown}
				case 'C':
					evCh <- KeyEvent{Type: KeyRight}
				case 'D':
					evCh <- KeyEvent{Type: KeyLeft}
				default:
					// Drain remaining bytes of extended CSI sequences (e.g., Home/End/PgUp)
					if b3 >= '0' && b3 <= '9' {
						for i := 0; i < 6; i++ {
							tail, okT := nextByteTimeout(5 * time.Millisecond)
							if !okT || (tail >= 0x40 && tail <= 0x7e) {
								break
							}
						}
					}
				}
			} else if b2 == 0x1b {
				// Double-tap ESC: emit both so modal close + menu return works immediately
				evCh <- KeyEvent{Type: KeyEsc}
				evCh <- KeyEvent{Type: KeyEsc}
			} else {
				// Lone ESC immediately followed by a regular key: don't swallow either
				evCh <- KeyEvent{Type: KeyEsc}
				emitByte(b2)
			}
		}
	}()

	return evCh
}
