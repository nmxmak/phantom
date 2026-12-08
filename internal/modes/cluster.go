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

type clusterNode struct {
	Name   string
	Role   string
	CPU    float64
	VRAM   float64
	Temp   float64
	Jobs   int
	Status string
}

type clusterWorkload struct {
	Pod     string
	Node    string
	CPU     float64
	VRAMGiB float64
	Threads int
	State   string
	AgeSec  int
}

type clusterLog struct {
	TS    string
	Sub   string
	Level string
	Msg   string
}

type meshService struct {
	Name   string
	RPS    float64
	P99    float64
	Shards string
}

// ClusterMode simulates a distributed compute / ML-ops / Kubernetes eBPF telemetry console.
type ClusterMode struct {
	rng         *rand.Rand
	elapsed     float64
	logTimer    float64
	waveTimer   float64
	compute     []float64
	fabric      []float64
	nodes       []clusterNode
	workloads   []clusterWorkload
	services    []meshService
	logs        []clusterLog
	raftTerm    int
	raftIdx     int64
	focusPane   int
	selectedRow int
	inspector   bool
	incident    IncidentCycle
	liveSnap    sysinfo.Snapshot
	liveEnabled bool
}

func NewClusterMode() *ClusterMode {
	return &ClusterMode{}
}

func (m *ClusterMode) Meta() Meta {
	return Meta{
		Index:    "01",
		Code:     "SYS // CLUSTER",
		Title:    "Cluster & Neural Telemetry",
		Subtitle: "Kubernetes workload scheduler, GPU node matrix & eBPF trace",
		Domain:   "INFRA / ML-OPS",
		TmuxWin:  "k9s",
		Streams: []string{
			"Compact cluster KPI ribbon with inline compute & NVLink sparklines",
			"Live Kubernetes / tensor workload scheduler table (k9s-style)",
			"8-node GPU cluster matrix with fractional CPU/VRAM/thermal bars",
			"eBPF kernel scheduler trace & service mesh RPC latency table",
		},
		LayoutHint: []string{
			"┌────────────────────────────────────────────┐",
			"│  COMPUTE BAR ▅▆▇  NVLINK BAR ▄▆▇  RAFT IDX │",
			"├────────────────────────┬───────────────────┤",
			"│  ACTIVE POD WORKLOADS  │  NODE MATRIX x8   │",
			"├────────────────────────┼───────────────────┤",
			"│  eBPF KERNEL TRACE LOG │  RPC MESH & RAFT  │",
			"└────────────────────────┴───────────────────┘",
		},
	}
}

func (m *ClusterMode) Init(rng *rand.Rand) {
	m.rng = rng
	m.elapsed = 0
	m.logTimer = 0
	m.waveTimer = 0
	m.raftTerm = 418
	m.raftIdx = 9284102
	m.focusPane = 1
	m.selectedRow = 0
	m.inspector = false
	m.incident.Init(rng)

	m.compute = make([]float64, 0, 48)
	m.fabric = make([]float64, 0, 48)
	for i := 0; i < 32; i++ {
		t := float64(i) * 0.2
		m.compute = append(m.compute, Clamp(SmoothNoise(t, 0.3, 68, 15, rng, 3.2), 18, 97))
		m.fabric = append(m.fabric, Clamp(SmoothNoise(t, 1.8, 52, 16, rng, 2.8), 14, 92))
	}

	nodeSpecs := []struct{ name, role string }{
		{"gpu-ap-01", "tensor"},
		{"gpu-ap-02", "tensor"},
		{"gpu-ap-03", "tensor"},
		{"gpu-ap-04", "infer "},
		{"gpu-ap-05", "infer "},
		{"gpu-ap-06", "kv-mem"},
		{"ctl-ap-01", "etcd  "},
		{"ctl-ap-02", "sched "},
	}
	m.nodes = make([]clusterNode, len(nodeSpecs))
	for i, ns := range nodeSpecs {
		cpu := 42 + rng.Float64()*44
		vram := 48 + rng.Float64()*40
		if ns.role == "etcd  " || ns.role == "sched " {
			cpu = 16 + rng.Float64()*22
			vram = 20 + rng.Float64()*18
		}
		m.nodes[i] = clusterNode{
			Name:   ns.name,
			Role:   ns.role,
			CPU:    cpu,
			VRAM:   vram,
			Temp:   52 + vram*0.28 + rng.Float64()*4,
			Jobs:   2 + rng.Intn(14),
			Status: "SYNC",
		}
	}

	podPrefixes := []string{
		"infer-router-7f", "tensor-shard-0a", "kv-ring-sync-2c", "embed-batch-9e",
		"feature-pipe-4b", "raft-coord-01  ", "xdp-collector  ", "weights-mount  ",
		"grad-allred-8d ", "eval-harness-3a",
	}
	m.workloads = make([]clusterWorkload, len(podPrefixes))
	for i, p := range podPrefixes {
		m.workloads[i] = clusterWorkload{
			Pod:     p,
			Node:    m.nodes[i%len(m.nodes)].Name,
			CPU:     12 + rng.Float64()*76,
			VRAMGiB: 2.4 + rng.Float64()*44.0,
			Threads: 8 + rng.Intn(56),
			State:   "RUN ",
			AgeSec:  120 + rng.Intn(8400),
		}
	}

	m.services = []meshService{
		{"tensor-router.v2", 14280, 1.42, "16/16"},
		{"kv-cache-ring", 48920, 0.68, "32/32"},
		{"feature-ingest", 21450, 2.15, "12/12"},
		{"model-weights-fs", 6840, 3.84, "08/08"},
		{"raft-coordinator", 3190, 0.91, "05/05"},
		{"telemetry-sink", 33110, 1.12, "16/16"},
	}

	m.logs = nil
	for i := 0; i < 12; i++ {
		m.pushLog()
	}
}

func (m *ClusterMode) SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool) {
	m.liveSnap = snap
	m.liveEnabled = enabled
}

func (m *ClusterMode) CycleFocus() {
	m.focusPane = (m.focusPane + 1) % 5
}

func (m *ClusterMode) MoveSelection(delta int) {
	m.selectedRow = wrapIndex(m.selectedRow, delta, len(m.workloads))
}

func (m *ClusterMode) ToggleInspector() bool {
	m.inspector = !m.inspector
	return m.inspector
}

func (m *ClusterMode) InspectorOpen() bool {
	return m.inspector
}

func (m *ClusterMode) CloseInspector() {
	m.inspector = false
}

func (m *ClusterMode) pushCustomLog(sub, lvl, msg string) {
	m.raftIdx += int64(2 + m.rng.Intn(14))
	m.logs = append(m.logs, clusterLog{
		TS:    TimestampNow(),
		Sub:   sub,
		Level: lvl,
		Msg:   msg,
	})
	if len(m.logs) > 40 {
		m.logs = m.logs[len(m.logs)-40:]
	}
}

func (m *ClusterMode) pushLog() {
	rng := m.rng
	node := m.nodes[rng.Intn(len(m.nodes))].Name
	templates := []struct {
		sub, lvl, msg string
	}{
		{"sched_bpf", "INFO", fmt.Sprintf("rebalance pod=infer-%s -> %s latency=%.2fms numa=0", RandHex(rng, 4), node, 0.18+rng.Float64()*0.9)},
		{"nvlink   ", "INFO", fmt.Sprintf("allreduce ring_id=%02d bw=%.1fGB/s crc=ok peers=8", rng.Intn(16), 310+rng.Float64()*145)},
		{"etcd_raft", "INFO", fmt.Sprintf("commit term=%d idx=%d fsync=%.2fms quorum=5/5", m.raftTerm, m.raftIdx, 0.35+rng.Float64()*1.1)},
		{"cgroup_v2", "INFO", fmt.Sprintf("mem.high probe %s reclaim=%dMB psi_some=%.2f%%", node, 12+rng.Intn(180), rng.Float64()*1.4)},
		{"kube_mesh", "INFO", fmt.Sprintf("xds snapshot v%d acked endpoints=128 delta=%dms", 1040+rng.Intn(900), 4+rng.Intn(19))},
		{"cuda_ctx ", "INFO", fmt.Sprintf("graph capture shard=%d streams=64 alloc=%.2fGiB", rng.Intn(8), 4.2+rng.Float64()*18.5)},
		{"thermal  ", "WARN", fmt.Sprintf("%s sm_clock throttle guard temp=%.1fC fan=%d%%", node, 74+rng.Float64()*5.5, 62+rng.Intn(18))},
		{"ebpf_xdp ", "INFO", fmt.Sprintf("zero-copy rx_queue=%d pps=%dk drops=0", rng.Intn(16), 180+rng.Intn(240))},
	}
	pick := templates[rng.Intn(len(templates))]
	if pick.lvl == "WARN" && rng.Float64() < 0.78 {
		pick = templates[rng.Intn(6)]
	}
	m.pushCustomLog(pick.sub, pick.lvl, pick.msg)
}

func (m *ClusterMode) Update(dt float64, pace float64) {
	m.elapsed += dt * pace
	m.waveTimer += dt * pace
	m.logTimer += dt * pace

	// Organic thermal drift -> pod drain -> cool recovery (every 2-4m)
	phase, entered := m.incident.Step(dt, m.rng, 6)
	tIdx := m.incident.TargetIdx
	if tIdx < 0 || tIdx >= len(m.nodes) {
		tIdx = 0
	}
	peerIdx := (tIdx + 1) % 6
	if entered {
		switch phase {
		case IncidentDetect:
			m.nodes[tIdx].Status = "WARM"
			m.nodes[tIdx].Temp = 81.4
			m.pushCustomLog("thermal  ", "WARN", fmt.Sprintf("%s junction=81.4C (WARM) · marking soft cordon", m.nodes[tIdx].Name))
		case IncidentMitigate:
			m.nodes[tIdx].Status = "DRAN"
			for i := range m.workloads {
				if m.workloads[i].Node == m.nodes[tIdx].Name {
					m.workloads[i].Node = m.nodes[peerIdx].Name
					m.workloads[i].State = "MIGR"
					m.pushCustomLog("sched_bpf", "WARN", fmt.Sprintf("evict %s %s -> %s (thermal balance)", strings.TrimSpace(m.workloads[i].Pod), m.nodes[tIdx].Name, m.nodes[peerIdx].Name))
					break
				}
			}
		case IncidentRecover:
			m.nodes[tIdx].Status = "SYNC"
			m.nodes[tIdx].Temp = 64.2
			for i := range m.workloads {
				if m.workloads[i].State == "MIGR" {
					m.workloads[i].State = "RUN "
				}
			}
			m.pushCustomLog("thermal  ", "INFO", fmt.Sprintf("%s cooled to 64.2C · uncordoned status=SYNC", m.nodes[tIdx].Name))
		}
	}

	if m.waveTimer >= 0.22 {
		m.waveTimer = 0
		cVal := Clamp(SmoothNoise(m.elapsed, 0.3, 68, 16, m.rng, 3.0), 15, 98)
		fVal := Clamp(SmoothNoise(m.elapsed, 1.8, 52, 18, m.rng, 2.8), 12, 95)
		if m.liveEnabled && m.liveSnap.Available {
			cVal = Clamp(cVal*0.35+m.liveSnap.CPUPct*0.65, 2, 99)
		}
		m.compute = PushSeries(m.compute, cVal, 48)
		m.fabric = PushSeries(m.fabric, fVal, 48)

		for i := range m.nodes {
			n := &m.nodes[i]
			targetCPU := Clamp(n.CPU+(m.rng.Float64()-0.49)*4.8, 12, 97)
			if n.Role == "etcd  " || n.Role == "sched " {
				targetCPU = Clamp(n.CPU+(m.rng.Float64()-0.5)*2.8, 10, 48)
			}
			n.CPU = n.CPU*0.72 + targetCPU*0.28
			n.VRAM = Clamp(n.VRAM+(m.rng.Float64()-0.5)*1.2, 18, 96)
			if i == tIdx && phase == IncidentDetect {
				n.Temp = Clamp(n.Temp+0.15, 79.2, 83.4)
				n.Status = "WARM"
			} else if i == tIdx && phase == IncidentMitigate {
				n.Temp = Clamp(n.Temp-0.35, 68.0, 82.0)
				n.Status = "DRAN"
			} else {
				n.Temp = 48 + n.VRAM*0.30 + math.Sin(m.elapsed*0.4+float64(i))*1.2
				if n.Temp > 78.5 {
					n.Status = "WARM"
				} else {
					n.Status = "SYNC"
				}
			}
		}

		for i := range m.workloads {
			w := &m.workloads[i]
			w.CPU = Clamp(w.CPU+(m.rng.Float64()-0.5)*4.2, 3.5, 96.0)
			w.VRAMGiB = Clamp(w.VRAMGiB+(m.rng.Float64()-0.5)*0.6, 1.2, 78.0)
			if w.State != "MIGR" && m.rng.Float64() < 0.04 {
				if w.State == "RUN " {
					w.State = "SYNC"
				} else {
					w.State = "RUN "
				}
			}
		}

		for i := range m.services {
			s := &m.services[i]
			s.RPS = Clamp(s.RPS*(0.98+m.rng.Float64()*0.04), 800, 95000)
			s.P99 = Clamp(s.P99+(m.rng.Float64()-0.5)*0.16, 0.32, 9.5)
		}
	}

	nextLog := 0.30 + m.rng.Float64()*0.38
	if m.logTimer >= nextLog {
		m.logTimer = 0
		m.pushLog()
	}
}

func (m *ClusterMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if area.W < 40 || area.H < 14 {
		return
	}

	// 1. Compact 4-row Cluster KPI & Sparkline Ribbon
	sumH := 4
	curC := m.compute[len(m.compute)-1]
	curF := m.fabric[len(m.fabric)-1]
	sumBadge := fmt.Sprintf("RAFT #%d · 8/8 ONLINE", m.raftIdx)
	if m.incident.Phase == IncidentDetect || m.incident.Phase == IncidentMitigate {
		sumBadge = fmt.Sprintf("THERMAL REBALANCE · %s", m.nodes[m.incident.TargetIdx].Name)
	}
	sumBox := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y, W: area.W, H: sumH},
		"CLUSTER SUMMARY // prod-ap-east-01", sumBadge, th, m.focusPane == 0)
	if sumBox.H >= 2 && sumBox.W >= 40 {
		half := sumBox.W / 2
		c.DrawText(sumBox.X+1, sumBox.Y, 8, "COMPUTE", ui.Style{Fg: th.TextDim, Bg: th.Surface})
		barW := half - 36
		if barW < 8 {
			barW = 8
		}
		ui.DrawBar(c, sumBox.X+9, sumBox.Y, barW, curC/100.0, th.AccentDim, th.Accent, th.Grid, th.Surface)
		c.DrawText(sumBox.X+10+barW, sumBox.Y, 6, fmt.Sprintf("%4.1f%%", curC), ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
		if sumBox.X+17+barW+12 <= sumBox.X+half-1 {
			ui.DrawSparkline(c, sumBox.X+17+barW, sumBox.Y, 12, m.compute, 0, 100, th.Accent, th.Surface)
		}

		rx := sumBox.X + half + 1
		c.DrawText(rx, sumBox.Y, 8, "NVLINK ", ui.Style{Fg: th.TextDim, Bg: th.Surface})
		ui.DrawBar(c, rx+8, sumBox.Y, barW, curF/100.0, th.AccentDim, th.Accent2, th.Grid, th.Surface)
		c.DrawText(rx+9+barW, sumBox.Y, 9, fmt.Sprintf("%3.0f GB/s", curF*4.8), ui.Style{Fg: th.Accent2, Bg: th.Surface, Bold: true})
		if rx+18+barW+12 <= sumBox.X+sumBox.W-1 {
			ui.DrawSparkline(c, sumBox.X+sumBox.W-13, sumBox.Y, 12, m.fabric, 0, 100, th.Accent2, th.Surface)
		}

		kpiLine := fmt.Sprintf("MEM 1.84/2.00 TiB   PODS 124/128   SCHED eBPF-FIFO   AVG %.1f%%   PEAK %.1f%%   QUORUM 5/5", Mean(m.compute), Peak(m.compute))
		if m.liveEnabled && m.liveSnap.Available {
			kpiLine = fmt.Sprintf("HOST MEM %4.1f/%4.1f GiB (%2.0f%%)   LOAD %.2f/%.2f   PODS 124/128   AVG %.1f%%   QUORUM 5/5",
				m.liveSnap.MemUsedGiB, m.liveSnap.MemTotGiB, m.liveSnap.MemPct, m.liveSnap.Load1, m.liveSnap.Load5, Mean(m.compute))
		}
		c.DrawText(sumBox.X+1, sumBox.Y+1, sumBox.W-2, ui.Truncate(kpiLine, sumBox.W-2), ui.Style{Fg: th.TextDim, Bg: th.Surface})
	}

	remH := area.H - sumH
	midH := int(float64(remH) * 0.54)
	if midH < 7 {
		midH = 7
	}
	botH := remH - midH
	leftW := int(float64(area.W) * 0.56)
	if leftW < 30 {
		leftW = area.W / 2
	}
	rightW := area.W - leftW - 1

	// 2. Upper-left: Active Kubernetes / Tensor Workload Table (selectable)
	ul := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + sumH, W: leftW, H: midH},
		"ACTIVE WORKLOADS // K8S SCHEDULER", fmt.Sprintf("%d PODS", len(m.workloads)), th, m.focusPane == 1)
	if ul.H >= 3 && ul.W >= 32 {
		c.DrawText(ul.X+1, ul.Y, ul.W-10, "WORKLOAD         NODE       CPU%    VRAM     THR", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ul.X+ul.W-1, ul.Y, "STATE", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ul.X+1, ul.Y+1, ul.W-2, th, th.Surface)

		for i, w := range m.workloads {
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
			if w.State == "SYNC" {
				stCol = th.Accent
			} else if w.State == "MIGR" {
				stCol = th.Warn
			}
			c.DrawText(ul.X+1, ry, 16, ui.PadRight(w.Pod, 16), ui.Style{Fg: th.Text, Bg: rowBg, Bold: sel})
			c.DrawText(ul.X+18, ry, 9, w.Node, ui.Style{Fg: th.TextDim, Bg: rowBg})
			cpuCol := th.Text
			if w.CPU > 80 {
				cpuCol = th.Accent
			}
			c.DrawText(ul.X+28, ry, 6, fmt.Sprintf("%5.1f", w.CPU), ui.Style{Fg: cpuCol, Bg: rowBg})
			c.DrawText(ul.X+36, ry, 8, fmt.Sprintf("%5.1fG", w.VRAMGiB), ui.Style{Fg: th.Accent2, Bg: rowBg})
			if ul.W > 52 {
				c.DrawText(ul.X+46, ry, 4, fmt.Sprintf("%3d", w.Threads), ui.Style{Fg: th.TextDim, Bg: rowBg})
			}
			c.DrawTextRight(ul.X+ul.W-1, ry, w.State, ui.Style{Fg: stCol, Bg: rowBg, Bold: w.State != "RUN "})
		}
	}

	// 3. Upper-right: Node Matrix
	ur := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + sumH, W: rightW, H: midH},
		"NODE MATRIX", "8 ACTIVE", th, m.focusPane == 2)
	if ur.H >= 3 && ur.W >= 20 {
		c.DrawText(ur.X+1, ur.Y, ur.W-12, "NODE       CPU        VRAM", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ur.X+ur.W-1, ur.Y, "TEMP   ST", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ur.X+1, ur.Y+1, ur.W-2, th, th.Surface)

		barW := 8
		if ur.W >= 54 {
			barW = 11
		}
		for i, n := range m.nodes {
			ry := ur.Y + 2 + i
			if ry >= ur.Y+ur.H {
				break
			}
			dotCol := th.Good
			if n.Status == "WARM" || n.Status == "DRAN" {
				dotCol = th.Warn
			}
			c.SetCell(ur.X+1, ry, '●', ui.Style{Fg: dotCol, Bg: th.Surface})
			c.DrawText(ur.X+3, ry, 9, n.Name, ui.Style{Fg: th.Text, Bg: th.Surface})

			bx := ur.X + 13
			if bx+barW < ur.X+ur.W-10 {
				ui.DrawBar(c, bx, ry, barW, n.CPU/100.0, th.AccentDim, th.Accent, th.Grid, th.Surface)
			}
			vx := bx + barW + 2
			if vx+barW < ur.X+ur.W-8 {
				ui.DrawBar(c, vx, ry, barW, n.VRAM/100.0, th.AccentDim, th.Accent2, th.Grid, th.Surface)
			}

			tempCol := th.TextDim
			if n.Temp > 77 || n.Status == "DRAN" {
				tempCol = th.Warn
			}
			c.DrawTextRight(ur.X+ur.W-1, ry, fmt.Sprintf("%4.1fC %s", n.Temp, n.Status), ui.Style{Fg: tempCol, Bg: th.Surface, Bold: n.Status == "DRAN"})
		}
	}

	// 4. Lower-left: eBPF & Scheduler Log Stream
	ll := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + sumH + midH, W: leftW, H: botH},
		"KERNEL // eBPF SCHEDULER STREAM", "LIVE TRACE", th, m.focusPane == 3)
	if ll.H >= 2 && ll.W >= 20 {
		start := len(m.logs) - ll.H
		if start < 0 {
			start = 0
		}
		for i, entry := range m.logs[start:] {
			ry := ll.Y + i
			if ry >= ll.Y+ll.H {
				break
			}
			c.DrawText(ll.X+1, ry, 12, entry.TS, ui.Style{Fg: th.Muted, Bg: th.Surface})
			c.DrawText(ll.X+14, ry, 10, entry.Sub, ui.Style{Fg: th.Accent2, Bg: th.Surface})
			lvlCol := th.Good
			if entry.Level == "WARN" {
				lvlCol = th.Warn
			}
			c.DrawText(ll.X+24, ry, 5, entry.Level, ui.Style{Fg: lvlCol, Bg: th.Surface, Bold: entry.Level == "WARN"})
			c.DrawText(ll.X+30, ry, ll.W-31, ui.Truncate(entry.Msg, ll.W-31), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	// 5. Lower-right: Service Mesh RPC Latency
	lr := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + sumH + midH, W: rightW, H: botH},
		"SERVICE MESH // RPC", fmt.Sprintf("TERM %d", m.raftTerm), th, m.focusPane == 4)
	if lr.H >= 3 && lr.W >= 20 {
		c.DrawText(lr.X+1, lr.Y, lr.W-10, "SERVICE             RPS      P99", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(lr.X+lr.W-1, lr.Y, "SHARDS", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, lr.X+1, lr.Y+1, lr.W-2, th, th.Surface)
		for i, s := range m.services {
			ry := lr.Y + 2 + i
			if ry >= lr.Y+lr.H {
				break
			}
			c.DrawText(lr.X+1, ry, 18, s.Name, ui.Style{Fg: th.Text, Bg: th.Surface})
			c.DrawText(lr.X+20, ry, 9, fmt.Sprintf("%6.0f/s", s.RPS), ui.Style{Fg: th.Accent, Bg: th.Surface})
			p99Col := th.Good
			if s.P99 > 3.0 {
				p99Col = th.Warn
			}
			c.DrawText(lr.X+29, ry, 8, fmt.Sprintf("%4.2fms", s.P99), ui.Style{Fg: p99Col, Bg: th.Surface})
			c.DrawTextRight(lr.X+lr.W-1, ry, s.Shards, ui.Style{Fg: th.TextDim, Bg: th.Surface})
		}
	}

	if m.inspector && len(m.workloads) > 0 {
		m.renderInspector(c, area, th)
	}
}

func (m *ClusterMode) renderInspector(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	w := m.workloads[m.selectedRow]
	podName := strings.TrimSpace(w.Pod)
	stTone := ui.ToneGood
	if w.State == "MIGR" {
		stTone = ui.ToneWarn
	}
	lines := []ui.ModalLine{
		{Key: "apiVersion: v1 / kind: Pod", Tone: ui.ToneSection},
		{Key: "metadata.name", Value: podName, Tone: ui.ToneAccent},
		{Key: "namespace", Value: "prod-ml-inference · qos=Guaranteed"},
		{Key: "spec.nodeName", Value: fmt.Sprintf("%s · numa_node=0 · cgroup=v2", w.Node), Tone: ui.ToneAccent2},
		{Key: "image", Value: fmt.Sprintf("registry.internal/core/%s:v3.14.2-cuda12.6", podName), Tone: ui.ToneDim},
		{Key: "resources.use", Value: fmt.Sprintf("cpu=%.1f%% · vram=%.1f GiB · threads=%d", w.CPU, w.VRAMGiB, w.Threads)},
		{Key: "status.phase", Value: fmt.Sprintf("%s · restarts=0 · age=%dm%02ds", strings.TrimSpace(w.State), w.AgeSec/60, w.AgeSec%60), Tone: stTone},
		{Key: "EBPF & MESH ATTACHMENTS", Tone: ui.ToneSection},
		{Key: "cilium_bpf", Value: fmt.Sprintf("prog_id=%d · xdp_mode=native · mtls=SPIFFE-VALID", 1840+m.selectedRow*7), Tone: ui.ToneGood},
		{Key: "raft_commit", Value: fmt.Sprintf("term=%d idx=%d · readiness=200 OK (0.4ms)", m.raftTerm, m.raftIdx), Tone: ui.ToneDim},
	}
	ui.DrawModal(c, area, "INSPECTOR // POD YAML", podName,
		fmt.Sprintf("kubectl describe pod/%s -n prod-ml-inference", podName), lines, th)
}
