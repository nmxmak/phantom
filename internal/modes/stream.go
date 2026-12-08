package modes

import (
	"fmt"
	"math/rand"

	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

type streamLane struct {
	Name   string
	Fill   float64
	LagUs  float64
	Events int64
}

type deltaChannel struct {
	Key   string
	Value float64
	Delta float64
	Seq   int64
	Flash int
	Spark []float64
}

type walEntry struct {
	TS     string
	Epoch  int
	Offset int64
	Fsync  float64
	Level  string
	Msg    string
}

// StreamMode simulates an ultra-low-latency event core / Aeron / ring-buffer engine.
type StreamMode struct {
	rng         *rand.Rand
	elapsed     float64
	tickTimer   float64
	walTimer    float64
	tps         []float64
	latP99      []float64
	buckets     [4]float64
	lanes       []streamLane
	channels    []deltaChannel
	wal         []walEntry
	epoch       int
	offset      int64
	focusPane   int
	selectedRow int
	inspector   bool
	incident    IncidentCycle
	liveSnap    sysinfo.Snapshot
	liveEnabled bool
}

func NewStreamMode() *StreamMode {
	return &StreamMode{}
}

func (m *StreamMode) Meta() Meta {
	return Meta{
		Index:    "05",
		Code:     "OPS // STREAM",
		Title:    "Ultra-Low-Latency Stream Core",
		Subtitle: "HDR latency histogram, ring-buffers & WAL consensus",
		Domain:   "CORE / STREAM",
		TmuxWin:  "aeron",
		Streams: []string{
			"Compact HDR microsecond latency histogram & throughput sparkline",
			"8 lock-free ring-buffer lanes with consumer lag telemetry",
			"Live state-delta numeric grid with inline micro-sparklines",
			"WAL fsync, Raft epoch commit & snapshot compaction stream",
		},
		LayoutHint: []string{
			"┌────────────────────────────────────────────┐",
			"│  EV/S ▅▆▇  P50/P99  │ HDR LATENCY BUCKETS  │",
			"├─────────────────────┼──────────────────────┤",
			"│  RING-BUFFER LANES  │  STATE DELTA MATRIX  │",
			"├─────────────────────┴──────────────────────┤",
			"│  WAL FSYNC & CHECKPOINT AUDIT STREAM       │",
			"└────────────────────────────────────────────┘",
		},
	}
}

func (m *StreamMode) Init(rng *rand.Rand) {
	m.rng = rng
	m.elapsed = 0
	m.tickTimer = 0
	m.walTimer = 0
	m.epoch = 84
	m.offset = 749102840
	m.buckets = [4]float64{0.58, 0.29, 0.11, 0.02}
	m.focusPane = 1
	m.selectedRow = 0
	m.inspector = false
	m.incident.Init(rng)

	m.tps = make([]float64, 0, 48)
	m.latP99 = make([]float64, 0, 48)
	for i := 0; i < 32; i++ {
		t := float64(i) * 0.2
		m.tps = append(m.tps, Clamp(SmoothNoise(t, 0.5, 64, 18, rng, 3.0), 18, 96))
		m.latP99 = append(m.latP99, Clamp(SmoothNoise(t, 2.2, 26, 11, rng, 2.5), 6, 78))
	}

	m.lanes = make([]streamLane, 8)
	for i := range m.lanes {
		m.lanes[i] = streamLane{
			Name:   fmt.Sprintf("ring-%02d", i),
			Fill:   0.18 + rng.Float64()*0.48,
			LagUs:  4.2 + rng.Float64()*18.0,
			Events: 1240000 + int64(rng.Intn(800000)),
		}
	}

	keys := []string{"CH-ALPHA-01", "CH-ALPHA-02", "CH-BETA-04", "CH-GAMMA-07", "CH-DELTA-09", "CH-SIGMA-12", "CH-OMEGA-15", "CH-CORE-99"}
	m.channels = make([]deltaChannel, len(keys))
	for i, k := range keys {
		base := 100.0 + float64(i)*37.4 + rng.Float64()*12.0
		sp := make([]float64, 12)
		for j := range sp {
			sp[j] = base + (rng.Float64()-0.5)*3.2
		}
		m.channels[i] = deltaChannel{
			Key:   k,
			Value: base,
			Delta: (rng.Float64() - 0.5) * 0.4,
			Seq:   900100 + int64(rng.Intn(50000)),
			Spark: sp,
		}
	}

	m.wal = nil
	for i := 0; i < 10; i++ {
		m.pushWAL()
	}
}

func (m *StreamMode) SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool) {
	m.liveSnap = snap
	m.liveEnabled = enabled
}

func (m *StreamMode) CycleFocus() {
	m.focusPane = (m.focusPane + 1) % 4
}

func (m *StreamMode) MoveSelection(delta int) {
	m.selectedRow = wrapIndex(m.selectedRow, delta, len(m.lanes))
}

func (m *StreamMode) ToggleInspector() bool {
	m.inspector = !m.inspector
	return m.inspector
}

func (m *StreamMode) InspectorOpen() bool {
	return m.inspector
}

func (m *StreamMode) CloseInspector() {
	m.inspector = false
}

func (m *StreamMode) pushCustomWAL(lvl string, fsync float64, msg string) {
	m.offset += int64(512 + m.rng.Intn(4096))
	m.wal = append(m.wal, walEntry{
		TS:     TimestampNow(),
		Epoch:  m.epoch,
		Offset: m.offset,
		Fsync:  fsync,
		Level:  lvl,
		Msg:    msg,
	})
	if len(m.wal) > 28 {
		m.wal = m.wal[len(m.wal)-28:]
	}
}

func (m *StreamMode) pushWAL() {
	rng := m.rng
	fsync := 18.0 + rng.Float64()*42.0
	msgs := []string{
		fmt.Sprintf("wal_segment=0x%s io_uring_sqe=64 crc64=ok", RandHex(rng, 6)),
		fmt.Sprintf("checkpoint compacted pages=%d reclaim=%dMB", 40+rng.Intn(220), 8+rng.Intn(64)),
		fmt.Sprintf("replica_ack ap-east-b=%.1fus ap-east-c=%.1fus quorum=3/3", 120+rng.Float64()*90, 140+rng.Float64()*110),
		"aeron_term_rotate mtu=4096 nak_count=0",
	}
	m.pushCustomWAL("INFO", fsync, msgs[rng.Intn(len(msgs))])
}

func (m *StreamMode) Update(dt float64, pace float64) {
	step := dt * pace
	m.elapsed += step
	m.tickTimer += step
	m.walTimer += step

	phase, entered := m.incident.Step(dt, m.rng, len(m.lanes))
	tIdx := m.incident.TargetIdx
	if tIdx < 0 || tIdx >= len(m.lanes) {
		tIdx = 0
	}
	if entered {
		switch phase {
		case IncidentDetect:
			m.lanes[tIdx].Fill = 0.84
			m.lanes[tIdx].LagUs = 42.5
			m.pushCustomWAL("WARN", 68.0, fmt.Sprintf("backpressure %s depth=84%% lag=42.5us · engaging batch drain", m.lanes[tIdx].Name))
		case IncidentMitigate:
			m.pushCustomWAL("WARN", 52.0, fmt.Sprintf("%s io_uring sqpoll boost · consumer prefetch=256", m.lanes[tIdx].Name))
		case IncidentRecover:
			m.lanes[tIdx].Fill = 0.34
			m.lanes[tIdx].LagUs = 9.4
			m.pushCustomWAL("INFO", 24.0, fmt.Sprintf("%s drained to baseline · lag=9.4us nak_count=0", m.lanes[tIdx].Name))
		}
	}

	if m.tickTimer >= 0.16 {
		m.tickTimer = 0
		tpsV := Clamp(SmoothNoise(m.elapsed, 0.5, 65, 19, m.rng, 3.2), 14, 97)
		if m.liveEnabled && m.liveSnap.Available {
			tpsV = Clamp(tpsV*0.7+m.liveSnap.CPUPct*0.3, 12, 98)
		}
		m.tps = PushSeries(m.tps, tpsV, 48)
		p99Base := 26.0
		if phase == IncidentDetect {
			p99Base = 52.0
		} else if phase == IncidentMitigate {
			p99Base = 38.0
		}
		m.latP99 = PushSeries(m.latP99, Clamp(SmoothNoise(m.elapsed, 2.2, p99Base, 12, m.rng, 3.0), 6, 82), 48)

		b0 := Clamp(0.56+(m.rng.Float64()-0.5)*0.08, 0.44, 0.68)
		b1 := Clamp(0.29+(m.rng.Float64()-0.5)*0.05, 0.20, 0.38)
		b3 := Clamp(0.018+(m.rng.Float64()-0.5)*0.01, 0.005, 0.04)
		b2 := Clamp(1.0-b0-b1-b3, 0.04, 0.25)
		m.buckets = [4]float64{b0, b1, b2, b3}

		for i := range m.lanes {
			l := &m.lanes[i]
			if i == tIdx && phase == IncidentDetect {
				l.Fill = Clamp(l.Fill+0.01, 0.78, 0.89)
				l.LagUs = Clamp(l.LagUs+0.5, 34.0, 52.0)
			} else if i == tIdx && phase == IncidentMitigate {
				l.Fill = Clamp(l.Fill-0.025, 0.38, 0.85)
				l.LagUs = Clamp(l.LagUs-1.2, 12.0, 44.0)
			} else {
				l.Fill = Clamp(l.Fill+(m.rng.Float64()-0.5)*0.09, 0.06, 0.74)
				l.LagUs = Clamp(l.LagUs+(m.rng.Float64()-0.5)*2.4, 1.4, 36.0)
			}
			l.Events += int64(250 + m.rng.Intn(900))
		}

		for i := range m.channels {
			ch := &m.channels[i]
			if ch.Flash > 0 {
				ch.Flash--
			}
			if m.rng.Float64() < 0.38 {
				d := (m.rng.Float64() - 0.5) * 0.85
				ch.Value = Clamp(ch.Value+d, 10, 999)
				ch.Delta = d
				ch.Seq += int64(1 + m.rng.Intn(19))
				ch.Flash = 3
				ch.Spark = PushSeries(ch.Spark, ch.Value, 12)
			}
		}
	}

	if m.walTimer >= 0.48 {
		m.walTimer = 0
		m.pushWAL()
	}
}

func (m *StreamMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if area.W < 40 || area.H < 14 {
		return
	}

	// 1. Compact 6-row Throughput & HDR Latency Histogram Header
	topH := 6
	remH := area.H - topH
	botH := int(float64(remH) * 0.32)
	if botH < 5 {
		botH = 5
	}
	midH := remH - botH

	curTPS := m.tps[len(m.tps)-1] * 12.4
	curP99 := m.latP99[len(m.latP99)-1] * 0.82

	top := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y, W: area.W, H: topH},
		"STREAM ENGINE // HDR LATENCY & THROUGHPUT", fmt.Sprintf("%.1fk EV/S · P99 %.1fus", curTPS, curP99), th, m.focusPane == 0)
	if top.H >= 4 && top.W >= 40 {
		midX := top.X + top.W/2
		c.DrawText(top.X+1, top.Y, 24, fmt.Sprintf("THROUGHPUT  %6.1fk ev/s", curTPS), ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
		if midX-top.X > 42 {
			ui.DrawSparkline(c, midX-16, top.Y, 14, m.tps, 0, 100, th.Accent, th.Surface)
		}
		c.DrawText(top.X+1, top.Y+1, 24, fmt.Sprintf("P99 LATENCY %6.1f us", curP99), ui.Style{Fg: th.Accent2, Bg: th.Surface})
		if midX-top.X > 42 {
			ui.DrawSparkline(c, midX-16, top.Y+1, 14, m.latP99, 0, 100, th.Accent2, th.Surface)
		}
		c.DrawText(top.X+1, top.Y+2, midX-top.X-2,
			fmt.Sprintf("p50 %4.1fus   p95 %4.1fus   p99.9 %4.1fus", curP99*0.31, curP99*0.72, curP99*1.48),
			ui.Style{Fg: th.Text, Bg: th.Surface})
		ioLine := "IO: io_uring zero-copy   QUORUM: 3/3   NAK: 0"
		if m.liveEnabled && m.liveSnap.Available {
			ioLine = fmt.Sprintf("IO: io_uring · HOST CPU %4.1f%% · LOAD %.2f · NAK 0", m.liveSnap.CPUPct, m.liveSnap.Load1)
		}
		c.DrawText(top.X+1, top.Y+3, midX-top.X-2, ui.Truncate(ioLine, midX-top.X-2), ui.Style{Fg: th.TextDim, Bg: th.Surface})

		for y := top.Y; y < top.Y+top.H; y++ {
			c.SetCell(midX, y, '│', ui.Style{Fg: th.Grid, Bg: th.Surface})
		}

		labels := []string{" < 5 us", " 5-15us", "15-50us", " > 50us"}
		rx := midX + 2
		rw := top.X + top.W - rx - 1
		for i := 0; i < 4 && i < top.H; i++ {
			c.DrawText(rx, top.Y+i, 8, labels[i], ui.Style{Fg: th.TextDim, Bg: th.Surface})
			bw := rw - 16
			if bw >= 6 {
				endCol := th.Accent
				if i == 3 {
					endCol = th.Warn
				}
				ui.DrawBar(c, rx+9, top.Y+i, bw, m.buckets[i], th.AccentDim, endCol, th.Grid, th.Surface)
			}
			c.DrawTextRight(top.X+top.W-1, top.Y+i, fmt.Sprintf("%4.1f%%", m.buckets[i]*100), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	// 2. Middle Split: Ring Buffers (selectable) | State Delta Table
	leftW := int(float64(area.W) * 0.46)
	rightW := area.W - leftW - 1

	ml := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + topH, W: leftW, H: midH},
		"LOCK-FREE RING BUFFERS", "8 LANES", th, m.focusPane == 1)
	if ml.H >= 3 && ml.W >= 24 {
		c.DrawText(ml.X+1, ml.Y, ml.W-8, "LANE     DEPTH", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ml.X+ml.W-1, ml.Y, "LAG", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ml.X+1, ml.Y+1, ml.W-2, th, th.Surface)
		for i, l := range m.lanes {
			ry := ml.Y + 2 + i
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
			c.DrawText(ml.X+1, ry, 8, l.Name, ui.Style{Fg: th.Text, Bg: rowBg, Bold: sel})
			bw := ml.W - 24
			if bw >= 6 {
				endCol := th.Accent
				if l.Fill > 0.72 {
					endCol = th.Warn
				}
				ui.DrawBar(c, ml.X+10, ry, bw, l.Fill, th.AccentDim, endCol, th.Grid, rowBg)
			}
			lagCol := th.TextDim
			if l.LagUs > 32.0 {
				lagCol = th.Warn
			}
			c.DrawTextRight(ml.X+ml.W-1, ry, fmt.Sprintf("%4.1fus", l.LagUs), ui.Style{Fg: lagCol, Bg: rowBg, Bold: l.LagUs > 32.0})
		}
	}

	mr := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + topH, W: rightW, H: midH},
		"REAL-TIME STATE DELTAS", "ZERO-ALLOC", th, m.focusPane == 2)
	if mr.H >= 3 && mr.W >= 26 {
		c.DrawText(mr.X+1, mr.Y, mr.W-8, "CHANNEL      VALUE    DELTA   TREND", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(mr.X+mr.W-1, mr.Y, "SEQ", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, mr.X+1, mr.Y+1, mr.W-2, th, th.Surface)
		for i, ch := range m.channels {
			ry := mr.Y + 2 + i
			if ry >= mr.Y+mr.H {
				break
			}
			valCol := th.Text
			if ch.Flash > 0 {
				valCol = th.Accent
			}
			dCol := th.Good
			sign := "+"
			if ch.Delta < 0 {
				dCol = th.Alert
				sign = ""
			}
			c.DrawText(mr.X+1, ry, 12, ch.Key, ui.Style{Fg: th.TextDim, Bg: th.Surface})
			c.DrawText(mr.X+14, ry, 8, fmt.Sprintf("%7.2f", ch.Value), ui.Style{Fg: valCol, Bg: th.Surface, Bold: ch.Flash > 0})
			c.DrawText(mr.X+23, ry, 7, fmt.Sprintf("%s%.2f", sign, ch.Delta), ui.Style{Fg: dCol, Bg: th.Surface})
			if mr.W > 46 {
				mn, mx := ch.Spark[0], ch.Spark[0]
				for _, v := range ch.Spark {
					if v < mn {
						mn = v
					}
					if v > mx {
						mx = v
					}
				}
				ui.DrawSparkline(c, mr.X+31, ry, 10, ch.Spark, mn-0.5, mx+0.5, th.Accent2, th.Surface)
			}
			c.DrawTextRight(mr.X+mr.W-1, ry, fmt.Sprintf("#%d", ch.Seq), ui.Style{Fg: th.Muted, Bg: th.Surface})
		}
	}

	// 3. Bottom: WAL Consensus Audit
	bot := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + topH + midH, W: area.W, H: botH},
		"WAL & CONSENSUS CHECKPOINTS", fmt.Sprintf("EPOCH %d · OFF %d", m.epoch, m.offset), th, m.focusPane == 3)
	if bot.H >= 1 && bot.W >= 30 {
		start := len(m.wal) - bot.H
		if start < 0 {
			start = 0
		}
		for i, w := range m.wal[start:] {
			ry := bot.Y + i
			if ry >= bot.Y+bot.H {
				break
			}
			c.DrawText(bot.X+1, ry, 12, w.TS, ui.Style{Fg: th.Muted, Bg: th.Surface})
			c.DrawText(bot.X+14, ry, 14, fmt.Sprintf("off=%d", w.Offset), ui.Style{Fg: th.Accent, Bg: th.Surface})
			fCol := th.Good
			if w.Level == "WARN" {
				fCol = th.Warn
			}
			c.DrawText(bot.X+29, ry, 11, fmt.Sprintf("fsync=%2.0fus", w.Fsync), ui.Style{Fg: fCol, Bg: th.Surface, Bold: w.Level == "WARN"})
			c.DrawText(bot.X+41, ry, bot.W-42, ui.Truncate(w.Msg, bot.W-42), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	if m.inspector && len(m.lanes) > 0 {
		m.renderInspector(c, area, th)
	}
}

func (m *StreamMode) renderInspector(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	l := m.lanes[m.selectedRow]
	fillTone := ui.ToneGood
	if l.Fill > 0.72 {
		fillTone = ui.ToneWarn
	}
	lines := []ui.ModalLine{
		{Key: "RING-BUFFER LANE DESCRIPTOR", Tone: ui.ToneSection},
		{Key: "lane_id", Value: fmt.Sprintf("%s · SPSC lock-free mmap (64MB hugepage)", l.Name), Tone: ui.ToneAccent},
		{Key: "depth / lag", Value: fmt.Sprintf("occupancy=%4.1f%% · consumer_lag=%.1fus", l.Fill*100, l.LagUs), Tone: fillTone},
		{Key: "events_total", Value: fmt.Sprintf("%d frames · crc64=0 errors · nak=0", l.Events)},
		{Key: "io_uring", Value: "SQPOLL pinned core · registered_buffers=64 · zero-copy", Tone: ui.ToneAccent2},
		{Key: "AERON & WAL CONSENSUS", Tone: ui.ToneSection},
		{Key: "epoch / off", Value: fmt.Sprintf("epoch=%d · wal_offset=%d · quorum=3/3", m.epoch, m.offset), Tone: ui.ToneGood},
		{Key: "term_buffer", Value: fmt.Sprintf("term_id=0x%06x · mtu=4096 · flow_ctrl=min_multicast", 0x8400+m.selectedRow), Tone: ui.ToneDim},
	}
	ui.DrawModal(c, area, "INSPECTOR // RING BUFFER LANE", l.Name,
		fmt.Sprintf("Aeron & io_uring Lane Telemetry · epoch %d", m.epoch), lines, th)
}
