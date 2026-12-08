package modes

import (
	"fmt"
	"math/rand"

	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

type buildWorker struct {
	ID       int
	Tool     string
	Target   string
	Progress float64
	Speed    float64
	Elapsed  float64
}

type testSuite struct {
	Name   string
	Passed int
	Total  int
	DurMs  float64
	State  string
}

type buildLine struct {
	TS   string
	Tag  string
	Kind string
	Msg  string
}

// BuildMode simulates a massive distributed Rust/C++/LLVM build & verification pipeline.
type BuildMode struct {
	rng         *rand.Rand
	elapsed     float64
	stageIdx    int
	stageProg   float64
	completed   int
	cacheHit    float64
	workers     []buildWorker
	suites      []testSuite
	lines       []buildLine
	coreLoad    []float64
	binaryMB    float64
	symbolCnt   int
	logTimer    float64
	focusPane   int
	selectedRow int
	inspector   bool
	incident    IncidentCycle
	liveSnap    sysinfo.Snapshot
	liveEnabled bool
}

var buildStages = []string{"FETCH", "CODEGEN", "LLVM-LTO", "LINK", "VERIFY", "BENCH"}

var compileTargets = []string{
	"core::raft::log_segment.rs",
	"core::sched::work_steal.rs",
	"net::quic::congestion_bbr2.rs",
	"net::tls::kyber_hybrid.rs",
	"ebpf::xdp::ringbuf_zero.c",
	"storage::lsm::compaction.rs",
	"storage::wal::crc32c_avx2.cc",
	"vm::jit::regalloc_linear.rs",
	"vm::bytecode::ssa_opt.rs",
	"crypto::blake3::simd_avx512.c",
	"rpc::framing::varint_codec.rs",
	"telemetry::otlp::span_batch.rs",
	"kernel::mm::slab_allocator.c",
	"verify::smt::z3_bridge.rs",
}

func NewBuildMode() *BuildMode {
	return &BuildMode{}
}

func (m *BuildMode) Meta() Meta {
	return Meta{
		Index:    "03",
		Code:     "DEV // BUILD",
		Title:    "Build & Static Verification",
		Subtitle: "Parallel LLVM/Rust compilation DAG, sccache & test matrix",
		Domain:   "COMPILER / CI",
		TmuxWin:  "llvm",
		Streams: []string{
			"6-stage compilation DAG bar with live sccache hit telemetry",
			"10 concurrent worker slots compiling Rust/C++/eBPF units",
			"Verification test matrix & LTO binary artifact delta summary",
			"Structured compiler diagnostics, LTO pass & benchmark log",
		},
		LayoutHint: []string{
			"┌────────────────────────────────────────────┐",
			"│  FETCH ─ CODEGEN ─ LLVM-LTO ─ LINK ─ BENCH │",
			"├─────────────────────────┬──────────────────┤",
			"│  PARALLEL WORKERS x10   │  VERIFY + LTO    │",
			"├─────────────────────────┴──────────────────┤",
			"│  COMPILER DIAGNOSTICS & BENCHMARK STREAM   │",
			"└────────────────────────────────────────────┘",
		},
	}
}

func (m *BuildMode) Init(rng *rand.Rand) {
	m.rng = rng
	m.elapsed = 0
	m.stageIdx = 2
	m.stageProg = 0.34
	m.completed = 418
	m.cacheHit = 93.8
	m.binaryMB = 14.82
	m.symbolCnt = 42810
	m.logTimer = 0
	m.focusPane = 1
	m.selectedRow = 0
	m.inspector = false
	m.incident.Init(rng)

	m.workers = make([]buildWorker, 10)
	for i := range m.workers {
		m.workers[i] = m.newWorker(i + 1)
		m.workers[i].Progress = rng.Float64() * 0.85
	}

	m.suites = []testSuite{
		{"core::consensus", 142, 142, 312, "PASS"},
		{"net::quic_state", 96, 96, 184, "PASS"},
		{"storage::wal_io", 78, 84, 420, "RUN "},
		{"vm::ssa_passes ", 110, 128, 265, "RUN "},
		{"crypto::vectors", 64, 64, 92, "PASS"},
		{"ebpf::verifier ", 48, 52, 510, "RUN "},
	}

	m.coreLoad = make([]float64, 0, 32)
	for i := 0; i < 24; i++ {
		m.coreLoad = append(m.coreLoad, Clamp(78+rng.Float64()*18, 40, 99))
	}

	m.lines = nil
	for i := 0; i < 10; i++ {
		m.pushBuildLine("PASS", "compiled", compileTargets[rng.Intn(len(compileTargets))])
	}
}

func (m *BuildMode) SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool) {
	m.liveSnap = snap
	m.liveEnabled = enabled
}

func (m *BuildMode) CycleFocus() {
	m.focusPane = (m.focusPane + 1) % 4
}

func (m *BuildMode) MoveSelection(delta int) {
	m.selectedRow = wrapIndex(m.selectedRow, delta, len(m.workers))
}

func (m *BuildMode) ToggleInspector() bool {
	m.inspector = !m.inspector
	return m.inspector
}

func (m *BuildMode) InspectorOpen() bool {
	return m.inspector
}

func (m *BuildMode) CloseInspector() {
	m.inspector = false
}

func (m *BuildMode) newWorker(id int) buildWorker {
	target := compileTargets[m.rng.Intn(len(compileTargets))]
	tool := "rustc  "
	if target[len(target)-2:] == ".c" || target[len(target)-3:] == ".cc" {
		tool = "clang++"
	}
	return buildWorker{
		ID:       id,
		Tool:     tool,
		Target:   target,
		Progress: 0,
		Speed:    0.11 + m.rng.Float64()*0.26,
		Elapsed:  0,
	}
}

func (m *BuildMode) pushCustomBuildLine(kind, tag, msg string) {
	m.lines = append(m.lines, buildLine{
		TS:   TimestampNow(),
		Tag:  tag,
		Kind: kind,
		Msg:  msg,
	})
	if len(m.lines) > 36 {
		m.lines = m.lines[len(m.lines)-36:]
	}
}

func (m *BuildMode) pushBuildLine(kind, tag, target string) {
	rng := m.rng
	var msg string
	switch kind {
	case "PASS":
		msg = fmt.Sprintf("%-30s opt=3 lto=thin time=%3dms size=%dKB", target, 85+rng.Intn(640), 14+rng.Intn(280))
	case "NOTE":
		msg = fmt.Sprintf("vectorized inner loop (%s) width=256b speedup=2.4x", target)
	case "TEST":
		msg = fmt.Sprintf("suite=%s assertions=%d leaks=0asan status=CLEAN", target, 400+rng.Intn(2400))
	}
	m.pushCustomBuildLine(kind, tag, msg)
}

func (m *BuildMode) Update(dt float64, pace float64) {
	step := dt * pace
	m.elapsed += step
	m.logTimer += step

	// Organic flaky test RETRY -> isolated re-run -> PASS
	phase, entered := m.incident.Step(dt, m.rng, len(m.suites))
	tIdx := m.incident.TargetIdx
	if tIdx < 0 || tIdx >= len(m.suites) {
		tIdx = 0
	}
	if entered {
		switch phase {
		case IncidentDetect:
			m.suites[tIdx].State = "RTRY"
			m.pushCustomBuildLine("RTRY", "verify  ", fmt.Sprintf("suite=%s timing flake on shard #3 · scheduling isolated re-run", m.suites[tIdx].Name))
		case IncidentMitigate:
			m.suites[tIdx].State = "RTRY"
			m.pushCustomBuildLine("RTRY", "sandbox ", fmt.Sprintf("re-running %s pinned_cpu=1 deterministic_seed=0x4f2a", m.suites[tIdx].Name))
		case IncidentRecover:
			m.suites[tIdx].State = "PASS"
			m.suites[tIdx].Passed = m.suites[tIdx].Total
			m.pushCustomBuildLine("PASS", "verify  ", fmt.Sprintf("suite=%s passed on retry (attempt 2/2) · 0 regressions", m.suites[tIdx].Name))
		}
	}

	m.stageProg += step * 0.045
	if m.stageProg >= 1.0 {
		m.stageProg = 0
		m.stageIdx = (m.stageIdx + 1) % len(buildStages)
		m.pushBuildLine("TEST", "stage   ", buildStages[m.stageIdx])
	}

	for i := range m.workers {
		w := &m.workers[i]
		w.Progress += step * w.Speed * (0.75 + m.rng.Float64()*0.5)
		w.Elapsed += step
		if w.Progress >= 1.0 {
			m.completed++
			m.cacheHit = Clamp(m.cacheHit+(m.rng.Float64()-0.48)*0.25, 86.0, 99.2)
			m.binaryMB = Clamp(m.binaryMB+(m.rng.Float64()-0.5)*0.04, 13.8, 16.4)
			m.symbolCnt += m.rng.Intn(17) - 8
			m.pushBuildLine("PASS", "compiled", w.Target)
			m.workers[i] = m.newWorker(w.ID)
		}
	}

	if m.logTimer >= 0.45 {
		m.logTimer = 0
		loadVal := Clamp(SmoothNoise(m.elapsed, 0.7, 84, 10, m.rng, 3.0), 48, 99)
		if m.liveEnabled && m.liveSnap.Available {
			loadVal = Clamp(loadVal*0.35+m.liveSnap.CPUPct*0.65, 4, 99)
		}
		m.coreLoad = PushSeries(m.coreLoad, loadVal, 32)

		si := m.rng.Intn(len(m.suites))
		if si != tIdx || phase == IncidentIdle {
			if m.suites[si].Passed < m.suites[si].Total {
				m.suites[si].Passed++
				m.suites[si].DurMs += 2 + m.rng.Float64()*7
				if m.suites[si].Passed >= m.suites[si].Total {
					m.suites[si].State = "PASS"
				} else {
					m.suites[si].State = "RUN "
				}
			} else if m.rng.Float64() < 0.2 {
				m.suites[si].Passed = int(float64(m.suites[si].Total) * 0.6)
				m.suites[si].DurMs = 80 + m.rng.Float64()*140
				m.suites[si].State = "RUN "
			}
		}

		if m.rng.Float64() < 0.35 {
			m.pushBuildLine("NOTE", "llvm-opt", compileTargets[m.rng.Intn(len(compileTargets))])
		}
	}
}

func (m *BuildMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if area.W < 40 || area.H < 14 {
		return
	}

	// 1. Top DAG Pipeline Banner (5 rows)
	topH := 5
	dagBox := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y, W: area.W, H: topH},
		"PIPELINE DAG // RELEASE-LTO", fmt.Sprintf("UNITS %d · SCCACHE %.1f%%", m.completed, m.cacheHit), th, m.focusPane == 0)
	if dagBox.H >= 3 && dagBox.W >= 30 {
		sx := dagBox.X + 2
		for i, st := range buildStages {
			var dot rune
			var col theme.RGB
			if i < m.stageIdx {
				dot = '●'
				col = th.Good
			} else if i == m.stageIdx {
				dot = '◉'
				col = th.Accent
			} else {
				dot = '◌'
				col = th.Muted
			}
			c.SetCell(sx, dagBox.Y, dot, ui.Style{Fg: col, Bg: th.Surface, Bold: i == m.stageIdx})
			c.DrawText(sx+2, dagBox.Y, len(st), st, ui.Style{Fg: col, Bg: th.Surface, Bold: i == m.stageIdx})
			sx += len(st) + 3
			if i < len(buildStages)-1 && sx+3 < dagBox.X+dagBox.W {
				c.DrawText(sx, dagBox.Y, 3, "──", ui.Style{Fg: th.Border, Bg: th.Surface})
				sx += 4
			}
		}
		c.DrawText(dagBox.X+2, dagBox.Y+2, 14, fmt.Sprintf("STAGE %-8s", buildStages[m.stageIdx]), ui.Style{Fg: th.TextDim, Bg: th.Surface})
		barW := dagBox.W - 26
		if barW > 8 {
			ui.DrawBar(c, dagBox.X+17, dagBox.Y+2, barW, m.stageProg, th.AccentDim, th.Accent, th.Grid, th.Surface)
		}
		c.DrawTextRight(dagBox.X+dagBox.W-2, dagBox.Y+2, fmt.Sprintf("%5.1f%%", m.stageProg*100), ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
	}

	remH := area.H - topH
	midH := int(float64(remH) * 0.60)
	if midH < 7 {
		midH = 7
	}
	botH := remH - midH
	leftW := int(float64(area.W) * 0.58)
	rightW := area.W - leftW - 1

	// 2. Middle-left: Parallel Worker Slots (selectable)
	ml := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + topH, W: leftW, H: midH},
		"PARALLEL BUILD WORKERS", "10 SLOTS · -j32", th, m.focusPane == 1)
	if ml.H >= 2 && ml.W >= 30 {
		for i, w := range m.workers {
			ry := ml.Y + i
			if ry >= ml.Y+ml.H {
				break
			}
			sel := i == m.selectedRow
			rowBg := th.Surface
			if sel {
				rowBg = th.SurfaceHi
				c.FillRect(ui.Rect{X: ml.X, Y: ry, W: ml.W, H: 1}, ' ', ui.Style{Fg: th.Text, Bg: rowBg})
				c.SetCell(ml.X, ry, '▍', ui.Style{Fg: th.Accent, Bg: rowBg})
			}
			c.DrawText(ml.X+1, ry, 4, fmt.Sprintf("W%02d", w.ID), ui.Style{Fg: th.Muted, Bg: rowBg})
			c.DrawText(ml.X+5, ry, 7, w.Tool, ui.Style{Fg: th.Accent2, Bg: rowBg})

			targetW := 26
			if ml.W < 62 {
				targetW = 16
			}
			c.DrawText(ml.X+13, ry, targetW, ui.PadRight(ui.Truncate(w.Target, targetW), targetW), ui.Style{Fg: th.Text, Bg: rowBg, Bold: sel})

			bx := ml.X + 14 + targetW
			bw := ml.X + ml.W - bx - 8
			if bw >= 6 {
				ui.DrawBar(c, bx, ry, bw, w.Progress, th.AccentDim, th.Accent, th.Grid, rowBg)
			}
			c.DrawTextRight(ml.X+ml.W-1, ry, fmt.Sprintf("%3.0f%%", w.Progress*100), ui.Style{Fg: th.TextDim, Bg: rowBg})
		}
	}

	// 3. Middle-right: Verification Matrix + Artifact LTO Telemetry
	verBadge := "0 FAIL"
	if m.incident.Phase == IncidentDetect || m.incident.Phase == IncidentMitigate {
		verBadge = "1 RETRY"
	}
	mr := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + topH, W: rightW, H: midH},
		"VERIFICATION & ARTIFACTS", verBadge, th, m.focusPane == 2)
	if mr.H >= 4 && mr.W >= 20 {
		for i, s := range m.suites {
			ry := mr.Y + i
			if ry >= mr.Y+mr.H-4 {
				break
			}
			done := s.Passed >= s.Total && s.State != "RTRY"
			col := th.Accent
			if s.State == "RTRY" {
				col = th.Warn
			} else if done {
				col = th.Good
			}
			c.SetCell(mr.X+1, ry, '●', ui.Style{Fg: col, Bg: th.Surface})
			c.DrawText(mr.X+3, ry, 16, s.Name, ui.Style{Fg: th.Text, Bg: th.Surface})
			ratio := float64(s.Passed) / float64(maxIntLocal(1, s.Total))
			bw := mr.W - 34
			if bw >= 5 {
				ui.DrawBar(c, mr.X+20, ry, bw, ratio, th.AccentDim, col, th.Grid, th.Surface)
			}
			rightStr := fmt.Sprintf("%3d/%-3d %3.0fms", s.Passed, s.Total, s.DurMs)
			if s.State == "RTRY" {
				rightStr = fmt.Sprintf("RETRY  %3.0fms", s.DurMs)
			}
			c.DrawTextRight(mr.X+mr.W-1, ry, rightStr, ui.Style{Fg: col, Bg: th.Surface, Bold: s.State == "RTRY"})
		}

		artY := mr.Y + mr.H - 4
		if artY > mr.Y+2 {
			ui.DrawDivider(c, mr.X+1, artY, mr.W-2, th, th.Surface)
			c.DrawText(mr.X+1, artY+1, mr.W-2, fmt.Sprintf("ARTIFACT  core-daemon.elf  %.2f MB (-18.4%% LTO)", m.binaryMB), ui.Style{Fg: th.Text, Bg: th.Surface})
			c.DrawText(mr.X+1, artY+2, mr.W-2, fmt.Sprintf("SYMBOLS   %d · DWARF5 SPLIT · PGO ACTIVE", m.symbolCnt), ui.Style{Fg: th.TextDim, Bg: th.Surface})
			coreLabel := fmt.Sprintf("CORES     %4.1f%%", m.coreLoad[len(m.coreLoad)-1])
			if m.liveEnabled && m.liveSnap.Available {
				coreLabel = fmt.Sprintf("HOST CPU  %4.1f%%", m.liveSnap.CPUPct)
			}
			c.DrawText(mr.X+1, artY+3, 18, coreLabel, ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
			sw := mr.W - 22
			if sw > 20 {
				sw = 20
			}
			if sw >= 6 {
				ui.DrawSparkline(c, mr.X+mr.W-sw-1, artY+3, sw, m.coreLoad, 0, 100, th.Accent2, th.Surface)
			}
		}
	}

	// 4. Bottom: Compiler Diagnostics & Output Stream
	if botH >= 4 {
		bot := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + topH + midH, W: area.W, H: botH},
			"COMPILER & BENCHMARK OUTPUT", "ZERO WARNINGS", th, m.focusPane == 3)
		start := len(m.lines) - bot.H
		if start < 0 {
			start = 0
		}
		for i, ln := range m.lines[start:] {
			ry := bot.Y + i
			if ry >= bot.Y+bot.H {
				break
			}
			c.DrawText(bot.X+1, ry, 12, ln.TS, ui.Style{Fg: th.Muted, Bg: th.Surface})
			kCol := th.Good
			if ln.Kind == "NOTE" {
				kCol = th.Accent
			} else if ln.Kind == "TEST" {
				kCol = th.Accent2
			} else if ln.Kind == "RTRY" {
				kCol = th.Warn
			}
			c.DrawText(bot.X+14, ry, 5, ln.Kind, ui.Style{Fg: kCol, Bg: th.Surface, Bold: true})
			c.DrawText(bot.X+20, ry, 9, ln.Tag, ui.Style{Fg: th.TextDim, Bg: th.Surface})
			c.DrawText(bot.X+30, ry, bot.W-31, ui.Truncate(ln.Msg, bot.W-31), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	if m.inspector && len(m.workers) > 0 {
		m.renderInspector(c, area, th)
	}
}

func (m *BuildMode) renderInspector(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	w := m.workers[m.selectedRow]
	lines := []ui.ModalLine{
		{Key: "COMPILATION UNIT & LLVM IR", Tone: ui.ToneSection},
		{Key: "worker_slot", Value: fmt.Sprintf("W%02d · driver=%s · progress=%.1f%%", w.ID, w.Tool, w.Progress*100), Tone: ui.ToneAccent},
		{Key: "source_unit", Value: w.Target, Tone: ui.ToneAccent2},
		{Key: "opt_flags", Value: "-C opt-level=3 -C lto=thin -C target-cpu=native -C codegen-units=1"},
		{Key: "sccache_key", Value: fmt.Sprintf("blake3:e28c%04x7a10 · hit_rate=%.1f%% (remote-redis)", (m.completed+w.ID)&0xffff, m.cacheHit), Tone: ui.ToneGood},
		{Key: "LLVM PASS PIPELINE", Tone: ui.ToneSection},
		{Key: "active_pass", Value: fmt.Sprintf("LoopVectorizePass -> SLPVectorizer -> ThinLTO (%s)", buildStages[m.stageIdx]), Tone: ui.ToneDim},
		{Key: "artifact", Value: fmt.Sprintf("core-daemon.elf %.2f MB · %d symbols · DWARF5 split", m.binaryMB, m.symbolCnt)},
		{Key: "sanitizers", Value: "ASAN=clean · UBSAN=clean · clippy/warnings=0", Tone: ui.ToneGood},
	}
	ui.DrawModal(c, area, "INSPECTOR // BUILD UNIT", fmt.Sprintf("W%02d", w.ID),
		fmt.Sprintf("LLVM-19 ThinLTO Compiler Telemetry · %s", w.Target), lines, th)
}

func maxIntLocal(a, b int) int {
	if a > b {
		return a
	}
	return b
}
