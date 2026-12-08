//go:build linux

package sysinfo

import (
	"os"
	"runtime"
	"time"
)

func (s *Sampler) pollOS(now time.Time) {
	snap := s.current
	snap.Hostname = s.hostname
	snap.CPUCores = runtime.NumCPU()
	snap.UpdatedAt = now

	total, idle, okCPU := readProcStat()
	usedGiB, totGiB, memPct, okMem := readProcMeminfo()
	l1, l5, l15, okLoad := readProcLoadavg()
	rxBytes, txBytes, okNet := readProcNetDev()

	if !okCPU && !okMem && !okLoad {
		snap.Available = false
		s.current = snap
		return
	}

	snap.Available = true
	if okMem {
		snap.MemUsedGiB = usedGiB
		snap.MemTotGiB = totGiB
		snap.MemPct = memPct
	}
	if okLoad {
		snap.Load1 = l1
		snap.Load5 = l5
		snap.Load15 = l15
	}

	if s.hasPrev {
		if okCPU && total > s.prevTotal {
			dt := float64(total - s.prevTotal)
			di := float64(idle - s.prevIdle)
			pct := (1.0 - di/dt) * 100.0
			if pct < 0 {
				pct = 0
			}
			if pct > 100 {
				pct = 100
			}
			snap.CPUPct = pct
		}
		elapsed := now.Sub(s.lastPoll).Seconds()
		if okNet && elapsed > 0.05 {
			if rxBytes >= s.prevRx {
				snap.NetRxMBs = float64(rxBytes-s.prevRx) / (1024.0 * 1024.0) / elapsed
			}
			if txBytes >= s.prevTx {
				snap.NetTxMBs = float64(txBytes-s.prevTx) / (1024.0 * 1024.0) / elapsed
			}
		}
	} else if okLoad && snap.CPUCores > 0 {
		est := (l1 / float64(snap.CPUCores)) * 100.0
		if est > 100 {
			est = 100
		}
		if est < 0 {
			est = 0
		}
		snap.CPUPct = est
	}

	if okCPU {
		s.prevTotal = total
		s.prevIdle = idle
	}
	if okNet {
		s.prevRx = rxBytes
		s.prevTx = txBytes
	}
	s.hasPrev = true
	s.current = snap
}

func readProcStat() (total, idle uint64, ok bool) {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	return ParseProcStat(string(raw))
}

func readProcMeminfo() (usedGiB, totGiB, pct float64, ok bool) {
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, false
	}
	return ParseProcMeminfo(string(raw))
}

func readProcLoadavg() (l1, l5, l15 float64, ok bool) {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0, 0, 0, false
	}
	return ParseProcLoadavg(string(raw))
}

func readProcNetDev() (rx, tx uint64, ok bool) {
	raw, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return 0, 0, false
	}
	return ParseProcNetDev(string(raw))
}
