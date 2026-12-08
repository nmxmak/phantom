//go:build !linux

package sysinfo

import (
	"runtime"
	"time"
)

func (s *Sampler) pollOS(now time.Time) {
	s.current = Snapshot{
		Available: false,
		Hostname:  s.hostname,
		CPUCores:  runtime.NumCPU(),
		UpdatedAt: now,
	}
}
