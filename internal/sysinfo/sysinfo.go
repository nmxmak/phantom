package sysinfo

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Snapshot holds a point-in-time reading of host OS metrics.
type Snapshot struct {
	Available  bool
	Hostname   string
	CPUCores   int
	CPUPct     float64
	MemUsedGiB float64
	MemTotGiB  float64
	MemPct     float64
	Load1      float64
	Load5      float64
	Load15     float64
	NetRxMBs   float64
	NetTxMBs   float64
	UpdatedAt  time.Time
}

// Sampler periodically reads host telemetry from OS interfaces.
type Sampler struct {
	hostname  string
	lastPoll  time.Time
	prevTotal uint64
	prevIdle  uint64
	prevRx    uint64
	prevTx    uint64
	hasPrev   bool
	current   Snapshot
}

// NewSampler creates a host telemetry sampler and performs an initial reading.
func NewSampler() *Sampler {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "wks-local"
	}
	s := &Sampler{
		hostname: host,
		current: Snapshot{
			Hostname: host,
			CPUCores: runtime.NumCPU(),
		},
	}
	s.Poll(true)
	return s
}

// Snapshot returns the most recent cached reading.
func (s *Sampler) Snapshot() Snapshot {
	if s == nil {
		return Snapshot{CPUCores: runtime.NumCPU()}
	}
	return s.current
}

// Poll refreshes host metrics at most once per second unless force is true.
func (s *Sampler) Poll(force bool) Snapshot {
	if s == nil {
		return Snapshot{CPUCores: runtime.NumCPU()}
	}
	now := time.Now()
	if !force && !s.lastPoll.IsZero() && now.Sub(s.lastPoll) < 950*time.Millisecond {
		return s.current
	}
	s.pollOS(now)
	s.lastPoll = now
	return s.current
}

// ParseProcStat extracts aggregate CPU total and idle jiffies from /proc/stat content.
func ParseProcStat(content string) (total, idle uint64, ok bool) {
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)
			if len(fields) < 5 {
				return 0, 0, false
			}
			var vals []uint64
			for _, f := range fields[1:] {
				v, err := strconv.ParseUint(f, 10, 64)
				if err != nil {
					return 0, 0, false
				}
				vals = append(vals, v)
				total += v
			}
			idle = vals[3]
			if len(vals) > 4 {
				idle += vals[4] // iowait
			}
			return total, idle, true
		}
	}
	return 0, 0, false
}

// ParseProcMeminfo parses MemTotal and MemAvailable from /proc/meminfo content.
func ParseProcMeminfo(content string) (usedGiB, totGiB, pct float64, ok bool) {
	var memTotalKB, memAvailKB, memFreeKB uint64
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			memTotalKB = v
		case "MemAvailable:":
			memAvailKB = v
		case "MemFree:":
			memFreeKB = v
		}
	}
	if memTotalKB == 0 {
		return 0, 0, 0, false
	}
	if memAvailKB == 0 {
		memAvailKB = memFreeKB
	}
	usedKB := uint64(0)
	if memTotalKB > memAvailKB {
		usedKB = memTotalKB - memAvailKB
	}
	totGiB = float64(memTotalKB) / (1024.0 * 1024.0)
	usedGiB = float64(usedKB) / (1024.0 * 1024.0)
	pct = float64(usedKB) / float64(memTotalKB) * 100.0
	return usedGiB, totGiB, pct, true
}

// ParseProcLoadavg parses 1m, 5m, 15m load averages from /proc/loadavg content.
func ParseProcLoadavg(content string) (l1, l5, l15 float64, ok bool) {
	fields := strings.Fields(content)
	if len(fields) < 3 {
		return 0, 0, 0, false
	}
	var err1, err2, err3 error
	l1, err1 = strconv.ParseFloat(fields[0], 64)
	l5, err2 = strconv.ParseFloat(fields[1], 64)
	l15, err3 = strconv.ParseFloat(fields[2], 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	return l1, l5, l15, true
}

// ParseProcNetDev sums non-loopback RX and TX byte counters from /proc/net/dev content.
func ParseProcNetDev(content string) (rx, tx uint64, ok bool) {
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			continue
		}
		iface := strings.TrimSpace(line[:colon])
		if iface == "" || iface == "lo" {
			continue
		}
		fields := strings.Fields(line[colon+1:])
		if len(fields) < 9 {
			continue
		}
		r, err1 := strconv.ParseUint(fields[0], 10, 64)
		t, err2 := strconv.ParseUint(fields[8], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		rx += r
		tx += t
		ok = true
	}
	return rx, tx, ok
}
