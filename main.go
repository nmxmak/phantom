package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"phantom/internal/config"
	"phantom/internal/menu"
	"phantom/internal/modes"
	"phantom/internal/sysinfo"
	"phantom/internal/term"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

type appState int

const (
	stateMenu appState = iota
	stateRunning
)

type footerMode int

const (
	footerHints footerMode = iota
	footerTmux
	footerHidden
)

func footerModeFromString(s string) footerMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case config.FooterTmux:
		return footerTmux
	case config.FooterHidden:
		return footerHidden
	default:
		return footerHints
	}
}

func (f footerMode) String() string {
	switch f {
	case footerTmux:
		return config.FooterTmux
	case footerHidden:
		return config.FooterHidden
	default:
		return config.FooterHints
	}
}

type paceLevel struct {
	ID    string
	Label string
	Mult  float64
}

var paceLevels = []paceLevel{
	{ID: "calm", Label: "CALM", Mult: 0.55},
	{ID: "normal", Label: "NORMAL", Mult: 1.00},
	{ID: "crunch", Label: "CRUNCH", Mult: 1.80},
}

func paceIndexByID(id string) int {
	needle := strings.ToLower(strings.TrimSpace(id))
	for i, p := range paceLevels {
		if p.ID == needle {
			return i
		}
	}
	return 1
}

type appController struct {
	state       appState
	allModes    []modes.Mode
	mainMenu    *menu.Menu
	activeIdx   int
	themeIdx    int
	paceIdx     int
	paused      bool
	footer      footerMode
	liveEnabled bool
	modeStart   time.Time
	cfg         config.Config
	cfgPath     string
	sampler     *sysinfo.Sampler
}

func newAppController(cfg config.Config, cfgPath string, rng *rand.Rand) *appController {
	cfg.Normalize()
	all := modes.AllModesWithIntervals(float64(cfg.AutopilotSeconds), float64(cfg.ShiftMinutes)*60.0)
	for _, m := range all {
		m.Init(rng)
	}
	app := &appController{
		state:       stateMenu,
		allModes:    all,
		mainMenu:    menu.New(all),
		activeIdx:   0,
		themeIdx:    theme.IndexByID(cfg.Theme),
		paceIdx:     paceIndexByID(cfg.Pace),
		paused:      false,
		footer:      footerModeFromString(cfg.Footer),
		liveEnabled: cfg.Live,
		modeStart:   time.Now(),
		cfg:         cfg,
		cfgPath:     cfgPath,
		sampler:     sysinfo.NewSampler(),
	}
	app.syncLiveTelemetry(true)
	return app
}

func (a *appController) persistConfig() {
	if strings.TrimSpace(a.cfgPath) == "" {
		return
	}
	a.cfg.Theme = theme.All[a.themeIdx].ID
	a.cfg.Live = a.liveEnabled
	a.cfg.Footer = a.footer.String()
	a.cfg.Pace = paceLevels[a.paceIdx].ID
	_ = config.Save(a.cfgPath, a.cfg)
}

func (a *appController) syncLiveTelemetry(force bool) {
	if a.sampler == nil {
		return
	}
	snap := a.sampler.Poll(force)
	for _, m := range a.allModes {
		if la, ok := m.(modes.LiveAware); ok {
			la.SetLiveTelemetry(snap, a.liveEnabled)
		}
	}
}

func (a *appController) launchMode(idx int) {
	if idx < 0 || idx >= len(a.allModes) {
		return
	}
	a.activeIdx = idx
	a.mainMenu.Selected = idx
	a.paused = false
	a.modeStart = time.Now()
	if cc, ok := a.allModes[idx].(modes.CycleController); ok {
		cc.ResetCycle()
	}
	if im, ok := a.allModes[idx].(modes.Interactive); ok {
		im.CloseInspector()
	}
	a.state = stateRunning
}

// handleKey processes one decoded KeyEvent and returns (shouldQuit, needsInvalidate).
func (a *appController) handleKey(ev term.KeyEvent) (bool, bool) {
	if ev.Type == term.KeyCtrlC {
		return true, false
	}

	if a.state == stateMenu {
		switch ev.Type {
		case term.KeyEsc:
			return true, false
		case term.KeyUp:
			a.mainMenu.Move(-1)
		case term.KeyDown:
			a.mainMenu.Move(1)
		case term.KeyEnter, term.KeySpace:
			a.launchMode(a.mainMenu.Selected)
			return false, true
		case term.KeyRune:
			switch ev.Rune {
			case 'q', 'Q':
				return true, false
			case 'k', 'K':
				a.mainMenu.Move(-1)
			case 'j', 'J':
				a.mainMenu.Move(1)
			case 't', 'T':
				a.themeIdx = (a.themeIdx + 1) % len(theme.All)
				a.persistConfig()
				return false, true
			case 'l', 'L':
				a.liveEnabled = !a.liveEnabled
				a.syncLiveTelemetry(true)
				a.persistConfig()
				return false, true
			case '1', '2', '3', '4', '5', '6', '7', '8', '9':
				a.launchMode(int(ev.Rune - '1'))
				return false, true
			}
		}
		return false, false
	}

	// Inside a running mode
	cur := a.allModes[a.activeIdx]
	switch ev.Type {
	case term.KeyEsc:
		// Strict priority: close Inspector modal first; return to Main Menu only when no modal is open.
		if im, ok := cur.(modes.Interactive); ok && im.InspectorOpen() {
			im.CloseInspector()
			return false, true
		}
		a.state = stateMenu
		return false, true
	case term.KeyTab:
		if im, ok := cur.(modes.Interactive); ok {
			im.CycleFocus()
		}
	case term.KeyUp:
		if im, ok := cur.(modes.Interactive); ok {
			im.MoveSelection(-1)
		}
	case term.KeyDown:
		if im, ok := cur.(modes.Interactive); ok {
			im.MoveSelection(1)
		}
	case term.KeyEnter:
		if im, ok := cur.(modes.Interactive); ok {
			im.ToggleInspector()
			return false, true
		}
	case term.KeySpace:
		a.paused = !a.paused
	case term.KeyRune:
		switch ev.Rune {
		case 'k', 'K':
			if im, ok := cur.(modes.Interactive); ok {
				im.MoveSelection(-1)
			}
		case 'j', 'J':
			if im, ok := cur.(modes.Interactive); ok {
				im.MoveSelection(1)
			}
		case 't', 'T':
			a.themeIdx = (a.themeIdx + 1) % len(theme.All)
			a.persistConfig()
			return false, true
		case 'h', 'H':
			a.footer = (a.footer + 1) % 3
			a.persistConfig()
			return false, true
		case 'l', 'L':
			a.liveEnabled = !a.liveEnabled
			a.syncLiveTelemetry(true)
			a.persistConfig()
			return false, true
		case 'n', 'N':
			if cc, ok := cur.(modes.CycleController); ok {
				cc.SkipNext()
				return false, true
			}
			// In standalone modes (01-07), N cycles directly to the next standalone profile
			standaloneCount := 0
			for _, m := range a.allModes {
				if _, isCycle := m.(modes.CycleController); !isCycle {
					standaloneCount++
				}
			}
			if standaloneCount > 0 {
				a.launchMode((a.activeIdx + 1) % standaloneCount)
				return false, true
			}
		case '[':
			if a.paceIdx > 0 {
				a.paceIdx--
				a.persistConfig()
			}
		case ']':
			if a.paceIdx < len(paceLevels)-1 {
				a.paceIdx++
				a.persistConfig()
			}
		case '1', '2', '3', '4', '5', '6', '7', '8', '9':
			a.launchMode(int(ev.Rune - '1'))
			return false, false
		}
	}
	return false, false
}

func main() {
	themeFlag := flag.String("theme", "obsidian", "initial color theme: obsidian, matrix, frost, amber")
	liveFlag := flag.Bool("live", false, "blend real host /proc CPU/RAM/Load/Net telemetry")
	footerFlag := flag.String("footer", config.FooterHints, "bottom bar mode: hints, tmux, hidden")
	shiftMinsFlag := flag.Int("shift-mins", 10, "minutes per profile in Full-Shift mode (09)")
	configFlag := flag.String("config", "", "optional path to config.json (defaults to phantom directory)")
	flag.Parse()

	explicitFlags := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		explicitFlags[f.Name] = true
	})

	cfg, cfgPath, _ := config.Load(*configFlag)
	if explicitFlags["theme"] {
		cfg.Theme = *themeFlag
	}
	if explicitFlags["live"] {
		cfg.Live = *liveFlag
	}
	if explicitFlags["footer"] {
		cfg.Footer = *footerFlag
	}
	if explicitFlags["shift-mins"] {
		cfg.ShiftMinutes = *shiftMinsFlag
	}
	cfg.Normalize()

	stdinFD := int(os.Stdin.Fd())
	stdoutFD := int(os.Stdout.Fd())

	rawState, err := term.EnableRaw(stdinFD)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phantom: interactive TTY required (%v)\n", err)
		os.Exit(1)
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	app := newAppController(cfg, cfgPath, rng)

	cleanup := func() {
		term.ExitAltScreen(os.Stdout)
		_ = rawState.Restore()
		app.persistConfig()
	}
	defer cleanup()
	defer func() {
		if r := recover(); r != nil {
			term.ExitAltScreen(os.Stdout)
			_ = rawState.Restore()
			fmt.Fprintf(os.Stderr, "phantom: fatal error: %v\n", r)
			os.Exit(1)
		}
	}()

	term.EnterAltScreen(os.Stdout)

	w, h := term.Size(stdoutFD)
	canvas := ui.NewCanvas(w, h)

	keys := term.StartInputReader(os.Stdin)

	sigWinch := make(chan os.Signal, 2)
	signal.Notify(sigWinch, syscall.SIGWINCH)
	sigTerm := make(chan os.Signal, 2)
	signal.Notify(sigTerm, syscall.SIGINT, syscall.SIGTERM)

	const frameInterval = 50 * time.Millisecond // 20 FPS
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()

	renderFrame := func() {
		th := theme.All[app.themeIdx]
		snap := app.sampler.Snapshot()
		if app.state == stateMenu {
			app.mainMenu.Render(canvas, th, app.liveEnabled, snap)
		} else {
			renderRunning(canvas, app.allModes[app.activeIdx], th, paceLevels[app.paceIdx], app.paused, app.footer, app.liveEnabled, snap, time.Since(app.modeStart))
		}
		_ = canvas.DiffFlush(os.Stdout)
	}

	renderFrame()

	handleEvent := func(ev term.KeyEvent) bool {
		quit, _ := app.handleKey(ev)
		return quit
	}

	for {
		// Always prioritize pending keyboard events ahead of animation ticks
		select {
		case <-sigTerm:
			return
		case ev, ok := <-keys:
			if !ok {
				return
			}
			if handleEvent(ev) {
				return
			}
			// Drain any burst keys before flushing a single crisp frame
		drainLoop:
			for {
				select {
				case ev2, ok2 := <-keys:
					if !ok2 || handleEvent(ev2) {
						return
					}
				default:
					break drainLoop
				}
			}
			renderFrame()
			continue
		default:
		}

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
			if handleEvent(ev) {
				return
			}
			renderFrame()

		case <-ticker.C:
			dt := frameInterval.Seconds()
			app.syncLiveTelemetry(false)
			if app.state == stateMenu {
				app.mainMenu.Update(dt)
			} else if !app.paused {
				app.allModes[app.activeIdx].Update(dt, paceLevels[app.paceIdx].Mult)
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
	footer footerMode,
	liveEnabled bool,
	snap sysinfo.Snapshot,
	uptime time.Duration,
) {
	c.Clear(th.Bg)
	meta := mode.Meta()

	// Top 1-row sleek status bar
	c.FillRect(ui.Rect{X: 0, Y: 0, W: c.W, H: 1}, ' ', ui.Style{Fg: th.Text, Bg: th.SurfaceHi})
	c.DrawText(1, 0, 12, "◆ PHANTOM", ui.Style{Fg: th.Accent, Bg: th.SurfaceHi, Bold: true})
	topLabel := fmt.Sprintf("│ %s %s", meta.Index, meta.Code)
	if cc, ok := mode.(modes.CycleController); ok {
		if inner := cc.ActiveMode(); inner != nil && inner != mode {
			im := inner.Meta()
			topLabel = fmt.Sprintf("│ %s›%s %s", meta.Index, im.Index, im.Code)
		}
	}
	c.DrawText(12, 0, 24, topLabel, ui.Style{Fg: th.Text, Bg: th.SurfaceHi, Bold: true})

	stateDot := "● LIVE"
	stateCol := th.Good
	if paused {
		stateDot = "◌ PAUSED"
		stateCol = th.Warn
	} else if liveEnabled && snap.Available {
		stateDot = "● LIVE·HOST"
		stateCol = th.Accent
	}
	if c.W > 58 {
		c.DrawText(37, 0, 13, stateDot, ui.Style{Fg: stateCol, Bg: th.SurfaceHi, Bold: true})
	}

	secs := int(uptime.Seconds())
	upStr := fmt.Sprintf("%02d:%02d:%02d", secs/3600, (secs%3600)/60, secs%60)

	var rightInfo string
	if liveEnabled && snap.Available && c.W >= 108 {
		rightInfo = fmt.Sprintf("CPU %4.1f%% · MEM %4.1f/%4.1fG · LD %.2f │ %s │ UP %s │ %s",
			snap.CPUPct, snap.MemUsedGiB, snap.MemTotGiB, snap.Load1, pace.Label, upStr, time.Now().Format("15:04:05"))
	} else if c.W >= 86 {
		rightInfo = fmt.Sprintf("PACE %s │ %s │ UP %s │ %s", pace.Label, th.Name, upStr, time.Now().Format("15:04:05"))
	} else {
		rightInfo = fmt.Sprintf("%s │ %s", upStr, time.Now().Format("15:04:05"))
	}
	c.DrawTextRight(c.W-1, 0, rightInfo, ui.Style{Fg: th.TextDim, Bg: th.SurfaceHi})

	footH := 1
	if footer == footerHidden {
		footH = 0
	}

	modeArea := ui.Rect{
		X: 0,
		Y: 1,
		W: c.W,
		H: c.H - 1 - footH,
	}
	mode.Render(c, modeArea, th)

	if c.H <= 2 || footer == footerHidden {
		return
	}

	fy := c.H - 1
	switch footer {
	case footerHints:
		c.FillRect(ui.Rect{X: 0, Y: fy, W: c.W, H: 1}, ' ', ui.Style{Fg: th.Muted, Bg: th.Bg})
		hint := "ESC back · N next · TAB pane · ↑/↓ row · ENTER inspect · L live · H bar · T theme"
		c.DrawText(1, fy, c.W-16, ui.Truncate(hint, c.W-16), ui.Style{Fg: th.Muted, Bg: th.Bg})
		c.DrawTextRight(c.W-1, fy, meta.Domain, ui.Style{Fg: th.Muted, Bg: th.Bg})

	case footerTmux:
		renderTmuxFooter(c, fy, mode, th, snap)
	}
}

func renderTmuxFooter(c *ui.Canvas, fy int, mode modes.Mode, th theme.Theme, snap sysinfo.Snapshot) {
	// Authentic understated tmux status line
	bg := th.SurfaceHi
	c.FillRect(ui.Rect{X: 0, Y: fy, W: c.W, H: 1}, ' ', ui.Style{Fg: th.TextDim, Bg: bg})

	activeMeta := mode.Meta()
	if cc, ok := mode.(modes.CycleController); ok {
		if inner := cc.ActiveMode(); inner != nil {
			activeMeta = inner.Meta()
		}
	}

	windows := []struct {
		idx string
		win string
	}{
		{"01", "k9s"},
		{"02", "ebpf"},
		{"03", "llvm"},
		{"04", "pwndbg"},
		{"05", "aeron"},
		{"06", "fsdp"},
		{"07", "rocksdb"},
	}

	x := 0
	session := " [prod] "
	c.DrawText(x, fy, len(session), session, ui.Style{Fg: th.Bg, Bg: th.Accent, Bold: true})
	x += len(session) + 1

	for i, w := range windows {
		isActive := activeMeta.Index == w.idx
		suffix := " "
		if isActive {
			suffix = "*"
		} else if i == 1 && activeMeta.Index == "01" {
			suffix = "-"
		} else if i == 0 && activeMeta.Index != "01" {
			suffix = "-"
		}
		seg := fmt.Sprintf("%d:%s%s ", i, w.win, suffix)
		if x+len(seg) >= c.W-26 {
			break
		}
		st := ui.Style{Fg: th.TextDim, Bg: bg}
		if isActive {
			st = ui.Style{Fg: th.Accent, Bg: bg, Bold: true}
		}
		c.DrawText(x, fy, len(seg), seg, st)
		x += len(seg)
	}

	host := snap.Hostname
	if host == "" {
		host = "prod-ap-01"
	}
	host = ui.Truncate(host, 18)
	now := time.Now()
	right := fmt.Sprintf("\"%s\" %s %s ", host, now.Format("15:04"), now.Format("02-Jan-06"))
	if snap.Available && c.W >= 100 {
		right = fmt.Sprintf("ld %.2f │ \"%s\" %s ", snap.Load1, host, now.Format("15:04"))
	}
	c.DrawTextRight(c.W-1, fy, right, ui.Style{Fg: th.TextDim, Bg: bg})
}
