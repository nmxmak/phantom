package modes

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

type lsmLevel struct {
	Level    string
	Files    int
	MaxFiles int
	SizeGB   float64
	Fill     float64
	WriteAmp float64
	State    string
}

type queryPlanNode struct {
	Depth   int
	Op      string
	Target  string
	TimeMs  float64
	Rows    int
	Buffers int
}

type dbWalEvent struct {
	TS    string
	Sub   string
	Level string
	Msg   string
}

// StorageMode simulates a distributed LSM-Tree / MVCC storage engine & query planner console.
type StorageMode struct {
	rng         *rand.Rand
	elapsed     float64
	tickTimer   float64
	logTimer    float64
	qps         []float64
	latP99      []float64
	bufHitPct   float64
	activeTxns  int
	mvccHorizon int64
	levels      []lsmLevel
	plan        []queryPlanNode
	planHash    string
	events      []dbWalEvent
	focusPane   int
	selectedRow int
	inspector   bool
	incident    IncidentCycle
	liveSnap    sysinfo.Snapshot
	liveEnabled bool
}

func NewStorageMode() *StorageMode {
	return &StorageMode{}
}

func (m *StorageMode) Meta() Meta {
	return Meta{
		Index:    "07",
		Code:     "DB // STORAGE",
		Title:    "Distributed DB & LSM Storage",
		Subtitle: "LSM-Tree L0-L4 compaction, MVCC buffer pool & EXPLAIN tree",
		Domain:   "DB / LSM",
		TmuxWin:  "rocksdb",
		Streams: []string{
			"QPS, P99 latency, Buffer Pool Hit% & MVCC horizon KPI ribbon",
			"LSM-Tree L0-L4 SSTable compaction bars & write-amplification table",
			"Live EXPLAIN ANALYZE physical query plan tree with buffer stats",
			"WAL fsync, MVCC snapshot lock & parallel compaction stream",
		},
		LayoutHint: []string{
			"┌────────────────────────────────────────────┐",
			"│  QPS 84.2k ▅▆▇  P99 1.4ms ▃▄▃  BUF 99.4%   │",
			"├────────────────────────┬───────────────────┤",
			"│  LSM-TREE L0-L4 LEVELS │  EXPLAIN ANALYZE  │",
			"├────────────────────────┴───────────────────┤",
			"│  WAL FSYNC · MVCC LOCK · COMPACTION LOG    │",
			"└────────────────────────────────────────────┘",
		},
	}
}

func (m *StorageMode) Init(rng *rand.Rand) {
	m.rng = rng
	m.elapsed = 0
	m.tickTimer = 0
	m.logTimer = 0
	m.bufHitPct = 99.42
	m.activeTxns = 184
	m.mvccHorizon = 884129040
	m.planHash = "0x7f4c9a12"
	m.focusPane = 1
	m.selectedRow = 0
	m.inspector = false
	m.incident.Init(rng)

	m.qps = make([]float64, 0, 48)
	m.latP99 = make([]float64, 0, 48)
	for i := 0; i < 32; i++ {
		t := float64(i) * 0.2
		m.qps = append(m.qps, Clamp(SmoothNoise(t, 0.4, 78, 16, rng, 3.0), 25, 118))
		m.latP99 = append(m.latP99, Clamp(SmoothNoise(t, 1.9, 1.6, 0.45, rng, 0.14), 0.5, 6.5))
	}

	m.levels = []lsmLevel{
		{"MemTbl", 2, 4, 0.51, 0.48, 1.0, "WRITE"},
		{"L0    ", 5, 12, 1.64, 0.42, 1.2, "OK   "},
		{"L1    ", 18, 32, 11.4, 0.56, 2.1, "OK   "},
		{"L2    ", 74, 128, 98.2, 0.58, 3.4, "OK   "},
		{"L3    ", 286, 512, 642.0, 0.56, 4.1, "OK   "},
		{"L4    ", 912, 1400, 3180.5, 0.65, 5.2, "OK   "},
	}

	m.plan = []queryPlanNode{
		{0, "Limit", "rows=100", 1.42, 100, 48},
		{1, "Merge Join", "cond=(o.acct_id = a.id)", 1.38, 100, 46},
		{2, "Index Scan", "orders_ts_idx (MVCC)", 0.64, 412, 24},
		{2, "LSM Seek", "accounts_pk [L0..L2]", 0.51, 100, 18},
		{3, "Bloom Probe", "fp=0.8% block_cache=HIT", 0.14, 100, 4},
		{1, "Sort", "key=(o.created_at DESC)", 0.22, 100, 0},
	}

	m.events = nil
	for i := 0; i < 10; i++ {
		m.pushEvent("INFO", "wal_sync ", fmt.Sprintf("lsn=0/%08X group_commit=%d fsync=0.%dms crc32c=ok",
			0x4A100000+i*0x400, 16+rng.Intn(48), 2+rng.Intn(7)))
	}
}

func (m *StorageMode) SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool) {
	m.liveSnap = snap
	m.liveEnabled = enabled
}

func (m *StorageMode) CycleFocus() {
	m.focusPane = (m.focusPane + 1) % 4
}

func (m *StorageMode) MoveSelection(delta int) {
	m.selectedRow = wrapIndex(m.selectedRow, delta, len(m.levels))
}

func (m *StorageMode) ToggleInspector() bool {
	m.inspector = !m.inspector
	return m.inspector
}

func (m *StorageMode) InspectorOpen() bool {
	return m.inspector
}

func (m *StorageMode) CloseInspector() {
	m.inspector = false
}

func (m *StorageMode) pushEvent(lvl, sub, msg string) {
	m.events = append(m.events, dbWalEvent{
		TS:    TimestampNow(),
		Sub:   sub,
		Level: lvl,
		Msg:   msg,
	})
	if len(m.events) > 36 {
		m.events = m.events[len(m.events)-36:]
	}
}

func (m *StorageMode) Update(dt float64, pace float64) {
	step := dt * pace
	m.elapsed += step
	m.tickTimer += step
	m.logTimer += step

	phase, entered := m.incident.Step(dt, m.rng, 1)
	if entered {
		switch phase {
		case IncidentDetect:
			m.levels[1].Files = 10
			m.levels[1].Fill = 0.86
			m.levels[1].State = "STALL"
			m.pushEvent("WARN", "lsm_stall", "L0 sstables=10/12 approaching soft stall · scheduling parallel compaction")
		case IncidentMitigate:
			m.levels[1].State = "COMP "
			m.levels[2].State = "COMP "
			m.pushEvent("WARN", "compact  ", "L0->L1 parallel merge workers=4 rate=640MB/s tombstones=14.2k")
		case IncidentRecover:
			m.levels[1].Files = 4
			m.levels[1].Fill = 0.34
			m.levels[1].State = "OK   "
			m.levels[2].State = "OK   "
			m.pushEvent("INFO", "compact  ", "L0->L1 compaction complete · write latency returned to baseline")
		}
	}

	if m.tickTimer >= 0.22 {
		m.tickTimer = 0
		qVal := Clamp(SmoothNoise(m.elapsed, 0.4, 82, 18, m.rng, 3.2), 24, 125)
		if m.liveEnabled && m.liveSnap.Available {
			qVal = Clamp(qVal*0.75+(35+m.liveSnap.CPUPct*0.85)*0.25, 20, 130)
		}
		lBase := 1.55
		if phase == IncidentDetect {
			lBase = 3.85
		} else if phase == IncidentMitigate {
			lBase = 2.45
		}
		lVal := Clamp(SmoothNoise(m.elapsed, 1.9, lBase, 0.42, m.rng, 0.16), 0.45, 7.2)
		m.qps = PushSeries(m.qps, qVal, 48)
		m.latP99 = PushSeries(m.latP99, lVal, 48)

		m.bufHitPct = Clamp(m.bufHitPct+(m.rng.Float64()-0.49)*0.06, 97.4, 99.94)
		m.activeTxns = int(Clamp(float64(m.activeTxns)+(m.rng.Float64()-0.5)*16, 64, 420))
		m.mvccHorizon += int64(42 + m.rng.Intn(190))

		for i := range m.levels {
			lv := &m.levels[i]
			if i == 1 && (phase == IncidentDetect || phase == IncidentMitigate) {
				if phase == IncidentMitigate {
					lv.Fill = Clamp(lv.Fill-0.02, 0.40, 0.88)
				}
				continue
			}
			lv.Fill = Clamp(lv.Fill+(m.rng.Float64()-0.5)*0.04, 0.14, 0.78)
			if i == 0 {
				lv.State = "WRITE"
			} else if i == 1 || i == 2 {
				if m.rng.Float64() < 0.06 {
					lv.State = "COMP "
				} else if phase == IncidentIdle {
					lv.State = "OK   "
				}
			}
		}

		for i := range m.plan {
			m.plan[i].TimeMs = Clamp(m.plan[i].TimeMs*(0.94+m.rng.Float64()*0.12), 0.05, 8.5)
		}
	}

	if m.logTimer >= 0.50 {
		m.logTimer = 0
		pick := m.rng.Intn(4)
		switch pick {
		case 0:
			m.pushEvent("INFO", "wal_sync ", fmt.Sprintf("lsn=0/%s batch=%d fsync=%.2fms io_uring=ok", RandHex(m.rng, 8), 18+m.rng.Intn(64), 0.18+m.rng.Float64()*0.65))
		case 1:
			m.pushEvent("INFO", "mvcc_gc  ", fmt.Sprintf("horizon=%d reclaimed_versions=%d lock_waits=0", m.mvccHorizon, 400+m.rng.Intn(2200)))
		case 2:
			m.pushEvent("INFO", "compact  ", fmt.Sprintf("L%d->L%d merged=%dMB bloom_bits=10 zstd_ratio=%.2fx", 1+m.rng.Intn(2), 2+m.rng.Intn(2), 64+m.rng.Intn(320), 2.4+m.rng.Float64()*1.2))
		default:
			m.planHash = "0x" + RandHex(m.rng, 8)
			m.pushEvent("INFO", "planner  ", fmt.Sprintf("plan=%s cache_hit=%.2f%% rows=%d cost=%.1f", m.planHash, m.bufHitPct, 80+m.rng.Intn(420), 12+m.rng.Float64()*48))
		}
	}
}

func (m *StorageMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if area.W < 40 || area.H < 14 {
		return
	}

	// 1. Top 4-row Storage KPI Ribbon
	sumH := 4
	curQPS := m.qps[len(m.qps)-1]
	curLat := m.latP99[len(m.latP99)-1]
	badge := fmt.Sprintf("MVCC #%d · QUORUM 3/3", m.mvccHorizon)
	if m.incident.Phase == IncidentDetect || m.incident.Phase == IncidentMitigate {
		badge = "L0 COMPACTION BACKPRESSURE"
	}
	topBox := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y, W: area.W, H: sumH},
		"DISTRIBUTED STORAGE // LSM-MVCC ENGINE", badge, th, m.focusPane == 0)
	if topBox.H >= 2 && topBox.W >= 40 {
		half := topBox.W / 2
		c.DrawText(topBox.X+1, topBox.Y, 18, fmt.Sprintf("QPS     %5.1fk/s", curQPS), ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
		if half > 36 {
			ui.DrawSparkline(c, topBox.X+20, topBox.Y, 14, m.qps, 0, 130, th.Accent, th.Surface)
		}

		rx := topBox.X + half + 1
		latCol := th.Good
		if curLat > 2.6 {
			latCol = th.Warn
		}
		c.DrawText(rx, topBox.Y, 18, fmt.Sprintf("P99 LAT %5.2f ms", curLat), ui.Style{Fg: latCol, Bg: th.Surface, Bold: curLat > 2.6})
		if topBox.X+topBox.W-rx > 34 {
			ui.DrawSparkline(c, topBox.X+topBox.W-15, topBox.Y, 14, m.latP99, 0, 7.0, latCol, th.Surface)
		}

		subLine := fmt.Sprintf("BUF POOL HIT %5.2f%%   ACTIVE TXNS %d   WAL SYNC io_uring   LOCK WAITS 0   ZSTD L3",
			m.bufHitPct, m.activeTxns)
		if m.liveEnabled && m.liveSnap.Available {
			subLine = fmt.Sprintf("BUF HIT %5.2f%%   TXNS %d   HOST MEM %4.1f/%4.1fG (%2.0f%%)   LOAD %.2f",
				m.bufHitPct, m.activeTxns, m.liveSnap.MemUsedGiB, m.liveSnap.MemTotGiB, m.liveSnap.MemPct, m.liveSnap.Load1)
		}
		c.DrawText(topBox.X+1, topBox.Y+1, topBox.W-2, ui.Truncate(subLine, topBox.W-2), ui.Style{Fg: th.TextDim, Bg: th.Surface})
	}

	remH := area.H - sumH
	midH := int(float64(remH) * 0.56)
	if midH < 7 {
		midH = 7
	}
	botH := remH - midH
	leftW := int(float64(area.W) * 0.54)
	rightW := area.W - leftW - 1

	// 2. Upper-left: LSM-Tree L0-L4 Compaction Matrix (selectable)
	ul := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + sumH, W: leftW, H: midH},
		"LSM-TREE COMPACTION LEVELS", "ROCKS-ENGINE", th, m.focusPane == 1)
	if ul.H >= 3 && ul.W >= 32 {
		c.DrawText(ul.X+1, ul.Y, ul.W-14, "LVL    SST      SIZE     OCCUPANCY", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ul.X+ul.W-1, ul.Y, "AMP   ST", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ul.X+1, ul.Y+1, ul.W-2, th, th.Surface)

		for i, lv := range m.levels {
			ry := ul.Y + 2 + i
			if ry >= ul.Y+ul.H-2 {
				break
			}
			sel := i == m.selectedRow
			rowBg := th.Surface
			if sel {
				rowBg = th.SurfaceHi
				c.FillRect(ui.Rect{X: ul.X, Y: ry, W: ul.W, H: 1}, ' ', ui.Style{Fg: th.Text, Bg: rowBg})
				c.SetCell(ul.X, ry, '▍', ui.Style{Fg: th.Accent, Bg: rowBg})
			}

			stCol := th.Good
			barEnd := th.Accent
			if lv.State == "STALL" || lv.State == "COMP " {
				stCol = th.Warn
				barEnd = th.Warn
			} else if lv.State == "WRITE" {
				stCol = th.Accent2
			}
			c.DrawText(ul.X+1, ry, 6, lv.Level, ui.Style{Fg: th.Text, Bg: rowBg, Bold: sel})
			c.DrawText(ul.X+8, ry, 8, fmt.Sprintf("%3d/%-4d", lv.Files, lv.MaxFiles), ui.Style{Fg: th.TextDim, Bg: rowBg})
			c.DrawText(ul.X+17, ry, 8, fmt.Sprintf("%6.1fG", lv.SizeGB), ui.Style{Fg: th.Text, Bg: rowBg})

			bx := ul.X + 26
			bw := ul.X + ul.W - bx - 12
			if bw >= 5 {
				ui.DrawBar(c, bx, ry, bw, lv.Fill, th.AccentDim, barEnd, th.Grid, rowBg)
			}
			c.DrawTextRight(ul.X+ul.W-1, ry, fmt.Sprintf("%3.1fx %s", lv.WriteAmp, lv.State), ui.Style{Fg: stCol, Bg: rowBg, Bold: lv.State == "STALL"})
		}

		fy := ul.Y + ul.H - 2
		if fy > ul.Y+3 {
			ui.DrawDivider(c, ul.X+1, fy, ul.W-2, th, th.Surface)
			c.DrawText(ul.X+1, fy+1, ul.W-2, "BLOCK CACHE 64.0 GiB · BLOOM 10b/KEY · DIRECT I/O ENABLED", ui.Style{Fg: th.TextDim, Bg: th.Surface})
		}
	}

	// 3. Upper-right: Live EXPLAIN ANALYZE Query Execution Tree
	ur := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + sumH, W: rightW, H: midH},
		"EXPLAIN ANALYZE // PLAN TREE", m.planHash, th, m.focusPane == 2)
	if ur.H >= 4 && ur.W >= 24 {
		c.DrawText(ur.X+1, ur.Y, ur.W-12, "OPERATOR / TARGET", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ur.X+ur.W-1, ur.Y, "TIME  ROWS", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ur.X+1, ur.Y+1, ur.W-2, th, th.Surface)

		for i, nd := range m.plan {
			ry := ur.Y + 2 + i
			if ry >= ur.Y+ur.H-2 {
				break
			}
			indent := ""
			if nd.Depth > 0 {
				for d := 1; d < nd.Depth; d++ {
					indent += "  "
				}
				indent += "└─"
			}
			label := indent + nd.Op
			if ur.W > 42 {
				label += " " + nd.Target
			}
			opCol := th.Text
			if nd.Depth == 0 {
				opCol = th.Accent
			} else if nd.Op == "LSM Seek" || nd.Op == "Index Scan" {
				opCol = th.Accent2
			}
			c.DrawText(ur.X+1, ry, ur.W-14, ui.Truncate(label, ur.W-14), ui.Style{Fg: opCol, Bg: th.Surface, Bold: nd.Depth == 0})
			tCol := th.Good
			if nd.TimeMs > 1.2 {
				tCol = th.Text
			}
			c.DrawTextRight(ur.X+ur.W-1, ry, fmt.Sprintf("%4.2fms %3d", nd.TimeMs, nd.Rows), ui.Style{Fg: tCol, Bg: th.Surface})
		}

		fy := ur.Y + ur.H - 2
		if fy > ur.Y+3 {
			ui.DrawDivider(c, ur.X+1, fy, ur.W-2, th, th.Surface)
			c.DrawText(ur.X+1, fy+1, ur.W-2, fmt.Sprintf("BUFFERS: shared hit=48 read=0 · MVCC SNAPSHOT ISO=REPEATABLE", ), ui.Style{Fg: th.TextDim, Bg: th.Surface})
		}
	}

	// 4. Bottom: WAL / MVCC Lock & Compaction Stream
	bot := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + sumH + midH, W: area.W, H: botH},
		"WAL / MVCC LOCK & COMPACTION STREAM", "SERIALIZABLE-OK", th, m.focusPane == 3)
	if bot.H >= 1 && bot.W >= 24 {
		start := len(m.events) - bot.H
		if start < 0 {
			start = 0
		}
		for i, ev := range m.events[start:] {
			ry := bot.Y + i
			if ry >= bot.Y+bot.H {
				break
			}
			c.DrawText(bot.X+1, ry, 12, ev.TS, ui.Style{Fg: th.Muted, Bg: th.Surface})
			lvlCol := th.Good
			if ev.Level == "WARN" {
				lvlCol = th.Warn
			}
			c.DrawText(bot.X+14, ry, 5, ev.Level, ui.Style{Fg: lvlCol, Bg: th.Surface, Bold: ev.Level == "WARN"})
			c.DrawText(bot.X+20, ry, 10, ev.Sub, ui.Style{Fg: th.Accent2, Bg: th.Surface})
			c.DrawText(bot.X+31, ry, bot.W-32, ui.Truncate(ev.Msg, bot.W-32), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	if m.inspector && len(m.levels) > 0 {
		m.renderInspector(c, area, th)
	}
}

func (m *StorageMode) renderInspector(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	lv := m.levels[m.selectedRow]
	lvName := strings.TrimSpace(lv.Level)
	lvState := strings.TrimSpace(lv.State)
	stTone := ui.ToneGood
	if lvState == "STALL" || lvState == "COMP" {
		stTone = ui.ToneWarn
	}
	lines := []ui.ModalLine{
		{Key: "LSM LEVEL & SSTABLE METADATA", Tone: ui.ToneSection},
		{Key: "level / files", Value: fmt.Sprintf("%s · %d / %d SSTables (%.2f GiB total)", lvName, lv.Files, lv.MaxFiles, lv.SizeGB), Tone: ui.ToneAccent},
		{Key: "compaction", Value: fmt.Sprintf("state=%s · write_amp=%.1fx · zstd_dict=v4", lvState, lv.WriteAmp), Tone: stTone},
		{Key: "key_range", Value: fmt.Sprintf("[acct:00000000 .. acct:%08x] · bloom_fp=0.81%%", int(math.Abs(float64(m.mvccHorizon&0xffffffff)))), Tone: ui.ToneAccent2},
		{Key: "mvcc_horizon", Value: fmt.Sprintf("txid=%d · active_txns=%d · dead_tuples=0.12%%", m.mvccHorizon, m.activeTxns)},
		{Key: "ACTIVE EXPLAIN (ANALYZE, BUFFERS)", Tone: ui.ToneSection},
		{Key: "plan_hash", Value: fmt.Sprintf("%s · exec=%.2fms · shared_hit=48 read=0", m.planHash, m.plan[0].TimeMs), Tone: ui.ToneGood},
		{Key: "operator_0", Value: "-> Limit (actual=1.42ms rows=100 loops=1)", Tone: ui.ToneDim},
		{Key: "operator_1", Value: "   -> Merge Join (o.acct_id = a.id) buffers=hit:46", Tone: ui.ToneDim},
		{Key: "operator_2", Value: "      -> LSM Seek on accounts_pk [L0..L2] bloom=HIT", Tone: ui.ToneDim},
	}
	ui.DrawModal(c, area, "INSPECTOR // QUERY PLAN & LSM", lvName,
		fmt.Sprintf("Storage Engine Diagnostics · Buffer Hit %.2f%%", m.bufHitPct), lines, th)
}
