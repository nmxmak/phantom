package main

import (
	"bytes"
	"io"
	"math/rand"
	"testing"
	"time"

	"phantom/internal/menu"
	"phantom/internal/modes"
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

	// 3. Regular rune + Enter
	_, _ = pw.Write([]byte{'t', '\r'})
	ev1 := <-evCh
	ev2 := <-evCh
	if ev1.Type != term.KeyRune || ev1.Rune != 't' {
		t.Fatalf("expected rune 't', got %+v", ev1)
	}
	if ev2.Type != term.KeyEnter {
		t.Fatalf("expected KeyEnter, got %+v", ev2)
	}
	_ = pw.Close()
}

func TestCanvasAndWidgetsBounds(t *testing.T) {
	sizes := [][2]int{{40, 14}, {80, 24}, {120, 38}, {220, 62}}
	th := theme.All[0]
	var out bytes.Buffer

	for _, sz := range sizes {
		c := ui.NewCanvas(sz[0], sz[1])
		c.Clear(th.Bg)
		in := ui.DrawBox(c, ui.Rect{X: 0, Y: 0, W: sz[0], H: sz[1]}, "TEST", "OK", th, true)
		ui.DrawBar(c, in.X, in.Y, in.W, 0.67, th.AccentDim, th.Accent, th.Grid, th.Surface)
		ui.DrawBrailleChart(c, ui.Rect{X: in.X, Y: in.Y + 1, W: in.W, H: in.H - 2},
			[]float64{10, 30, 80, 45, 90, 20},
			[]float64{20, 50, 40, 70, 30, 60},
			0, 100, th.Accent, th.Accent2, th.Grid, th.Surface, true)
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
	if len(all) != 7 {
		t.Fatalf("expected 7 modes, got %d", len(all))
	}
	for _, m := range all {
		m.Init(rng)
	}
	mn := menu.New(all)

	sizes := [][2]int{{80, 24}, {120, 38}, {180, 52}}
	var out bytes.Buffer

	for _, sz := range sizes {
		c := ui.NewCanvas(sz[0], sz[1])
		for ti, th := range theme.All {
			// Render menu across all selections
			for i := range all {
				mn.Selected = i
				mn.Update(0.05)
				mn.Render(c, th)
				out.Reset()
				if err := c.DiffFlush(&out); err != nil {
					t.Fatalf("menu flush err (theme %d): %v", ti, err)
				}
			}
			// Run each simulation mode for 30 frames
			for _, m := range all {
				for f := 0; f < 30; f++ {
					m.Update(0.05, 1.5)
					renderRunning(c, m, th, paceLevels[1], false, f%2 == 0, time.Duration(f)*time.Second)
					out.Reset()
					if err := c.DiffFlush(&out); err != nil {
						t.Fatalf("mode %s flush err: %v", m.Meta().Code, err)
					}
				}
			}
		}
	}
}

func TestFullShiftTenMinCycle(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	all := modes.AllModes()
	for _, m := range all {
		m.Init(rng)
	}
	shift := all[6]
	if shift.Meta().Index != "07" {
		t.Fatalf("expected profile 07, got %s", shift.Meta().Index)
	}
	cc, ok := shift.(modes.CycleController)
	if !ok {
		t.Fatal("profile 07 should implement CycleController")
	}

	// Verify exact 10-minute (600s) progression across 01..06 and loop back to 01
	expected := []int{0, 1, 2, 3, 4, 5, 0}
	for step, want := range expected {
		if got := cc.ActiveIndex(); got != want {
			t.Fatalf("step %d: expected active index %d, got %d", step, want, got)
		}
		// Advance 599s: must still be on current profile
		shift.Update(599.0, 1.8) // pace must not accelerate wall-clock 10m timer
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
