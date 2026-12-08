package main

import (
	"bytes"
	"io"
	"math/rand"
	"path/filepath"
	"testing"
	"time"

	"phantom/internal/config"
	"phantom/internal/menu"
	"phantom/internal/modes"
	"phantom/internal/sysinfo"
	"phantom/internal/term"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

func TestInputReaderEscVsArrows(t *testing.T) {
	pr, pw := io.Pipe()
	defer pr.Close()

	evCh := term.StartInputReader(pr)

	// 1. Arrow Up sequence (\x1b[A)
	_, _ = pw.Write([]byte{0x1b, '[', 'A'})
	select {
	case ev := <-evCh:
		if ev.Type != term.KeyUp {
			t.Fatalf("expected KeyUp, got %v", ev.Type)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timeout waiting for KeyUp")
	}

	// 2. Lone ESC byte should resolve promptly as KeyEsc
	start := time.Now()
	_, _ = pw.Write([]byte{0x1b})
	select {
	case ev := <-evCh:
		if ev.Type != term.KeyEsc {
			t.Fatalf("expected KeyEsc, got %v", ev.Type)
		}
		if elapsed := time.Since(start); elapsed > 150*time.Millisecond {
			t.Fatalf("ESC took too long: %v", elapsed)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timeout waiting for KeyEsc")
	}

	// 3. Regular rune + Tab + Enter
	_, _ = pw.Write([]byte{'t', '\t', '\r'})
	ev1 := <-evCh
	ev2 := <-evCh
	ev3 := <-evCh
	if ev1.Type != term.KeyRune || ev1.Rune != 't' {
		t.Fatalf("expected rune 't', got %+v", ev1)
	}
	if ev2.Type != term.KeyTab {
		t.Fatalf("expected KeyTab, got %+v", ev2)
	}
	if ev3.Type != term.KeyEnter {
		t.Fatalf("expected KeyEnter, got %+v", ev3)
	}

	// 4. Double-tap ESC must emit two KeyEsc events
	_, _ = pw.Write([]byte{0x1b, 0x1b})
	e1 := <-evCh
	e2 := <-evCh
	if e1.Type != term.KeyEsc || e2.Type != term.KeyEsc {
		t.Fatalf("expected two KeyEsc events on double-ESC, got %+v, %+v", e1, e2)
	}
	_ = pw.Close()
}

func TestCanvasAndWidgetsBounds(t *testing.T) {
	sizes := [][2]int{{40, 14}, {80, 24}, {120, 34}, {220, 62}}
	th := theme.All[0]
	var out bytes.Buffer

	for _, sz := range sizes {
		c := ui.NewCanvas(sz[0], sz[1])
		c.Clear(th.Bg)
		in := ui.DrawBox(c, ui.Rect{X: 0, Y: 0, W: sz[0], H: sz[1]}, "TEST", "OK", th, true)
		ui.DrawBar(c, in.X, in.Y, in.W, 0.67, th.AccentDim, th.Accent, th.Grid, th.Surface)
		ui.DrawSparkline(c, in.X, in.Y+1, in.W, []float64{10, 30, 80, 45, 90, 20}, 0, 100, th.Accent, th.Surface)
		ui.DrawModal(c, ui.Rect{X: 0, Y: 0, W: sz[0], H: sz[1]}, "INSPECTOR", "TEST", "Subtitle", []ui.ModalLine{
			{Key: "SECTION", Tone: ui.ToneSection},
			{Key: "key_a", Value: "value_a", Tone: ui.ToneAccent},
			{Key: "key_b", Value: "value_b", Tone: ui.ToneGood},
		}, th)

		out.Reset()
		if err := c.DiffFlush(&out); err != nil {
			t.Fatalf("DiffFlush failed for %v: %v", sz, err)
		}
		if out.Len() == 0 {
			t.Fatalf("expected non-empty ANSI frame for %v", sz)
		}
		// Second identical flush should emit only sync wrapper
		out.Reset()
		if err := c.DiffFlush(&out); err != nil {
			t.Fatalf("second DiffFlush failed: %v", err)
		}
		if out.String() != "\x1b[?2026h\x1b[?2026l" {
			t.Fatalf("expected empty diff on unchanged frame, got %d bytes", out.Len())
		}
	}
}

func TestAllModesAndMenuStress(t *testing.T) {
	if len(theme.All) != 4 {
		t.Fatalf("expected 4 themes including matrix, got %d", len(theme.All))
	}
	if idx := theme.IndexByID("matrix"); theme.All[idx].ID != "matrix" {
		t.Fatalf("expected matrix theme lookup to succeed, got %s", theme.All[idx].ID)
	}
	rng := rand.New(rand.NewSource(42))
	all := modes.AllModes()
	if len(all) != 9 {
		t.Fatalf("expected 9 modes, got %d", len(all))
	}
	wantCodes := []string{
		"SYS // CLUSTER",
		"NET // RECON",
		"DEV // BUILD",
		"SEC // AUDIT",
		"OPS // STREAM",
		"AI // TRAINING",
		"DB // STORAGE",
		"AUTO // OPS",
		"AUTO // SHIFT",
	}
	for i, m := range all {
		m.Init(rng)
		if m.Meta().Code != wantCodes[i] {
			t.Fatalf("mode %d code mismatch: got %q, want %q", i, m.Meta().Code, wantCodes[i])
		}
	}

	mn := menu.New(all)
	mockSnap := sysinfo.Snapshot{
		Available:  true,
		Hostname:   "prod-ap-01",
		CPUCores:   16,
		CPUPct:     38.4,
		MemUsedGiB: 22.4,
		MemTotGiB:  64.0,
		MemPct:     35.0,
		Load1:      1.82,
		Load5:      1.64,
		Load15:     1.40,
		NetRxMBs:   18.4,
		NetTxMBs:   11.2,
	}

	sizes := [][2]int{{80, 24}, {120, 34}, {180, 52}}
	var out bytes.Buffer

	for _, sz := range sizes {
		c := ui.NewCanvas(sz[0], sz[1])
		for ti, th := range theme.All {
			for i := range all {
				mn.Selected = i
				mn.Update(0.05)
				mn.Render(c, th, i%2 == 0, mockSnap)
				out.Reset()
				if err := c.DiffFlush(&out); err != nil {
					t.Fatalf("menu flush err (theme %d): %v", ti, err)
				}
			}
			for _, m := range all {
				if la, ok := m.(modes.LiveAware); ok {
					la.SetLiveTelemetry(mockSnap, true)
				}
				im, hasInt := m.(modes.Interactive)
				for f := 0; f < 18; f++ {
					if hasInt && f == 5 {
						im.CycleFocus()
						im.MoveSelection(1)
						im.ToggleInspector()
					}
					if hasInt && f == 12 {
						im.CloseInspector()
					}
					m.Update(0.05, 1.5)
					ft := footerMode(f % 3)
					renderRunning(c, m, th, paceLevels[1], false, ft, f%2 == 0, mockSnap, time.Duration(f)*time.Second)
					out.Reset()
					if err := c.DiffFlush(&out); err != nil {
						t.Fatalf("mode %s flush err: %v", m.Meta().Code, err)
					}
				}
			}
		}
	}
}

func TestFullShiftEightyMinCycle(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	all := modes.AllModes()
	for _, m := range all {
		m.Init(rng)
	}
	shift := all[8]
	if shift.Meta().Index != "09" {
		t.Fatalf("expected profile 09, got %s", shift.Meta().Index)
	}
	cc, ok := shift.(modes.CycleController)
	if !ok {
		t.Fatal("profile 09 should implement CycleController")
	}

	// Verify exact 10-minute (600s) progression across 01..08 (80m total) and loop back to 01
	expected := []int{0, 1, 2, 3, 4, 5, 6, 7, 0}
	for step, want := range expected {
		if got := cc.ActiveIndex(); got != want {
			t.Fatalf("step %d: expected active index %d, got %d", step, want, got)
		}
		// Advance 599s: must still be on current profile regardless of pace multiplier
		shift.Update(599.0, 1.8)
		if got := cc.ActiveIndex(); got != want {
			t.Fatalf("step %d after 599s: prematurely switched to %d", step, got)
		}
		// Advance final 1.0s -> 600s total: should switch to next profile
		shift.Update(1.0, 1.8)
	}

	// Verify SkipNext and ResetCycle
	cc.ResetCycle()
	if cc.ActiveIndex() != 0 {
		t.Fatalf("ResetCycle failed, active=%d", cc.ActiveIndex())
	}
	cc.SkipNext()
	if cc.ActiveIndex() != 1 {
		t.Fatalf("SkipNext failed, active=%d", cc.ActiveIndex())
	}
}

func TestInspectorEscPriority(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	tmpCfg := filepath.Join(t.TempDir(), "config.json")
	app := newAppController(config.Default(), tmpCfg, rng)

	// Test direct modes (01..07) and rotation modes (08, 09)
	for idx := 0; idx < len(app.allModes); idx++ {
		app.launchMode(idx)
		if app.state != stateRunning {
			t.Fatalf("mode %d: expected stateRunning", idx)
		}

		// Tab + Down + Enter should open Inspector
		app.handleKey(term.KeyEvent{Type: term.KeyTab})
		app.handleKey(term.KeyEvent{Type: term.KeyDown})
		app.handleKey(term.KeyEvent{Type: term.KeyEnter})

		im, ok := app.allModes[idx].(modes.Interactive)
		if !ok || !im.InspectorOpen() {
			t.Fatalf("mode %d: expected Inspector to be open after Enter", idx)
		}

		// First ESC must close Inspector and keep user in stateRunning
		quit, _ := app.handleKey(term.KeyEvent{Type: term.KeyEsc})
		if quit {
			t.Fatalf("mode %d: first ESC should not quit app", idx)
		}
		if im.InspectorOpen() {
			t.Fatalf("mode %d: first ESC failed to close Inspector", idx)
		}
		if app.state != stateRunning {
			t.Fatalf("mode %d: first ESC returned to menu instead of staying in mode", idx)
		}

		// Second ESC must immediately return to Main Menu
		quit, _ = app.handleKey(term.KeyEvent{Type: term.KeyEsc})
		if quit {
			t.Fatalf("mode %d: second ESC should return to menu, not quit", idx)
		}
		if app.state != stateMenu {
			t.Fatalf("mode %d: second ESC failed to return to Main Menu", idx)
		}
	}
}

func TestFooterCycleAndConfigAutoSave(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	cfgPath := filepath.Join(t.TempDir(), "config.json")

	app := newAppController(config.Default(), cfgPath, rng)
	app.launchMode(0)

	// Toggle Theme (obsidian -> matrix), Live (false -> true), Footer (hints -> tmux)
	app.handleKey(term.KeyEvent{Type: term.KeyRune, Rune: 't'})
	app.handleKey(term.KeyEvent{Type: term.KeyRune, Rune: 'l'})
	app.handleKey(term.KeyEvent{Type: term.KeyRune, Rune: 'h'})

	if app.footer != footerTmux {
		t.Fatalf("expected footerTmux after 1st H, got %v", app.footer)
	}

	loaded, err := config.LoadFrom(cfgPath)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}
	if loaded.Theme != "matrix" || !loaded.Live || loaded.Footer != config.FooterTmux {
		t.Fatalf("unexpected persisted config: %+v", loaded)
	}

	// Cycle H -> hidden -> hints
	app.handleKey(term.KeyEvent{Type: term.KeyRune, Rune: 'h'})
	if app.footer != footerHidden {
		t.Fatalf("expected footerHidden after 2nd H, got %v", app.footer)
	}
	app.handleKey(term.KeyEvent{Type: term.KeyRune, Rune: 'h'})
	if app.footer != footerHints {
		t.Fatalf("expected footerHints after 3rd H, got %v", app.footer)
	}
}

func TestSysinfoParsers(t *testing.T) {
	tot, idle, ok := sysinfo.ParseProcStat("cpu  100 20 30 400 50 0 0 0 0 0\ncpu0 50 10 15 200 25 0 0 0 0 0\n")
	if !ok || tot != 600 || idle != 450 {
		t.Fatalf("ParseProcStat unexpected: tot=%d idle=%d ok=%v", tot, idle, ok)
	}

	used, totG, pct, ok := sysinfo.ParseProcMeminfo("MemTotal:       16777216 kB\nMemFree:         2097152 kB\nMemAvailable:    8388608 kB\n")
	if !ok || totG < 15.9 || totG > 16.1 || used < 7.9 || used > 8.1 || pct < 49.9 || pct > 50.1 {
		t.Fatalf("ParseProcMeminfo unexpected: used=%.2f tot=%.2f pct=%.2f ok=%v", used, totG, pct, ok)
	}

	l1, l5, l15, ok := sysinfo.ParseProcLoadavg("1.42 0.98 0.75 2/412 9812\n")
	if !ok || l1 != 1.42 || l5 != 0.98 || l15 != 0.75 {
		t.Fatalf("ParseProcLoadavg unexpected: %.2f %.2f %.2f ok=%v", l1, l5, l15, ok)
	}

	rx, tx, ok := sysinfo.ParseProcNetDev("Inter-| Receive\n face |bytes\n  lo: 999999 0 0 0 0 0 0 0 999999 0 0 0 0 0 0 0\n eth0: 1024 0 0 0 0 0 0 0 2048 0 0 0 0 0 0 0\n")
	if !ok || rx != 1024 || tx != 2048 {
		t.Fatalf("ParseProcNetDev unexpected: rx=%d tx=%d ok=%v", rx, tx, ok)
	}
}

func TestIncidentAutoHealLifecycle(t *testing.T) {
	rng := rand.New(rand.NewSource(123))
	var ic modes.IncidentCycle
	ic.Init(rng)
	if ic.Phase != modes.IncidentIdle {
		t.Fatalf("expected Idle initially, got %v", ic.Phase)
	}

	ic.TriggerNow(2)
	if ic.Phase != modes.IncidentDetect || ic.TargetIdx != 2 {
		t.Fatalf("expected Detect on target 2, got phase=%v target=%d", ic.Phase, ic.TargetIdx)
	}

	// Step through Detect -> Mitigate -> Recover -> Idle
	seenMitigate, seenRecover, seenIdle := false, false, false
	for i := 0; i < 40; i++ {
		ph, _ := ic.Step(1.0, rng, 6)
		switch ph {
		case modes.IncidentMitigate:
			seenMitigate = true
		case modes.IncidentRecover:
			seenRecover = true
		case modes.IncidentIdle:
			if seenRecover {
				seenIdle = true
			}
		}
	}
	if !seenMitigate || !seenRecover || !seenIdle {
		t.Fatalf("incomplete auto-heal cycle: mitigate=%v recover=%v idle=%v", seenMitigate, seenRecover, seenIdle)
	}
}

func TestStandaloneNextKeyCycle(t *testing.T) {
	rng := rand.New(rand.NewSource(55))
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	app := newAppController(config.Default(), cfgPath, rng)

	app.launchMode(0)
	for step := 1; step <= 7; step++ {
		app.handleKey(term.KeyEvent{Type: term.KeyRune, Rune: 'n'})
		want := step % 7
		if app.activeIdx != want {
			t.Fatalf("after %d N presses: got activeIdx=%d, want %d", step, app.activeIdx, want)
		}
		if app.state != stateRunning {
			t.Fatalf("expected stateRunning after N, got %v", app.state)
		}
	}
}
