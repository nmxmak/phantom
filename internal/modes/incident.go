package modes

import "math/rand"

// IncidentPhase represents a restrained organic micro-anomaly lifecycle.
type IncidentPhase int

const (
	IncidentIdle IncidentPhase = iota
	IncidentDetect
	IncidentMitigate
	IncidentRecover
)

// IncidentCycle drives subtle 2–4 minute micro-anomalies that automatically self-heal.
type IncidentCycle struct {
	Phase        IncidentPhase
	TargetIdx    int
	cooldown     float64
	phaseTimer   float64
	detectDur    float64
	mitigateDur  float64
	recoverDur   float64
	justEntered  bool
	EventCount   int
}

// Init seeds the initial cooldown (90–180s first occurrence, then 120–240s recurring).
func (ic *IncidentCycle) Init(rng *rand.Rand) {
	ic.Phase = IncidentIdle
	ic.TargetIdx = 0
	ic.cooldown = 95.0 + rng.Float64()*85.0
	ic.phaseTimer = 0
	ic.detectDur = 6.0
	ic.mitigateDur = 8.0
	ic.recoverDur = 4.0
	ic.justEntered = false
	ic.EventCount = 0
}

// Step advances the incident cycle by dt seconds (wall-clock / simulation time) and
// reports whether the cycle just transitioned into a new phase.
func (ic *IncidentCycle) Step(dt float64, rng *rand.Rand, targetCount int) (IncidentPhase, bool) {
	ic.justEntered = false
	switch ic.Phase {
	case IncidentIdle:
		ic.cooldown -= dt
		if ic.cooldown <= 0 {
			ic.Phase = IncidentDetect
			ic.phaseTimer = 0
			if targetCount > 0 {
				ic.TargetIdx = rng.Intn(targetCount)
			}
			ic.detectDur = 5.0 + rng.Float64()*3.0
			ic.mitigateDur = 7.0 + rng.Float64()*4.0
			ic.recoverDur = 3.5 + rng.Float64()*2.0
			ic.EventCount++
			ic.justEntered = true
		}
	case IncidentDetect:
		ic.phaseTimer += dt
		if ic.phaseTimer >= ic.detectDur {
			ic.Phase = IncidentMitigate
			ic.phaseTimer = 0
			ic.justEntered = true
		}
	case IncidentMitigate:
		ic.phaseTimer += dt
		if ic.phaseTimer >= ic.mitigateDur {
			ic.Phase = IncidentRecover
			ic.phaseTimer = 0
			ic.justEntered = true
		}
	case IncidentRecover:
		ic.phaseTimer += dt
		if ic.phaseTimer >= ic.recoverDur {
			ic.Phase = IncidentIdle
			ic.phaseTimer = 0
			// Next organic micro-anomaly in 2–4 minutes (120–240s)
			ic.cooldown = 120.0 + rng.Float64()*120.0
			ic.justEntered = true
		}
	}
	return ic.Phase, ic.justEntered
}

// Active reports whether an anomaly or auto-heal transition is currently visible.
func (ic *IncidentCycle) Active() bool {
	return ic.Phase != IncidentIdle
}

// TriggerNow forces an immediate transition into IncidentDetect (useful in tests).
func (ic *IncidentCycle) TriggerNow(targetIdx int) {
	ic.Phase = IncidentDetect
	ic.TargetIdx = targetIdx
	ic.phaseTimer = 0
	ic.detectDur = 5.0
	ic.mitigateDur = 7.0
	ic.recoverDur = 3.5
	ic.EventCount++
	ic.justEntered = true
}
