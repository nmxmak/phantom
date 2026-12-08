package modes

import (
	"fmt"
	"math/rand"
	"strings"

	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

type asmLine struct {
	Addr    uint64
	Bytes   string
	Mnem    string
	Operand string
	Comment string
}

type cpuReg struct {
	Name    string
	Value   uint64
	Changed int
}

type elfSection struct {
	Name    string
	VAddr   string
	SizeKB  int
	Entropy float64
	Flags   string
}

type auditLog struct {
	TS     string
	Engine string
	Result string
	Detail string
}

// AuditMode simulates binary disassembly, x86_64 register inspection, ELF64 entropy & libFuzzer auditing.
type AuditMode struct {
	rng         *rand.Rand
	elapsed     float64
	stepTimer   float64
	logTimer    float64
	asm         []asmLine
	pcIdx       int
	baseAddr    uint64
	regs        []cpuReg
	covPct      float64
	execCurve   []float64
	execPerSec  float64
	corpusSize  int
	edgesFound  int
	sections    []elfSection
	logs        []auditLog
	focusPane   int
	selectedRow int
	inspector   bool
	incident    IncidentCycle
	liveSnap    sysinfo.Snapshot
	liveEnabled bool
}

func NewAuditMode() *AuditMode {
	return &AuditMode{}
}

func (m *AuditMode) Meta() Meta {
	return Meta{
		Index:    "04",
		Code:     "SEC // AUDIT",
		Title:    "Binary & Memory Forensics",
		Subtitle: "x86_64 disassembly, live CPU registers & ELF64 entropy",
		Domain:   "SEC / FORENSICS",
		TmuxWin:  "pwndbg",
		Streams: []string{
			"Live x86_64 control-flow disassembly with active instruction cursor",
			"Real-time 64-bit CPU register monitor (RAX..R9, RIP, RSP, RFLAGS)",
			"ELF64 section memory map with Shannon entropy density bars",
			"SMT symbolic execution & libFuzzer sanitizer verification log",
		},
		LayoutHint: []string{
			"┌─────────────────────────┬──────────────────┐",
			"│  x86_64 DISASSEMBLY     │  REGISTERS+FUZZ  │",
			"├─────────────────────────┼──────────────────┤",
			"│  ELF64 SECTION ENTROPY  │  SMT VERIFIER    │",
			"└─────────────────────────┴──────────────────┘",
		},
	}
}

func (m *AuditMode) Init(rng *rand.Rand) {
	m.rng = rng
	m.elapsed = 0
	m.stepTimer = 0
	m.logTimer = 0
	m.baseAddr = 0x00007ff8a4102000
	m.execPerSec = 42800
	m.corpusSize = 3812
	m.edgesFound = 18420
	m.covPct = 82.4
	m.pcIdx = 3
	m.focusPane = 0
	m.selectedRow = 0
	m.inspector = false
	m.incident.Init(rng)

	m.asm = m.buildAsmBlock(m.baseAddr)
	m.regs = []cpuReg{
		{"RAX", 0x0000000000000240, 0},
		{"RBX", 0x000055a120418900, 0},
		{"RCX", 0x0000000000000020, 0},
		{"RDX", 0x00007ffd4019c880, 0},
		{"RSI", 0x0000000000000080, 0},
		{"RDI", 0x000055a120420000, 0},
		{"RBP", 0x00007ffd4019ca40, 0},
		{"RSP", 0x00007ffd4019ca10, 0},
		{"R8 ", 0x0000000000000004, 0},
		{"R9 ", 0x00007ff8a4180c00, 0},
		{"RIP", m.asm[m.pcIdx].Addr, 1},
		{"FLG", 0x0000000000000246, 0},
	}

	m.execCurve = make([]float64, 0, 32)
	for i := 0; i < 24; i++ {
		m.execCurve = append(m.execCurve, Clamp(52+rng.Float64()*26, 20, 95))
	}

	m.sections = []elfSection{
		{".text    ", "0x00401000", 1420, 6.42, "R-X"},
		{".rodata  ", "0x00564000", 488, 5.18, "R--"},
		{".eh_frame", "0x005de000", 196, 4.71, "R--"},
		{".got.plt ", "0x00610000", 24, 3.40, "RW-"},
		{".data    ", "0x00616000", 112, 4.15, "RW-"},
		{"[heap]   ", "0x55a12000", 8192, 5.88, "RW-"},
		{"[stack]  ", "0x7ffd4000", 132, 3.92, "RW-"},
	}

	m.logs = nil
	for i := 0; i < 10; i++ {
		m.pushLog()
	}
}

func (m *AuditMode) SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool) {
	m.liveSnap = snap
	m.liveEnabled = enabled
}

func (m *AuditMode) CycleFocus() {
	m.focusPane = (m.focusPane + 1) % 4
}

func (m *AuditMode) MoveSelection(delta int) {
	m.selectedRow = wrapIndex(m.selectedRow, delta, len(m.sections))
}

func (m *AuditMode) ToggleInspector() bool {
	m.inspector = !m.inspector
	return m.inspector
}

func (m *AuditMode) InspectorOpen() bool {
	return m.inspector
}

func (m *AuditMode) CloseInspector() {
	m.inspector = false
}

func (m *AuditMode) buildAsmBlock(base uint64) []asmLine {
	templates := []struct {
		bytes, mnem, op, cmt string
	}{
		{"f3 0f 1e fa", "endbr64", "", "; CET landing pad"},
		{"55", "push", "rbp", "; frame prologue"},
		{"48 89 e5", "mov", "rbp, rsp", ""},
		{"48 83 ec 30", "sub", "rsp, 0x30", "; local ring ctx"},
		{"48 8b 47 18", "mov", "rax, qword [rdi+0x18]", "; load slice len"},
		{"48 39 f0", "cmp", "rax, rsi", "; bounds guard"},
		{"72 1c", "jb", "0x7ff8a410203a", "; trap if oob"},
		{"c5 fe 6f 04 32", "vmovdqu", "ymm0, ymmword [rdx+rsi]", "; AVX2 block load"},
		{"c5 fd ef c1", "vpxor", "ymm0, ymm0, ymm1", "; mask fold"},
		{"c5 fe 7f 07", "vmovdqu", "ymmword [rdi], ymm0", "; aligned commit"},
		{"48 83 c6 20", "add", "rsi, 0x20", "; advance 32B"},
		{"48 39 c6", "cmp", "rsi, rax", ""},
		{"75 e4", "jne", "0x7ff8a4102016", "; loop body"},
		{"c5 f8 77", "vzeroupper", "", "; clear upper YMM"},
		{"48 83 c4 30", "add", "rsp, 0x30", ""},
		{"5d", "pop", "rbp", ""},
		{"c3", "ret", "", "; shadow stack ok"},
	}
	out := make([]asmLine, len(templates))
	addr := base
	for i, t := range templates {
		out[i] = asmLine{
			Addr:    addr,
			Bytes:   t.bytes,
			Mnem:    t.mnem,
			Operand: t.op,
			Comment: t.cmt,
		}
		addr += uint64(2 + (len(t.bytes)+1)/3)
	}
	return out
}

func (m *AuditMode) pushCustomLog(eng, res, det string) {
	m.logs = append(m.logs, auditLog{
		TS:     TimestampNow(),
		Engine: eng,
		Result: res,
		Detail: det,
	})
	if len(m.logs) > 32 {
		m.logs = m.logs[len(m.logs)-32:]
	}
}

func (m *AuditMode) pushLog() {
	rng := m.rng
	entries := []struct{ eng, res, det string }{
		{"SMT-Z3  ", "SAT-OK", fmt.Sprintf("path_guard pc=0x%x bounds_proved=true 1.4ms", m.baseAddr+uint64(rng.Intn(0x400)))},
		{"ASAN    ", "CLEAN ", fmt.Sprintf("redzone check heap=0x%s shadow=0x00", RandHex(rng, 8))},
		{"FUZZER  ", "NEWCOV", fmt.Sprintf("edge #%d corpus=%d ft=%d mut=cross_over", m.edgesFound, m.corpusSize, 24000+rng.Intn(8000))},
		{"TAINT   ", "SAFE  ", "sym_input[0..64] -> sink_verify sanitized=true"},
		{"CFI-CHK ", "VALID ", fmt.Sprintf("indirect_call target=0x%x ibt=enforced", m.baseAddr+uint64(rng.Intn(0x800)))},
		{"ENTROPY ", "NORMAL", fmt.Sprintf("section=.text window=4KB H=%.2f bits/byte", 6.1+rng.Float64()*0.5)},
	}
	e := entries[rng.Intn(len(entries))]
	m.pushCustomLog(e.eng, e.res, e.det)
}

func (m *AuditMode) Update(dt float64, pace float64) {
	step := dt * pace
	m.elapsed += step
	m.stepTimer += step
	m.logTimer += step

	phase, entered := m.incident.Step(dt, m.rng, len(m.sections))
	if entered {
		switch phase {
		case IncidentDetect:
			m.pushCustomLog("WATCHPT ", "CHECK ", fmt.Sprintf("deep branch pc=0x%x invoking Z3 bounded proof", m.asm[m.pcIdx].Addr))
		case IncidentMitigate:
			m.pushCustomLog("SMT-Z3  ", "SOLVE ", "checking 128 path constraints (BV64) · timeout=200ms")
		case IncidentRecover:
			m.pushCustomLog("SMT-Z3  ", "PROVED", "unsat(oob_write) · memory invariant verified (0 crashes)")
		}
	}

	if m.stepTimer >= 0.22 {
		m.stepTimer = 0
		m.pcIdx++
		if m.pcIdx >= len(m.asm) {
			m.pcIdx = 0
			m.baseAddr += 0x40
			m.asm = m.buildAsmBlock(m.baseAddr)
		}

		for i := range m.regs {
			if m.regs[i].Changed > 0 {
				m.regs[i].Changed--
			}
		}
		m.regs[10].Value = m.asm[m.pcIdx].Addr // RIP
		m.regs[10].Changed = 2

		regPick := []int{0, 2, 4, 5, 7, 8, 11}[m.rng.Intn(7)]
		switch regPick {
		case 0:
			m.regs[0].Value = uint64(0x100 + m.rng.Intn(0x4000))
		case 4:
			m.regs[4].Value = (m.regs[4].Value + 0x20) & 0xfff
		case 5:
			m.regs[5].Value += 0x20
		case 7:
			m.regs[7].Value = 0x00007ffd4019ca00 + uint64(m.rng.Intn(4)*0x10)
		case 11:
			flags := []uint64{0x202, 0x246, 0x206, 0x286, 0x212}
			m.regs[11].Value = flags[m.rng.Intn(len(flags))]
		default:
			m.regs[regPick].Value += uint64(0x10 + m.rng.Intn(0x80))
		}
		m.regs[regPick].Changed = 3

		if m.rng.Float64() < 0.25 {
			m.covPct = Clamp(m.covPct+m.rng.Float64()*0.18, 70, 98.4)
			if m.covPct >= 98.2 {
				m.covPct = 81.0
			}
			m.edgesFound += 1 + m.rng.Intn(4)
			m.corpusSize++
		}
		m.execPerSec = Clamp(m.execPerSec+(m.rng.Float64()-0.5)*2600, 24000, 68000)
		if m.liveEnabled && m.liveSnap.Available {
			m.execPerSec = Clamp(m.execPerSec*0.8+(26000+m.liveSnap.CPUPct*380)*0.2, 22000, 72000)
		}
		m.execCurve = PushSeries(m.execCurve, Clamp((m.execPerSec-20000)/500.0, 10, 96), 32)

		for i := range m.sections {
			m.sections[i].Entropy = Clamp(m.sections[i].Entropy+(m.rng.Float64()-0.5)*0.04, 2.5, 7.6)
		}
	}

	if m.logTimer >= 0.50 {
		m.logTimer = 0
		m.pushLog()
	}
}

func (m *AuditMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if area.W < 40 || area.H < 12 {
		return
	}

	topH := int(float64(area.H) * 0.56)
	botH := area.H - topH
	leftW := int(float64(area.W) * 0.56)
	rightW := area.W - leftW - 1

	// 1. Upper-left: Disassembly Control Flow
	ul := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y, W: leftW, H: topH},
		"DISASSEMBLY // x86_64 CFG", fmt.Sprintf("RIP 0x%x", m.asm[m.pcIdx].Addr), th, m.focusPane == 0)
	if ul.H >= 3 && ul.W >= 30 {
		start := 0
		if m.pcIdx >= ul.H-2 {
			start = m.pcIdx - (ul.H - 3)
		}
		for i := 0; i < ul.H && start+i < len(m.asm); i++ {
			idx := start + i
			ln := m.asm[idx]
			ry := ul.Y + i
			active := idx == m.pcIdx
			bg := th.Surface
			if active {
				bg = th.SurfaceHi
				c.FillRect(ui.Rect{X: ul.X, Y: ry, W: ul.W, H: 1}, ' ', ui.Style{Fg: th.Text, Bg: bg})
				c.SetCell(ul.X, ry, '▸', ui.Style{Fg: th.Accent, Bg: bg, Bold: true})
			}
			addrCol := th.Muted
			if active {
				addrCol = th.Accent
			}
			c.DrawText(ul.X+2, ry, 14, fmt.Sprintf("%012x", ln.Addr), ui.Style{Fg: addrCol, Bg: bg})
			if ul.W > 54 {
				c.DrawText(ul.X+17, ry, 15, ui.PadRight(ln.Bytes, 15), ui.Style{Fg: th.Muted, Bg: bg})
				c.DrawText(ul.X+33, ry, 10, ui.PadRight(ln.Mnem, 10), ui.Style{Fg: th.Accent2, Bg: bg, Bold: active})
				c.DrawText(ul.X+44, ry, ul.W-45, ui.Truncate(ln.Operand+" "+ln.Comment, ul.W-45), ui.Style{Fg: th.Text, Bg: bg})
			} else {
				c.DrawText(ul.X+17, ry, 9, ui.PadRight(ln.Mnem, 9), ui.Style{Fg: th.Accent2, Bg: bg, Bold: active})
				c.DrawText(ul.X+27, ry, ul.W-28, ui.Truncate(ln.Operand, ul.W-28), ui.Style{Fg: th.Text, Bg: bg})
			}
		}
	}

	// 2. Upper-right: Live x86_64 CPU Registers & Compact Fuzzer Harness
	urBadge := "ASAN: CLEAN"
	if m.incident.Phase == IncidentDetect || m.incident.Phase == IncidentMitigate {
		urBadge = "Z3: PROVING"
	}
	ur := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y, W: rightW, H: topH},
		"REGISTERS & FUZZ HARNESS", urBadge, th, m.focusPane == 1)
	if ur.H >= 7 && ur.W >= 24 {
		twoCol := ur.W >= 46
		regRows := 6
		if !twoCol {
			regRows = len(m.regs)
		}
		for row := 0; row < regRows; row++ {
			ry := ur.Y + row
			if ry >= ur.Y+ur.H-4 {
				break
			}
			rL := m.regs[row]
			valCol := th.Text
			if rL.Changed > 0 {
				valCol = th.Accent
			}
			c.DrawText(ur.X+1, ry, 4, rL.Name, ui.Style{Fg: th.Muted, Bg: th.Surface})
			c.DrawText(ur.X+5, ry, 18, fmt.Sprintf("0x%016x", rL.Value), ui.Style{Fg: valCol, Bg: th.Surface, Bold: rL.Changed > 0})

			if twoCol && row+6 < len(m.regs) {
				rR := m.regs[row+6]
				rCol := th.Text
				if rR.Changed > 0 {
					rCol = th.Accent
				}
				rx := ur.X + ur.W/2 + 1
				c.DrawText(rx, ry, 4, rR.Name, ui.Style{Fg: th.Muted, Bg: th.Surface})
				c.DrawText(rx+4, ry, 18, fmt.Sprintf("0x%016x", rR.Value), ui.Style{Fg: rCol, Bg: th.Surface, Bold: rR.Changed > 0})
			}
		}

		fy := ur.Y + ur.H - 4
		if fy > ur.Y+2 {
			ui.DrawDivider(c, ur.X+1, fy, ur.W-2, th, th.Surface)
			c.DrawText(ur.X+1, fy+1, 10, "EDGE COV ", ui.Style{Fg: th.TextDim, Bg: th.Surface})
			bw := ur.W - 20
			if bw >= 6 {
				ui.DrawBar(c, ur.X+11, fy+1, bw, m.covPct/100.0, th.AccentDim, th.Accent, th.Grid, th.Surface)
			}
			c.DrawTextRight(ur.X+ur.W-1, fy+1, fmt.Sprintf("%4.1f%%", m.covPct), ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})

			c.DrawText(ur.X+1, fy+2, 18, fmt.Sprintf("EXEC/S   %5.1fk", m.execPerSec/1000.0), ui.Style{Fg: th.Text, Bg: th.Surface})
			sw := ur.W - 22
			if sw > 18 {
				sw = 18
			}
			if sw >= 6 {
				ui.DrawSparkline(c, ur.X+ur.W-sw-1, fy+2, sw, m.execCurve, 0, 100, th.Good, th.Surface)
			}

			c.DrawText(ur.X+1, fy+3, ur.W-2,
				fmt.Sprintf("CORPUS %d   EDGES %d   CRASH 0   UBSAN OK", m.corpusSize, m.edgesFound),
				ui.Style{Fg: th.TextDim, Bg: th.Surface})
		}
	}

	// 3. Lower-left: ELF64 Section Entropy Map (selectable)
	ll := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + topH, W: leftW, H: botH},
		"ELF64 MEMORY MAP & ENTROPY", "PIE / RELRO", th, m.focusPane == 2)
	if ll.H >= 3 && ll.W >= 24 {
		c.DrawText(ll.X+1, ll.Y, ll.W-12, "SECTION    VADDR       PERM  ENTROPY", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ll.X+ll.W-1, ll.Y, "BITS/B", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ll.X+1, ll.Y+1, ll.W-2, th, th.Surface)
		for i, sec := range m.sections {
			ry := ll.Y + 2 + i
			if ry >= ll.Y+ll.H {
				break
			}
			sel := i == m.selectedRow
			rowBg := th.Surface
			if sel {
				rowBg = th.SurfaceHi
				c.FillRect(ui.Rect{X: ll.X, Y: ry, W: ll.W, H: 1}, ' ', ui.Style{Fg: th.Text, Bg: rowBg})
				c.SetCell(ll.X, ry, '▍', ui.Style{Fg: th.Accent, Bg: rowBg})
			}
			c.DrawText(ll.X+1, ry, 10, sec.Name, ui.Style{Fg: th.Text, Bg: rowBg, Bold: sel})
			c.DrawText(ll.X+12, ry, 11, sec.VAddr, ui.Style{Fg: th.TextDim, Bg: rowBg})
			pCol := th.TextDim
			if sec.Flags == "R-X" {
				pCol = th.Accent
			}
			c.DrawText(ll.X+24, ry, 4, sec.Flags, ui.Style{Fg: pCol, Bg: rowBg})
			bw := ll.W - 39
			if bw >= 6 {
				ui.DrawBar(c, ll.X+30, ry, bw, sec.Entropy/8.0, th.AccentDim, th.Accent2, th.Grid, rowBg)
			}
			c.DrawTextRight(ll.X+ll.W-1, ry, fmt.Sprintf("%4.2f b/B", sec.Entropy), ui.Style{Fg: th.Text, Bg: rowBg})
		}
	}

	// 4. Lower-right: SMT Symbolic Execution Feed
	lr := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + topH, W: rightW, H: botH},
		"SYMBOLIC VERIFIER // SMT", "Z3 SOLVER", th, m.focusPane == 3)
	if lr.H >= 2 && lr.W >= 20 {
		start := len(m.logs) - lr.H
		if start < 0 {
			start = 0
		}
		for i, lg := range m.logs[start:] {
			ry := lr.Y + i
			if ry >= lr.Y+lr.H {
				break
			}
			c.DrawText(lr.X+1, ry, 8, lg.TS[0:8], ui.Style{Fg: th.Muted, Bg: th.Surface})
			c.DrawText(lr.X+10, ry, 8, lg.Engine, ui.Style{Fg: th.Accent2, Bg: th.Surface})
			resCol := th.Good
			if lg.Result == "CHECK " || lg.Result == "SOLVE " {
				resCol = th.Warn
			}
			c.DrawText(lr.X+19, ry, 7, lg.Result, ui.Style{Fg: resCol, Bg: th.Surface, Bold: true})
			c.DrawText(lr.X+27, ry, lr.W-28, ui.Truncate(lg.Detail, lr.W-28), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	if m.inspector && len(m.sections) > 0 {
		m.renderInspector(c, area, th)
	}
}

func (m *AuditMode) renderInspector(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	sec := m.sections[m.selectedRow]
	secName := strings.TrimSpace(sec.Name)
	curAsm := m.asm[m.pcIdx]
	lines := []ui.ModalLine{
		{Key: "ELF64 SECTION & SYMBOL TABLE", Tone: ui.ToneSection},
		{Key: "section", Value: fmt.Sprintf("%s · vaddr=%s · size=%d KB · flags=%s", secName, sec.VAddr, sec.SizeKB, sec.Flags), Tone: ui.ToneAccent},
		{Key: "shannon_H", Value: fmt.Sprintf("%.3f bits/byte (normal range, unpacked)", sec.Entropy), Tone: ui.ToneGood},
		{Key: "hardening", Value: "FULL RELRO · PIE · NX · CET/IBT · ShadowStack", Tone: ui.ToneAccent2},
		{Key: "ACTIVE FRAME & SYMBOL", Tone: ui.ToneSection},
		{Key: "symbol", Value: "core::crypto::simd_fold_avx2+0x2c (DWARF5: simd.rs:142)"},
		{Key: "current_rip", Value: fmt.Sprintf("0x%012x  %-9s %s", curAsm.Addr, curAsm.Mnem, curAsm.Operand), Tone: ui.ToneAccent},
		{Key: "stack_frame", Value: fmt.Sprintf("RBP=0x%012x  RSP=0x%012x  canary=INTACT", m.regs[6].Value, m.regs[7].Value), Tone: ui.ToneDim},
		{Key: "smt_status", Value: fmt.Sprintf("coverage=%.1f%% · corpus=%d · crashes=0", m.covPct, m.corpusSize), Tone: ui.ToneGood},
	}
	ui.DrawModal(c, area, "INSPECTOR // ELF SYMBOL & FRAME", secName,
		fmt.Sprintf("readelf -S / objdump -d · %s", sec.VAddr), lines, th)
}
