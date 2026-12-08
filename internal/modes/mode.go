package modes

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"phantom/internal/sysinfo"
	"phantom/internal/theme"
	"phantom/internal/ui"
)

// Meta describes a simulation mode for the main menu, tmux bar, and status chrome.
type Meta struct {
	Index      string
	Code       string
	Title      string
	Subtitle   string
	Domain     string
	TmuxWin    string
	Streams    []string
	LayoutHint []string
}

// Mode is implemented by every busy-terminal simulation profile.
type Mode interface {
	Meta() Meta
	Init(rng *rand.Rand)
	Update(dt float64, pace float64)
	Render(c *ui.Canvas, area ui.Rect, th theme.Theme)
}

// Interactive is implemented by modes that support Tab focus switching, row selection,
// and an Enter-triggered Inspector overlay modal.
type Interactive interface {
	CycleFocus()
	MoveSelection(delta int)
	ToggleInspector() bool
	InspectorOpen() bool
	CloseInspector()
}

// LiveAware is implemented by modes that can blend real host OS metrics when --live / L is enabled.
type LiveAware interface {
	SetLiveTelemetry(snap sysinfo.Snapshot, enabled bool)
}

// AllModes constructs fresh instances of all 9 operational profiles with default intervals (45s / 10m).
func AllModes() []Mode {
	return AllModesWithIntervals(45.0, 600.0)
}

// AllModesWithIntervals constructs all 9 operational profiles with configurable rotation cadences.
func AllModesWithIntervals(autopilotSec, shiftSec float64) []Mode {
	if autopilotSec < 5 {
		autopilotSec = 45.0
	}
	if shiftSec < 60 {
		shiftSec = 600.0
	}
	base := []Mode{
		NewClusterMode(),
		NewNetflowMode(),
		NewBuildMode(),
		NewAuditMode(),
		NewStreamMode(),
		NewTrainingMode(),
		NewStorageMode(),
	}
	auto := NewAutopilotModeWithInterval(base, autopilotSec)
	seq := append(append([]Mode{}, base...), auto)
	fullShift := NewFullShiftModeWithInterval(seq, shiftSec)
	return append(seq, fullShift)
}

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func PushSeries(s []float64, v float64, maxLen int) []float64 {
	s = append(s, v)
	if len(s) > maxLen {
		s = s[len(s)-maxLen:]
	}
	return s
}

func TimestampNow() string {
	return time.Now().Format("15:04:05.000")
}

func RandHex(rng *rand.Rand, n int) string {
	const digits = "0123456789abcdef"
	b := make([]byte, n)
	for i := range b {
		b[i] = digits[rng.Intn(len(digits))]
	}
	return string(b)
}

func Mean(s []float64) float64 {
	if len(s) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range s {
		sum += v
	}
	return sum / float64(len(s))
}

func Peak(s []float64) float64 {
	if len(s) == 0 {
		return 0
	}
	p := s[0]
	for _, v := range s[1:] {
		if v > p {
			p = v
		}
	}
	return p
}

// SmoothNoise creates realistic organic system load waves (sum of harmonics + jitter).
func SmoothNoise(t, phase, base, amp float64, rng *rand.Rand, jitter float64) float64 {
	w := math.Sin(t*0.65+phase)*0.55 +
		math.Sin(t*1.73+phase*1.9)*0.28 +
		math.Cos(t*3.11+phase*0.4)*0.17
	n := (rng.Float64()*2 - 1) * jitter
	return base + w*amp + n
}

func FormatRate(mbps float64) string {
	if mbps >= 1000 {
		return fmt.Sprintf("%5.2f GB/s", mbps/1000.0)
	}
	return fmt.Sprintf("%5.1f MB/s", mbps)
}

func wrapIndex(cur, delta, n int) int {
	if n <= 0 {
		return 0
	}
	return ((cur+delta)%n + n) % n
}
