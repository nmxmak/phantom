package modes

import (
	"fmt"
	"math/rand"
	"strings"

	"phantom/internal/theme"
	"phantom/internal/ui"
)

type netFlow struct {
	Src    string
	Dst    string
	Proto  string
	Cipher string
	Rate   float64
	RTT    float64
	State  string
}

type bgpPeer struct {
	ASN      string
	Name     string
	Prefixes int
	RTT      float64
	RPKI     string
}

type hexRow struct {
	Offset int
	Bytes  [16]byte
	Tag    string
}

type xdpEvent struct {
	TS    string
	Rule  string
	Score float64
	Msg   string
}

// NetflowMode simulates a deep packet inspection, TLS/QUIC telemetry & eBPF XDP console.
type NetflowMode struct {
	rng        *rand.Rand
	elapsed    float64
	tickTimer  float64
	hexTimer   float64
	eventTimer float64
	ingress    []float64
	egress     []float64
	flows      []netFlow
	peers      []bgpPeer
	hexRows    []hexRow
	hexOffset  int
	events     []xdpEvent
	packets    int64
}

func NewNetflowMode() *NetflowMode {
	return &NetflowMode{}
}

func (m *NetflowMode) Meta() Meta {
	return Meta{
		Index:    "02",
		Code:     "NET // RECON",
		Title:    "Netflow & Packet Inspector",
		Subtitle: "TLS 1.3 / QUIC flow table, BGP peers & live hex payload",
		Domain:   "NET / XDP",
		Streams: []string{
			"Real-time TLS 1.3 / QUIC / gRPC / BGP connection flow matrix",
			"BGP / ASN peer routing table with RPKI & compact RX/TX sparklines",
			"16-byte aligned live frame hex & ASCII payload inspector",
			"eBPF XDP perimeter filter & heuristic anomaly z-score feed",
		},
		LayoutHint: []string{
			"┌──────────────────────────┬────────────────┐",
			"│  ACTIVE L4/L7 FLOW TABLE │  BGP / TLS MIX │",
			"├──────────────────────────┼────────────────┤",
			"│  HEX / ASCII PAYLOAD     │  XDP TELEMETRY │",
			"└──────────────────────────┴────────────────┘",
		},
	}
}

func (m *NetflowMode) Init(rng *rand.Rand) {
	m.rng = rng
	m.elapsed = 0
	m.tickTimer = 0
	m.hexTimer = 0
	m.eventTimer = 0
	m.packets = 48129040

	m.ingress = make([]float64, 0, 48)
	m.egress = make([]float64, 0, 48)
	for i := 0; i < 32; i++ {
		t := float64(i) * 0.2
		m.ingress = append(m.ingress, Clamp(SmoothNoise(t, 0.2, 620, 180, rng, 35), 110, 980))
		m.egress = append(m.egress, Clamp(SmoothNoise(t, 2.1, 410, 140, rng, 28), 80, 920))
	}

	m.flows = make([]netFlow, 10)
	for i := range m.flows {
		m.flows[i] = m.makeFlow()
	}

	m.peers = []bgpPeer{
		{"AS13335", "cf-hkg-ix1 ", 14820, 1.4, "VALID"},
		{"AS15169", "goog-ap-02 ", 28410, 2.1, "VALID"},
		{"AS16509", "aws-east-1 ", 31940, 3.6, "VALID"},
		{"AS20940", "akam-edge  ", 11260, 1.9, "VALID"},
		{"AS32934", "meta-peer  ", 9480, 2.8, "VALID"},
	}

	m.hexRows = nil
	m.hexOffset = 0x0040
	for i := 0; i < 14; i++ {
		m.pushHexRow()
	}

	m.events = nil
	for i := 0; i < 10; i++ {
		m.pushEvent()
	}
}

func (m *NetflowMode) makeFlow() netFlow {
	rng := m.rng
	protos := []string{"TLS1.3", "QUIC  ", "gRPC  ", "BGP4  ", "SSH2  ", "HTTP3 "}
	ciphers := []string{"AES256-GCM", "CHACHA20  ", "KYBER768  ", "X25519-GCM"}
	states := []string{"ESTAB", "ESTAB", "ESTAB", "SYNC ", "VERIFY"}

	src := fmt.Sprintf("10.%d.%d.%d:%d", 14+rng.Intn(4), rng.Intn(24), 10+rng.Intn(220), 32000+rng.Intn(28000))
	dstPrefixes := []string{"172.24.8.", "198.51.100.", "203.0.113.", "10.96.4."}
	dstPorts := []int{443, 8443, 9090, 179, 51820, 443}
	pIdx := rng.Intn(len(protos))
	dst := fmt.Sprintf("%s%d:%d", dstPrefixes[rng.Intn(len(dstPrefixes))], 2+rng.Intn(240), dstPorts[pIdx])

	return netFlow{
		Src:    src,
		Dst:    dst,
		Proto:  protos[pIdx],
		Cipher: ciphers[rng.Intn(len(ciphers))],
		Rate:   4.2 + rng.Float64()*185.0,
		RTT:    0.35 + rng.Float64()*14.5,
		State:  states[rng.Intn(len(states))],
	}
}

func (m *NetflowMode) pushHexRow() {
	rng := m.rng
	var b [16]byte
	headers := [][]byte{
		{0x16, 0x03, 0x03, 0x00, 0xf8, 0x01, 0x00, 0x00},
		{0x47, 0x45, 0x54, 0x20, 0x2f, 0x76, 0x32, 0x2f},
		{0xc3, 0x00, 0x00, 0x00, 0x01, 0x08, 0xa4, 0x9f},
		{0x00, 0x00, 0x2c, 0x04, 0x00, 0x00, 0x00, 0x00},
	}
	tags := []string{"TLS.REC", "HTTP3  ", "QUIC.PK", "GRPC.HD"}
	idx := rng.Intn(len(headers))
	if rng.Float64() < 0.35 {
		copy(b[:8], headers[idx])
		for i := 8; i < 16; i++ {
			b[i] = byte(rng.Intn(256))
		}
	} else {
		for i := 0; i < 16; i++ {
			if rng.Float64() < 0.35 {
				b[i] = byte(0x30 + rng.Intn(74))
			} else {
				b[i] = byte(rng.Intn(256))
			}
		}
	}
	m.hexRows = append(m.hexRows, hexRow{
		Offset: m.hexOffset,
		Bytes:  b,
		Tag:    tags[idx],
	})
	m.hexOffset = (m.hexOffset + 16) & 0xffff
	if len(m.hexRows) > 32 {
		m.hexRows = m.hexRows[len(m.hexRows)-32:]
	}
}

func (m *NetflowMode) pushEvent() {
	rng := m.rng
	score := 0.04 + rng.Float64()*0.42
	if rng.Float64() < 0.14 {
		score = 0.65 + rng.Float64()*0.26
	}
	rules := []struct{ rule, msg string }{
		{"XDP_PASS", fmt.Sprintf("ja4=t13d1516h2_%s cert_pin=valid as=13335", RandHex(rng, 6))},
		{"BGP_RPKI", fmt.Sprintf("prefix=203.0.%d.0/24 roa=valid origin=AS%d", rng.Intn(250), 15169+rng.Intn(40000))},
		{"QUIC_0RT", fmt.Sprintf("cid=%s spin_bit=1 pacing=%.1fMbps", RandHex(rng, 8), 80+rng.Float64()*420)},
		{"SYN_COOK", fmt.Sprintf("edge-hk-0%d backlog=0.4%% handshakes=%d/s", 1+rng.Intn(4), 1200+rng.Intn(3500))},
		{"ANOMALY ", fmt.Sprintf("entropy_delta=%.2f src=198.51.100.%d action=inspect", score, 10+rng.Intn(230))},
	}
	r := rules[rng.Intn(len(rules))]
	m.events = append(m.events, xdpEvent{
		TS:    TimestampNow(),
		Rule:  r.rule,
		Score: score,
		Msg:   r.msg,
	})
	if len(m.events) > 32 {
		m.events = m.events[len(m.events)-32:]
	}
}

func (m *NetflowMode) Update(dt float64, pace float64) {
	m.elapsed += dt * pace
	m.tickTimer += dt * pace
	m.hexTimer += dt * pace
	m.eventTimer += dt * pace

	if m.tickTimer >= 0.20 {
		m.tickTimer = 0
		inV := Clamp(SmoothNoise(m.elapsed, 0.2, 620, 190, m.rng, 32), 90, 990)
		egV := Clamp(SmoothNoise(m.elapsed, 2.1, 410, 145, m.rng, 26), 70, 940)
		m.ingress = PushSeries(m.ingress, inV, 48)
		m.egress = PushSeries(m.egress, egV, 48)
		m.packets += int64(4200 + m.rng.Intn(6800))

		for i := range m.flows {
			m.flows[i].Rate = Clamp(m.flows[i].Rate+(m.rng.Float64()-0.48)*14, 1.2, 320)
			m.flows[i].RTT = Clamp(m.flows[i].RTT+(m.rng.Float64()-0.5)*0.4, 0.22, 24.0)
		}
		if m.rng.Float64() < 0.22 {
			idx := m.rng.Intn(len(m.flows))
			m.flows[idx] = m.makeFlow()
		}
		for i := range m.peers {
			m.peers[i].RTT = Clamp(m.peers[i].RTT+(m.rng.Float64()-0.5)*0.2, 0.7, 14.0)
			if m.rng.Float64() < 0.15 {
				m.peers[i].Prefixes += m.rng.Intn(5) - 2
			}
		}
	}

	if m.hexTimer >= 0.24 {
		m.hexTimer = 0
		m.pushHexRow()
	}

	if m.eventTimer >= 0.55 {
		m.eventTimer = 0
		m.pushEvent()
	}
}

func (m *NetflowMode) Render(c *ui.Canvas, area ui.Rect, th theme.Theme) {
	if area.W < 40 || area.H < 12 {
		return
	}

	topH := int(float64(area.H) * 0.52)
	botH := area.H - topH
	leftW := int(float64(area.W) * 0.58)
	rightW := area.W - leftW - 1

	// 1. Upper-left: Live Flow Table
	ul := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y, W: leftW, H: topH},
		"ACTIVE FLOW TABLE // L4-L7", fmt.Sprintf("PKTS %d", m.packets), th, true)
	if ul.H >= 3 && ul.W >= 30 {
		c.DrawText(ul.X+1, ul.Y, ul.W-15, "SOURCE                 DESTINATION            PROTO  CIPHER      RATE", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ul.X+ul.W-1, ul.Y, "RTT    ST", ui.Style{Fg: th.Muted, Bg: th.Surface})
		ui.DrawDivider(c, ul.X+1, ul.Y+1, ul.W-2, th, th.Surface)
		for i, f := range m.flows {
			ry := ul.Y + 2 + i
			if ry >= ul.Y+ul.H {
				break
			}
			c.DrawText(ul.X+1, ry, 21, ui.PadRight(f.Src, 21), ui.Style{Fg: th.Text, Bg: th.Surface})
			c.DrawText(ul.X+23, ry, 21, ui.PadRight(f.Dst, 21), ui.Style{Fg: th.TextDim, Bg: th.Surface})
			c.DrawText(ul.X+45, ry, 6, f.Proto, ui.Style{Fg: th.Accent, Bg: th.Surface})
			if ul.W > 64 {
				c.DrawText(ul.X+52, ry, 10, f.Cipher, ui.Style{Fg: th.Accent2, Bg: th.Surface})
			}
			if ul.W > 75 {
				c.DrawText(ul.X+63, ry, 9, FormatRate(f.Rate), ui.Style{Fg: th.Text, Bg: th.Surface})
			}
			stCol := th.Good
			if strings.TrimSpace(f.State) == "VERIFY" {
				stCol = th.Warn
			}
			c.DrawTextRight(ul.X+ul.W-1, ry, fmt.Sprintf("%4.1fms %s", f.RTT, f.State), ui.Style{Fg: stCol, Bg: th.Surface})
		}
	}

	// 2. Upper-right: Routing, BGP Peers & TLS Mix (replaces big oscilloscope!)
	curIn := m.ingress[len(m.ingress)-1]
	curEg := m.egress[len(m.egress)-1]
	ur := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y, W: rightW, H: topH},
		"BGP PEERS & TLS TELEMETRY", "RPKI STRICT", th, false)
	if ur.H >= 7 && ur.W >= 24 {
		// Compact 2-line RX / TX sparkline header
		c.DrawText(ur.X+1, ur.Y, 17, fmt.Sprintf("RX %5.0f Mb/s", curIn), ui.Style{Fg: th.Accent, Bg: th.Surface, Bold: true})
		ui.DrawSparkline(c, ur.X+16, ur.Y, 12, m.ingress, 0, 1000, th.Accent, th.Surface)
		c.DrawTextRight(ur.X+ur.W-1, ur.Y, "DROP 0.00%", ui.Style{Fg: th.Good, Bg: th.Surface})

		c.DrawText(ur.X+1, ur.Y+1, 17, fmt.Sprintf("TX %5.0f Mb/s", curEg), ui.Style{Fg: th.Accent2, Bg: th.Surface})
		ui.DrawSparkline(c, ur.X+16, ur.Y+1, 12, m.egress, 0, 1000, th.Accent2, th.Surface)
		c.DrawTextRight(ur.X+ur.W-1, ur.Y+1, "TLS1.3 94%", ui.Style{Fg: th.TextDim, Bg: th.Surface})

		ui.DrawDivider(c, ur.X+1, ur.Y+2, ur.W-2, th, th.Surface)

		// BGP / ASN peer table
		cy := ur.Y + 3
		c.DrawText(ur.X+1, cy, ur.W-12, "ASN     PEER        PREFIX", ui.Style{Fg: th.Muted, Bg: th.Surface})
		c.DrawTextRight(ur.X+ur.W-1, cy, "RTT  RPKI", ui.Style{Fg: th.Muted, Bg: th.Surface})
		cy++
		for _, peer := range m.peers {
			if cy >= ur.Y+ur.H-4 {
				break
			}
			c.DrawText(ur.X+1, cy, 7, peer.ASN, ui.Style{Fg: th.Accent, Bg: th.Surface})
			c.DrawText(ur.X+9, cy, 11, peer.Name, ui.Style{Fg: th.Text, Bg: th.Surface})
			c.DrawText(ur.X+21, cy, 7, fmt.Sprintf("%6d", peer.Prefixes), ui.Style{Fg: th.TextDim, Bg: th.Surface})
			c.DrawTextRight(ur.X+ur.W-1, cy, fmt.Sprintf("%3.1fms %s", peer.RTT, peer.RPKI), ui.Style{Fg: th.Good, Bg: th.Surface})
			cy++
		}

		// Protocol distribution compact bars
		py := ur.Y + ur.H - 3
		if py > cy {
			ui.DrawDivider(c, ur.X+1, py-1, ur.W-2, th, th.Surface)
		}
		mix := []struct {
			lbl string
			val float64
		}{
			{"TLS1.3 ", 0.56},
			{"QUIC/H3", 0.29},
			{"gRPC   ", 0.15},
		}
		for i, pm := range mix {
			if py+i >= ur.Y+ur.H || py+i < cy {
				continue
			}
			c.DrawText(ur.X+1, py+i, 8, pm.lbl, ui.Style{Fg: th.TextDim, Bg: th.Surface})
			bw := ur.W - 16
			if bw > 4 {
				ui.DrawBar(c, ur.X+10, py+i, bw, pm.val, th.AccentDim, th.Accent, th.Grid, th.Surface)
			}
			c.DrawTextRight(ur.X+ur.W-1, py+i, fmt.Sprintf("%2.0f%%", pm.val*100), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}

	// 3. Lower-left: Hex / ASCII Payload Inspector
	ll := ui.DrawBox(c, ui.Rect{X: area.X, Y: area.Y + topH, W: leftW, H: botH},
		"FRAME PAYLOAD // HEX INSPECTOR", "ZERO-COPY TAP", th, false)
	if ll.H >= 2 && ll.W >= 30 {
		start := len(m.hexRows) - ll.H
		if start < 0 {
			start = 0
		}
		for i, hr := range m.hexRows[start:] {
			ry := ll.Y + i
			if ry >= ll.Y+ll.H {
				break
			}
			c.DrawText(ll.X+1, ry, 7, fmt.Sprintf("0x%04x", hr.Offset), ui.Style{Fg: th.Muted, Bg: th.Surface})
			c.DrawText(ll.X+8, ry, 7, hr.Tag, ui.Style{Fg: th.Accent2, Bg: th.Surface})

			var hexBuf strings.Builder
			var ascBuf strings.Builder
			for j, b := range hr.Bytes {
				if j == 8 {
					hexBuf.WriteByte(' ')
				}
				fmt.Fprintf(&hexBuf, "%02x ", b)
				if b >= 0x20 && b <= 0x7e {
					ascBuf.WriteByte(b)
				} else {
					ascBuf.WriteByte('·')
				}
			}
			hxCol := th.TextDim
			if i == len(m.hexRows[start:])-1 {
				hxCol = th.Accent
			}
			c.DrawText(ll.X+16, ry, ll.W-35, hexBuf.String(), ui.Style{Fg: hxCol, Bg: th.Surface})
			if ll.W > 68 {
				c.DrawTextRight(ll.X+ll.W-1, ry, "|"+ascBuf.String()+"|", ui.Style{Fg: th.Text, Bg: th.Surface})
			}
		}
	}

	// 4. Lower-right: XDP Perimeter Event Feed
	lr := ui.DrawBox(c, ui.Rect{X: area.X + leftW + 1, Y: area.Y + topH, W: rightW, H: botH},
		"eBPF XDP // HEURISTICS", "INLINE", th, false)
	if lr.H >= 2 && lr.W >= 20 {
		start := len(m.events) - lr.H
		if start < 0 {
			start = 0
		}
		for i, ev := range m.events[start:] {
			ry := lr.Y + i
			if ry >= lr.Y+lr.H {
				break
			}
			c.DrawText(lr.X+1, ry, 8, ev.TS[0:8], ui.Style{Fg: th.Muted, Bg: th.Surface})
			rCol := th.Good
			if ev.Score > 0.60 {
				rCol = th.Warn
			}
			c.DrawText(lr.X+10, ry, 9, ev.Rule, ui.Style{Fg: rCol, Bg: th.Surface, Bold: ev.Score > 0.60})
			c.DrawText(lr.X+20, ry, lr.W-21, ui.Truncate(ev.Msg, lr.W-21), ui.Style{Fg: th.Text, Bg: th.Surface})
		}
	}
}
