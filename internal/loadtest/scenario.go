package loadtest

import (
	"math/rand"

	"github.com/x86txt/goWebBench/internal/types"
)

// ScenarioSelector picks requests from a scenario based on weights.
type ScenarioSelector struct {
	steps       []types.ScenarioStep
	totalWeight int
	rng         *rand.Rand
}

// NewScenarioSelector creates a selector for the given scenario.
// If seed is 0, a random seed is used.
func NewScenarioSelector(scenario types.ScenarioConfig, seed int64) *ScenarioSelector {
	if len(scenario.Steps) == 0 {
		return nil
	}

	steps := scenario.Steps
	totalWeight := 0
	for i := range steps {
		w := steps[i].Weight
		if w <= 0 {
			w = 1 // default weight
			steps[i].Weight = w
		}
		totalWeight += w
	}

	var rng *rand.Rand
	if seed == 0 {
		rng = rand.New(rand.NewSource(rand.Int63()))
	} else {
		rng = rand.New(rand.NewSource(seed))
	}

	return &ScenarioSelector{
		steps:       steps,
		totalWeight: totalWeight,
		rng:         rng,
	}
}

// Next returns the next request configuration to execute.
// Uses weighted random selection.
func (ss *ScenarioSelector) Next() types.RequestConfig {
	if ss == nil || len(ss.steps) == 0 {
		return types.RequestConfig{}
	}

	if len(ss.steps) == 1 {
		return ss.steps[0].Request
	}

	// Weighted random selection
	r := ss.rng.Intn(ss.totalWeight)
	cumulative := 0
	for _, step := range ss.steps {
		cumulative += step.Weight
		if r < cumulative {
			return step.Request
		}
	}

	// Fallback (shouldn't happen)
	return ss.steps[len(ss.steps)-1].Request
}

// StepCount returns the number of steps in the scenario.
func (ss *ScenarioSelector) StepCount() int {
	if ss == nil {
		return 0
	}
	return len(ss.steps)
}

// RoundRobinSelector picks requests in round-robin order (for deterministic testing).
type RoundRobinSelector struct {
	steps []types.ScenarioStep
	idx   int
}

// NewRoundRobinSelector creates a round-robin selector for the given scenario.
func NewRoundRobinSelector(scenario types.ScenarioConfig) *RoundRobinSelector {
	if len(scenario.Steps) == 0 {
		return nil
	}
	return &RoundRobinSelector{
		steps: scenario.Steps,
		idx:   0,
	}
}

// Next returns the next request configuration in round-robin order.
func (rrs *RoundRobinSelector) Next() types.RequestConfig {
	if rrs == nil || len(rrs.steps) == 0 {
		return types.RequestConfig{}
	}

	req := rrs.steps[rrs.idx].Request
	rrs.idx = (rrs.idx + 1) % len(rrs.steps)
	return req
}

// RequestSelector is the interface for selecting requests from a scenario.
type RequestSelector interface {
	Next() types.RequestConfig
}

// Ensure both selectors implement the interface
var _ RequestSelector = (*ScenarioSelector)(nil)
var _ RequestSelector = (*RoundRobinSelector)(nil)
