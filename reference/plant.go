package reference

import "slices"

// reading holds one discrete step of an illustrative closed loop.
type reading struct {
	Step    int
	Level   int
	Filling bool
}

// tank keeps control local while its upstream telemetry link is unavailable.
type tank struct {
	current reading
	queued  []reading
}

const (
	lowWater    = 3
	highWater   = 7
	inflow      = 2
	consumption = 1
)

// step advances local control once and releases queued readings in order on reconnection.
func (state tank) step(connected bool) (tank, []reading) {
	next := state.current
	switch {
	case next.Level <= lowWater:
		next.Filling = true
	case next.Level >= highWater:
		next.Filling = false
	}
	if next.Filling {
		next.Level += inflow
	}
	next.Level -= consumption
	next.Step++
	batch := append(slices.Clone(state.queued), next)
	if connected {
		return tank{current: next}, batch
	}
	return tank{current: next, queued: batch}, nil
}
