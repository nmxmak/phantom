package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"phantom/internal/menu"
	"phantom/internal/modes"
	"phantom/internal/term"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

type appState int

const (
	stateMenu appState = iota
	stateRunning
)

type paceLevel struct {
	Label string
	Mult  float64
}

var paceLevels = []paceLevel{
	{Label: "CALM", Mult: 0.55},
	{Label: "NORMAL", Mult: 1.00},
	{Label: "CRUNCH", Mult: 1.80},
}

func main() {
	themeFlag := flag.String("theme", "obsidian", "initial color theme: obsidian, matrix, frost, amber")
	flag.Parse()

	stdinFD := int(os.Stdin.Fd())
	stdoutFD := int(os.Stdout.Fd())

	rawState, err := term.EnableRaw(stdinFD)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phantom: interactive TTY required (%v)\n", err)
		os.Exit(1)
	}

	cleanup := func() {
		term.ExitAltScreen(os.Stdout)
		_ = rawState.Restore()
	}
	defer cleanup()
	defer func() {
		if r := recover(); r != nil {
			cleanup()
			fmt.Fprintf(os.Stderr, "phantom: fatal error: %v\n", r)
			os.Exit(1)
		}
	}()

	term.EnterAltScreen(os.Stdout)

	w, h := term.Size(stdoutFD)
	canvas := ui.NewCanvas(w, h)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	allModes := modes.AllModes()
	for _, m := range allModes {
		m.Init(rng)
	}
	mainMenu := menu.New(allModes)

	state := stateMenu
	activeIdx := 0
	themeIdx := theme.IndexByID(*themeFlag)
	paceIdx := 1 // NORMAL
	paused := false
	stealthBar := false
	modeStart := time.Now()

	keys := term.StartInputReader(os.Stdin)

	sigWinch := make(chan os.Signal, 2)
	signal.Notify(sigWinch, syscall.SIGWINCH)
	sigTerm := make(chan os.Signal, 2)
	signal.Notify(sigTerm, syscall.SIGINT, syscall.SIGTERM)

	const frameInterval = 50 * time.Millisecond // 20 FPS
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()

	launchMode := func(idx int) {
		if idx < 0 || idx >= len(allModes) {
			return
		}
		activeIdx = idx
		mainMenu.Selected = idx
		paused = false
		modeStart = time.Now()
		if cc, ok := allModes[idx].(modes.CycleController); ok {
			cc.ResetCycle()
		}
		state = stateRunning
		canvas.Invalidate()
	}

	renderFrame := func() {
		th := theme.All[themeIdx]
		if state == stateMenu {
			mainMenu.Render(canvas, th)
		} else {
			renderRunning(canvas, allModes[activeIdx], th, paceLevels[paceIdx], paused, stealthBar, time.Since(modeStart))
		}
		_ = canvas.DiffFlush(os.Stdout)
	}

	renderFrame()

	for {
		select {
		case <-sigTerm:
			return

		case <-sigWinch:
			nw, nh := term.Size(stdoutFD)
			canvas.Resize(nw, nh)
			renderFrame()

		case ev, ok := <-keys:
			if !ok {
				return
			}
			if ev.Type == term.KeyCtrlC {
				return
			}

			if state == stateMenu {
				switch ev.Type {
				case term.KeyEsc:
					return
				case term.KeyUp:
					mainMenu.Move(-1)
				case term.KeyDown:
					mainMenu.Move(1)
				case term.KeyEnter, term.KeySpace:
					launchMode(mainMenu.Selected)
				case term.KeyRune:
					switch ev.Rune {
					case 'q', 'Q':
						return
					case 'k', 'K':
						mainMenu.Move(-1)
					case 'j', 'J':
						mainMenu.Move(1)
					case 't', 'T':
						themeIdx = (themeIdx + 1) % len(theme.All)
						canvas.Invalidate()
					case '1', '2', '3', '4', '5', '6', '7':
						launchMode(int(ev.Rune - '1'))
					}
				}
				renderFrame()
			} else {
				switch ev.Type {
				case term.KeyEsc:
					// Immediately return to Main Menu
					state = stateMenu
					canvas.Invalidate()
				case term.KeySpace:
					paused = !paused
				case term.KeyRune:
					switch ev.Rune {
					case 't', 'T':
						themeIdx = (themeIdx + 1) % len(theme.All)
						canvas.Invalidate()
					case 'h', 'H':
						stealthBar = !stealthBar
						canvas.Invalidate()
					case 'n', 'N':
						if cc, ok := allModes[activeIdx].(modes.CycleController); ok {
							cc.SkipNext()
							canvas.Invalidate()
						}
					case '[':
						if paceIdx > 0 {
							paceIdx--
						}
					case ']':
						if paceIdx < len(paceLevels)-1 {
							paceIdx++
						}
					}
				}
				renderFrame()
			}

		case <-ticker.C:
			dt := frameInterval.Seconds()
			if state == stateMenu {
				mainMenu.Update(dt)
			} else if !paused {
				allModes[activeIdx].Update(dt, paceLevels[paceIdx].Mult)
			}
			renderFrame()
		}
	}
}

func renderRunning(
	c *ui.Canvas,
	mode modes.Mode,
	th theme.Theme,
	pace paceLevel,
	paused bool,
	stealthBar bool,
	uptime time.Duration,
) {
	c.Clear(th.Bg)
	meta := mode.Meta()

	// Top 1-row sleek status bar
	c.FillRect(ui.Rect{X: 0, Y: 0, W: c.W, H: 1}, ' ', ui.Style{Fg: th.Text, Bg: th.SurfaceHi})
	c.DrawText(1, 0, 12, "◆ PHANTOM", ui.Style{Fg: th.Accent, Bg: th.SurfaceHi, Bold: true})
	c.DrawText(12, 0, 22, fmt.Sprintf("│ %s %s", meta.Index, meta.Code), ui.Style{Fg: th.Text, Bg: th.SurfaceHi, Bold: true})

	stateDot := "● LIVE"
	stateCol := th.Good
	if paused {
		stateDot = "◌ PAUSED"
		stateCol = th.Warn
	}
	if c.W > 54 {
		c.DrawText(36, 0, 10, stateDot, ui.Style{Fg: stateCol, Bg: th.SurfaceHi, Bold: true})
	}

	secs := int(uptime.Seconds())
	upStr := fmt.Sprintf("%02d:%02d:%02d", secs/3600, (secs%3600)/60, secs%60)
	rightInfo := fmt.Sprintf("PACE %s │ %s │ UP %s │ %s", pace.Label, th.Name, upStr, time.Now().Format("15:04:05"))
	if c.W < 86 {
		rightInfo = fmt.Sprintf("%s │ %s", upStr, time.Now().Format("15:04:05"))
	}
	c.DrawTextRight(c.W-1, 0, rightInfo, ui.Style{Fg: th.TextDim, Bg: th.SurfaceHi})

	footH := 1
	if stealthBar {
		footH = 0
	}

	modeArea := ui.Rect{
		X: 0,
		Y: 1,
		W: c.W,
		H: c.H - 1 - footH,
	}
	mode.Render(c, modeArea, th)

	if !stealthBar && c.H > 2 {
		fy := c.H - 1
		c.FillRect(ui.Rect{X: 0, Y: fy, W: c.W, H: 1}, ' ', ui.Style{Fg: th.Muted, Bg: th.Bg})
		hint := "ESC main menu · T theme · SPACE pause · [ / ] pace · H hide bar"
		if _, ok := mode.(modes.CycleController); ok {
			hint = "ESC main menu · N next · T theme · SPACE pause · [ / ] pace · H hide bar"
		}
		c.DrawText(1, fy, c.W-2, hint, ui.Style{Fg: th.Muted, Bg: th.Bg})
		c.DrawTextRight(c.W-1, fy, meta.Domain, ui.Style{Fg: th.Muted, Bg: th.Bg})
	}
}
