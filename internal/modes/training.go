package modes

import (
	"fmt"
	"math"
	"math/rand"

	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

type gpuRank struct {
	Name      string
	TPGroup   string
	FP8Util   float64
	KVCache   float64
	AllRedMs  float64
	VRAMGiB   float64
	State     string
}

type kernelProfile struct {
	Name   string
	DurUs  float64
	Share  float64
	Format string
}

type trainEvent struct {
	TS    string
	Tag   string
	Level string
	Msg   string
}

// TrainingMode simulates an LLM distributed FSDP/TP training & inference cluster console.
type TrainingMode struct {
	rng          *rand.Rand
	elapsed      float64
	tickTimer    float64
	logTimer     float64
	step         int
	epoch        int
	loss         float64
	gradNorm     float64
	lossScale    int
	lr           float64
	tokPerSec    float64
	mfu          float64
	lossSeries   []float64
	gradSeries   []float64
	ranks        []gpuRank
	kernels      []kernelProfile
	events       []trainEvent
	focusPane    int
	selectedRow  int
	inspector    bool
	incident     IncidentCycle
	liveSnap     sysinfo.Snapshot
	liveEnabled  bool
}

func NewTrainingMode() *TrainingMode {
	return &TrainingMode{}
}

func (m *TrainingMode) Meta() Meta {
	return Meta{
		Index:    "06",
		Code:     "AI // TRAINING",
		Title:    "LLM Training & Inference",
		Subtitle: "FSDP2 loss/grad telemetry, FP8/KV-Cache matrix & FlashAttn",
		Domain:   "AI / FSDP",
		TmuxWin:  "fsdp",
		Streams: []string{
			"Live training loss & gradient norm KPIs with inline single-row sparklines",
			"8-rank H100/B200 FP8 tensor utilization & KV-Cache HBM3e matrix",
			"FlashAttention-3 & FP8 GEMM CUDA kernel latency breakdown",
			"FSDP2 checkpoint shard flush, eval perplexity & grad-clip stream",
		},
		LayoutHint: []string{
			"┌────────────────────────────────────────────┐",
			"│  LOSS 1.842 ▇▆▅▄  GRAD 0.42 ▃▄▃▂  MFU 54%  │",
			"├────────────────────────┬───────────────────┤",
			"│  FP8 / KV-CACHE MATRIX │  FLASHATTN KERNEL │",
			"├────────────────────────┴───────────────────┤",
			"│  FSDP2 CHECKPOINT & OPTIMIZER STEP LOG     │",
			"└────────────────────────────────────────────┘",
		},
	}
}

func (m *TrainingMode) Init(rng *rand.Rand) {
	m.rng = rng
	m.elapsed = 0
	m.tickTimer = 0
	m.logTimer = 0
	m.step = 48210
	m.epoch = 3
	m.loss = 1.842
	m.gradNorm = 0.38
	m.lossScale = 32768
	m.lr = 1.42e-4
	m.tokPerSec = 412800
	m.mfu = 54.6
	m.focusPane = 1
	m.selectedRow = 0
	m.inspector = false
	m.incident.Init(rng)

	m.lossSeries = make([]float64, 0, 48)
	m.gradSeries = make([]float64, 0, 48)
	for i := 0; i < 32; i++ {
		baseL := 1.98 - float64(i)*0.0042 + (rng.Float64()-0.5)*0.025
		m.lossSeries = append(m.lossSeries, Clamp(baseL, 1.2, 2.8))
		m.gradSeries = append(m.gradSeries, Clamp(0.36+(rng.Float64()-0.45)*0.16, 0.12, 1.8))
	}

	m.ranks = make([]gpuRank, 8)
	for i := range m.ranks {
		m.ranks[i] = gpuRank{
			Name:     fmt.Sprintf("h100-r%02d", i),
			TPGroup:  fmt.Sprintf("tp%d/dp%d", i%4, i/4),
			FP8Util:  86.0 + rng.Float64()*11.0,
			KVCache:  62.0 + rng.Float64()*24.0,
			AllRedMs: 1.8 + rng.Float64()*1.4,
			VRAMGiB:  64.2 + rng.Float64()*11.5,
			State:    "SYNC",
		}
	}

	m.kernels = []kernelProfile{
		{"flash_attn_v3_fwd ", 1420, 0.34, "BF16"},
		{"fp8_e4m3_gemm_cutl", 1180, 0.28, "FP8 "},
		{"nccl_allreduce_rs ", 640, 0.16, "NVL4"},
		{"paged_kv_gather   ", 410, 0.10, "FP8 "},
		{"fused_rms_rope_bwd", 290, 0.07, "BF16"},
		{"adamw_8bit_step   ", 210, 0.05, "FP32"},
	}

	m.events = nil
	for i := 0; i < 10; i++ {
		m.pushEvent("INFO", "fsdp_step", fmt.Sprintf("step=%d loss=%.4f gnorm=%.3f lr=%.2e tok/s=%.1fk",
			m.step-10+i, m.loss+float64(10-i)*0.002, m.gradNorm, m.lr, m.tokPerSec/1000.0))
	}
}

func (m *TrainingMode) SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool) {
	m.liveSnap = snap
	m.liveEnabled = enabled
}

func (m *TrainingMode) CycleFocus() {
	m.focusPane = (m.focusPane + 1) % 4
}

func (m *TrainingMode) MoveSelection(delta int) {
	m.selectedRow = wrapIndex(m.selectedRow, delta, len(m.ranks))
}

func (m *TrainingMode) ToggleInspector() bool {
	m.inspector = !m.inspector
	return m.inspector
}

func (m *TrainingMode) InspectorOpen() bool {
	return m.inspector
}

func (m *TrainingMode) CloseInspector() {
	m.inspector = false
}

func (m *TrainingMode) pushEvent(lvl, tag, msg string) {
	m.events = append(m.events, trainEvent{
		TS:    TimestampNow(),
		Tag:   tag,
		Level: lvl,
		Msg:   msg,
	})
	if len(m.events) > 36 {
		m.events = m.events[len(m.events)-36:]
	}
}

func (m *TrainingMode) Update(dt float64, pace float64) {
	step := dt * pace
	m.elapsed += step
	m.tickTimer += step
	m.logTimer += step

	phase, entered := m.incident.Step(dt, m.rng, len(m.ranks))
	tIdx := m.incident.TargetIdx
	if tIdx < 0 || tIdx >= len(m.ranks) {
		tIdx = 0
	}
	if entered {
		switch phase {
		case IncidentDetect:
			m.ranks[tIdx].State = "CLIP"
			m.gradNorm = 1.48 + m.rng.Float64()*0.32
			m.pushEvent("WARN", "grad_clip", fmt.Sprintf("rank=%s gnorm=%.2f > 1.00 threshold · engaging adaptive clip", m.ranks[tIdx].Name, m.gradNorm))
		case IncidentMitigate:
			m.ranks[tIdx].State = "SCAL"
			m.lossScale = 16384
			m.pushEvent("WARN", "loss_scal", fmt.Sprintf("dynamic loss_scale backoff -> %d · FSDP2 barrier resync", m.lossScale))
		case IncidentRecover:
			m.ranks[tIdx].State = "SYNC"
			m.lossScale = 32768
			m.pushEvent("INFO", "grad_ok  ", fmt.Sprintf("rank=%s gnorm normalized (0.39) · FP8 scaling restored", m.ranks[tIdx].Name))
		}
	}

	if m.tickTimer >= 0.24 {
		m.tickTimer = 0
		m.step++

		lossDrift := -0.0004 + (m.rng.Float64()-0.48)*0.012
		if phase == IncidentDetect {
			lossDrift += 0.015
		}
		m.loss = Clamp(m.loss+lossDrift, 1.32, 2.35)
		if m.loss <= 1.35 {
			m.epoch++
			m.loss = 1.92
		}

		gnBase := 0.36 + math.Sin(m.elapsed*0.5)*0.06 + (m.rng.Float64()-0.5)*0.08
		if phase == IncidentDetect {
			gnBase = 1.42 + m.rng.Float64()*0.25
		} else if phase == IncidentMitigate {
			gnBase = 0.78 + m.rng.Float64()*0.14
		}
		m.gradNorm = Clamp(gnBase, 0.14, 1.95)
		m.lossSeries = PushSeries(m.lossSeries, m.loss, 48)
		m.gradSeries = PushSeries(m.gradSeries, m.gradNorm, 48)

		baseTok := 412000 + math.Sin(m.elapsed*0.4)*18000 + (m.rng.Float64()-0.5)*9000
		if m.liveEnabled && m.liveSnap.Available {
			baseTok = baseTok*0.8 + (280000+m.liveSnap.CPUPct*2200)*0.2
		}
		m.tokPerSec = Clamp(baseTok, 220000, 560000)
		m.mfu = Clamp(51.0+math.Sin(m.elapsed*0.3)*4.2+(m.rng.Float64()-0.5)*1.6, 42.0, 63.5)

		for i := range m.ranks {
			r := &m.ranks[i]
			r.FP8Util = Clamp(r.FP8Util+(m.rng.Float64()-0.5)*2.8, 72.0, 99.1)
			r.KVCache = Clamp(r.KVCache+(m.rng.Float64()-0.49)*1.9, 44.0, 94.5)
			r.AllRedMs = Clamp(r.AllRedMs+(m.rng.Float64()-0.5)*0.25, 0.9, 5.4)
			r.VRAMGiB = Clamp(r.VRAMGiB+(m.rng.Float64()-0.5)*0.4, 56.0, 78.6)
			if i != tIdx || phase == IncidentIdle || phase == IncidentRecover {
				r.State = "SYNC"
			}
		}

		for i := range m.kernels {
			k := &m.kernels[i]
			k.DurUs = Clamp(k.DurUs*(0.97+m.rng.Float64()*0.06), 120, 2200)
		}
	}

	if m.logTimer >= 0.55 {
		m.logTimer = 0
		pick := m.rng.Intn(4)
		switch pick {
		case 0:
			m.pushEvent("INFO", "fsdp_step", fmt.Sprintf("step=%d loss=%.4f gnorm=%.3f mfu=%.1f%% seq=8192", m.step, m.loss, m.gradNorm, m.mfu))
		case 1:
			m.pushEvent("INFO", "ckpt_save", fmt.Sprintf("async shard_%02d.safetensors 14.2GB -> nvme0n1 %.1fGB/s", m.rng.Intn(8), 5.2+m.rng.Float64()*2.4))
		case 2:
			m.pushEvent("INFO", "kv_router", fmt.Sprintf("prefix_cache hit=%.1f%% blocks_free=%d ttft=%.1fms", 84+m.rng.Float64()*12, 1200+m.rng.Intn(900), 18+m.rng.Float64()*12))
		default:
			m.pushEvent("INFO", "eval_hook", fmt.Sprintf("val_ppl=%.2f mmlu_pro=%.1f%% fp8_amax_hist=stable", math.Exp(m.loss), 74.2+m.rng.Float64()*1.8))
		}
	}
}

func (m *TrainingMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if area.W < 40 || area.H < 14 {
		return
	}

	// 1. Top 4-row LLM Training KPI Ribbon
	sumH := 4
	badge := fmt.Sprintf("STEP %d · EPOCH %d · FSDP2", m.step, m.epoch)
	if m.incident.Phase == IncidentDetect || m.incident.Phase == IncidentMitigate {
		badge = fmt.Sprintf("STEP %d · GRAD GUARD ACTIVE", m.step)
	}
	topBox := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y, W: area.W, H: sumH},
		"LLM DISTRIBUTED TRAINING // 70B-FP8", badge, th, m.focusPane == 0)
	if topBox.H >= 2 && topBox.W >= 40 {
		half := topBox.W / 2
		c.DrawText(topBox.X+1, topBox.Y, 17, fmt.Sprintf("LOSS    %6.4f", m.loss), ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
		if half > 34 {
			ui.DrawSparkline(c, topBox.X+18, topBox.Y, 14, m.lossSeries, 1.2, 2.4, th.Accent, th.Surface)
		}
		if half > 48 {
			c.DrawText(topBox.X+34, topBox.Y, 13, fmt.Sprintf("PPL %5.2f", math.Exp(m.loss)), ui.Style{Fg: th.TextDim, Bg: th.Surface})
		}

		rx := topBox.X + half + 1
		gnCol := th.Good
		if m.gradNorm > 0.95 {
			gnCol = th.Warn
		}
		c.DrawText(rx, topBox.Y, 17, fmt.Sprintf("GRAD    %6.3f", m.gradNorm), ui.Style{Fg: gnCol, Bg: th.Surface, Bold: m.gradNorm > 0.95})
		if topBox.X+topBox.W-rx > 34 {
			ui.DrawSparkline(c, topBox.X+topBox.W-15, topBox.Y, 14, m.gradSeries, 0.0, 1.8, gnCol, th.Surface)
		}

		metaLine := fmt.Sprintf("TOK/S %5.1fk   MFU %4.1f%%   LR %.2e   SCALE %d   SEQ 8192   PRECISION FP8-E4M3",
			m.tokPerSec/1000.0, m.mfu, m.lr, m.lossScale)
		if m.liveEnabled && m.liveSnap.Available {
			metaLine = fmt.Sprintf("TOK/S %5.1fk   MFU %4.1f%%   HOST CPU %4.1f%%   HOST RAM %4.1f/%4.1fG   SCALE %d",
				m.tokPerSec/1000.0, m.mfu, m.liveSnap.CPUPct, m.liveSnap.MemUsedGiB, m.liveSnap.MemTotGiB, m.lossScale)
		}
		c.DrawText(topBox.X+1, topBox.Y+1, topBox.W-2, ui.Truncate(metaLine, topBox.W-2), ui.Style{Fg: th.TextDim, Bg: th.Surface})
	}

	remH := area.H - sumH
	midH := int(float64(remH) * 0.56)
	if midH < 7 {
		midH = 7
	}
	botH := remH - midH
	leftW := int(float64(area.W) * 0.58)
	rightW := area.W - leftW - 1

	// 2. Upper-left: 8-Rank FP8 / KV-Cache Matrix (selectable)
	ul := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + sumH, W: leftW, H: midH},
		"FP8 & KV-CACHE RANK MATRIX", "8x H100 · NVLINK4", th, m.focusPane == 1)
	if ul.H >= 3 && ul.W >= 32 {
		c.DrawText(ul.X+1, ul.Y, ul.W-14, "RANK      TP/DP   FP8 UTIL     KV-CACHE", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ul.X+ul.W-1, ul.Y, "VRAM   ST", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ul.X+1, ul.Y+1, ul.W-2, th, th.Surface)

		barW := 9
		if ul.W >= 68 {
			barW = 11
		}
		for i, r := range m.ranks {
			ry := ul.Y + 2 + i
			if ry >= ul.Y+ul.H {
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
			if r.State != "SYNC" {
				stCol = th.Warn
			}
			c.DrawText(ul.X+1, ry, 9, r.Name, ui.Style{Fg: th.Text, Bg: rowBg, Bold: sel})
			c.DrawText(ul.X+11, ry, 7, r.TPGroup, ui.Style{Fg: th.TextDim, Bg: rowBg})
			if ul.X+19+barW < ul.X+ul.W-14 {
				ui.DrawBar(c, ul.X+19, ry, barW, r.FP8Util/100.0, th.AccentDim, th.Accent, th.Grid, rowBg)
			}
			kx := ul.X + 21 + barW
			if kx+barW < ul.X+ul.W-11 {
				ui.DrawBar(c, kx, ry, barW, r.KVCache/100.0, th.AccentDim, th.Accent2, th.Grid, rowBg)
			}
			c.DrawTextRight(ul.X+ul.W-1, ry, fmt.Sprintf("%4.1fG %s", r.VRAMGiB, r.State), ui.Style{Fg: stCol, Bg: rowBg, Bold: r.State != "SYNC"})
		}
	}

	// 3. Upper-right: FlashAttention & CUDA Kernel Profiler
	ur := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + sumH, W: rightW, H: midH},
		"CUDA KERNEL PROFILER", "FLASHATTN-3", th, m.focusPane == 2)
	if ur.H >= 4 && ur.W >= 24 {
		c.DrawText(ur.X+1, ur.Y, ur.W-12, "KERNEL             FMT   SHARE", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ur.X+ur.W-1, ur.Y, "TIME", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ur.X+1, ur.Y+1, ur.W-2, th, th.Surface)

		for i, k := range m.kernels {
			ry := ur.Y + 2 + i
			if ry >= ur.Y+ur.H-2 {
				break
			}
			c.DrawText(ur.X+1, ry, 18, k.Name, ui.Style{Fg: th.Text, Bg: th.Surface})
			if ur.W > 36 {
				c.DrawText(ur.X+20, ry, 4, k.Format, ui.Style{Fg: th.Accent2, Bg: th.Surface})
			}
			bx := ur.X + 25
			bw := ur.X + ur.W - bx - 9
			if bw >= 5 {
				ui.DrawBar(c, bx, ry, bw, k.Share*2.4, th.AccentDim, th.Accent, th.Grid, th.Surface)
			}
			c.DrawTextRight(ur.X+ur.W-1, ry, fmt.Sprintf("%4.0fus", k.DurUs), ui.Style{Fg: th.TextDim, Bg: th.Surface})
		}

		fy := ur.Y + ur.H - 2
		if fy > ur.Y+3 {
			ui.DrawDivider(c, ur.X+1, fy, ur.W-2, th, th.Surface)
			c.DrawText(ur.X+1, fy+1, ur.W-2, "CUDA GRAPH: CAPTURED · ALLREDUCE: RING-SHARP · ZERO-BUBBLE", ui.Style{Fg: th.TextDim, Bg: th.Surface})
		}
	}

	// 4. Bottom: FSDP Checkpoint & Optimizer Stream
	bot := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + sumH + midH, W: area.W, H: botH},
		"FSDP2 CHECKPOINT & OPTIMIZER LOG", "ASYNC SAFETENSORS", th, m.focusPane == 3)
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
			c.DrawText(bot.X+20, ry, 10, ev.Tag, ui.Style{Fg: th.Accent2, Bg: th.Surface})
			c.DrawText(bot.X+31, ry, bot.W-32, ui.Truncate(ev.Msg, bot.W-32), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	if m.inspector && len(m.ranks) > 0 {
		m.renderInspector(c, area, th)
	}
}

func (m *TrainingMode) renderInspector(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	r := m.ranks[m.selectedRow]
	stTone := ui.ToneGood
	if r.State != "SYNC" {
		stTone = ui.ToneWarn
	}
	lines := []ui.ModalLine{
		{Key: "CHECKPOINT MANIFEST", Tone: ui.ToneSection},
		{Key: "ckpt_uri", Value: fmt.Sprintf("s3://ml-ckpt-prod/llama70b-fp8/step_%06d/rank_%02d.safetensors", m.step-(m.step%500), m.selectedRow), Tone: ui.ToneAccent},
		{Key: "sharding", Value: fmt.Sprintf("FSDP2 HybridShard (%s) · DTensor ZeRO-3", r.TPGroup)},
		{Key: "tensor_util", Value: fmt.Sprintf("%.1f%% FP8-E4M3 · VRAM %.1f / 80.0 GiB HBM3e", r.FP8Util, r.VRAMGiB), Tone: ui.ToneAccent2},
		{Key: "kv_cache", Value: fmt.Sprintf("PagedAttention v3 · occupancy %.1f%% · block=16", r.KVCache)},
		{Key: "allreduce_rtt", Value: fmt.Sprintf("%.2f ms (NVSwitch 4.0 · 900 GB/s bidirectional)", r.AllRedMs)},
		{Key: "rank_state", Value: r.State, Tone: stTone},
		{Key: "OPTIMIZER & GRADIENT SNAPSHOT", Tone: ui.ToneSection},
		{Key: "loss / gnorm", Value: fmt.Sprintf("loss=%.4f  ppl=%.2f  gnorm=%.3f  loss_scale=%d", m.loss, math.Exp(m.loss), m.gradNorm, m.lossScale)},
		{Key: "flash_attn", Value: "FlashAttention-3 warp-specialized · causal=true · head_dim=128", Tone: ui.ToneDim},
		{Key: "checksum", Value: fmt.Sprintf("sha256:9f4a%04x...c82e · async_writer=verified", m.step&0xffff), Tone: ui.ToneGood},
	}
	ui.DrawModal(c, area, "INSPECTOR // TRAINING CHECKPOINT", r.Name,
		fmt.Sprintf("FSDP2 Shard Diagnostics · step %d · epoch %d", m.step, m.epoch), lines, th)
}
