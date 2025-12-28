package loadtest

import (
	"context"
	"errors"
	"time"

	"github.com/x86txt/goWebBench/internal/interfaces"
	"github.com/x86txt/goWebBench/internal/types"
)

// DefaultUpdateInterval is the default interval for progress updates.
const DefaultUpdateInterval = 500 * time.Millisecond

// Orchestrator runs load tests with configurable concurrency and rate limiting.
// It implements the interfaces.LoadTestRunner interface.
type Orchestrator struct {
	runner interfaces.BenchmarkRunner
}

// NewOrchestrator creates a new load test orchestrator.
// The runner is used to execute individual HTTP requests with timing.
func NewOrchestrator(runner interfaces.BenchmarkRunner) *Orchestrator {
	return &Orchestrator{
		runner: runner,
	}
}

// Run executes a load test according to the configuration.
// It calls onUpdate periodically with progress information.
// The test runs until either:
// - TotalRequests have been completed (request-count mode)
// - DurationMs has elapsed (duration mode)
// - The context is cancelled
func (o *Orchestrator) Run(
	ctx context.Context,
	cfg types.LoadTestConfig,
	onUpdate interfaces.LoadTestUpdateFunc,
) (*types.LoadTestResult, error) {
	// Validate config
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	// Create scenario selector
	selector := NewScenarioSelector(cfg.Scenario, cfg.Seed)
	if selector == nil {
		return nil, errors.New("invalid scenario: no steps defined")
	}

	// Create rate limiter (nil if unlimited)
	limiter := NewRateLimiter(cfg.MaxRPS)

	// Create stats collector
	stats := NewStatsCollector()

	// Determine update interval
	updateInterval := DefaultUpdateInterval
	if cfg.UpdateIntervalMs > 0 {
		updateInterval = cfg.UpdateIntervalMs.Duration()
	}

	// Create worker pool
	concurrency := cfg.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}
	pool := newWorkerPool(concurrency, o.runner, selector, limiter, stats)

	// Record start time
	startTime := time.Now()

	// Create cancellable context for workers
	workerCtx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()

	// Start the appropriate mode
	var requestChan chan struct{}
	if cfg.TotalRequests > 0 {
		// Request-count mode
		requestChan = make(chan struct{}, concurrency*2)
		pool.startRequestCount(workerCtx, requestChan)

		// Feed requests in a goroutine
		go func() {
			defer close(requestChan)
			for i := 0; i < cfg.TotalRequests; i++ {
				select {
				case requestChan <- struct{}{}:
				case <-workerCtx.Done():
					return
				}
			}
		}()
	} else {
		// Duration mode
		pool.startDuration(workerCtx)

		// Cancel workers after duration
		go func() {
			timer := time.NewTimer(cfg.DurationMs.Duration())
			defer timer.Stop()
			select {
			case <-timer.C:
				cancelWorkers()
			case <-workerCtx.Done():
			}
		}()
	}

	// Start progress update ticker
	updateTicker := time.NewTicker(updateInterval)
	defer updateTicker.Stop()

	// Progress update loop
	done := make(chan struct{})
	go func() {
		pool.wait()
		close(done)
	}()

progressLoop:
	for {
		select {
		case <-done:
			break progressLoop
		case <-updateTicker.C:
			if onUpdate != nil {
				snapshot := stats.Snapshot()
				elapsed := time.Since(startTime)
				onUpdate(buildUpdate(snapshot, elapsed))
			}
		case <-ctx.Done():
			cancelWorkers()
			pool.wait()
			break progressLoop
		}
	}

	// Calculate final results
	endTime := time.Now()
	snapshot := stats.Snapshot()
	elapsed := endTime.Sub(startTime)

	// Send final update
	if onUpdate != nil {
		onUpdate(buildUpdate(snapshot, elapsed))
	}

	return buildResult(cfg, startTime, endTime, snapshot), nil
}

// validateConfig validates the load test configuration.
func validateConfig(cfg types.LoadTestConfig) error {
	if len(cfg.Scenario.Steps) == 0 {
		return errors.New("scenario must have at least one step")
	}

	if cfg.TotalRequests <= 0 && cfg.DurationMs <= 0 {
		return errors.New("either TotalRequests or DurationMs must be set")
	}

	for i, step := range cfg.Scenario.Steps {
		if step.Request.URL == "" {
			return errors.New("step " + intToString(i) + " has empty URL")
		}
	}

	return nil
}

// buildUpdate creates a LoadTestUpdate from a stats snapshot.
func buildUpdate(snapshot StatsSnapshot, elapsed time.Duration) types.LoadTestUpdate {
	elapsedSec := elapsed.Seconds()
	rps := 0.0
	if elapsedSec > 0 {
		rps = float64(snapshot.TotalRequests()) / elapsedSec
	}

	return types.LoadTestUpdate{
		ElapsedMs:         types.DurationMsFrom(elapsed),
		TotalRequests:     snapshot.TotalRequests(),
		Successes:         snapshot.Successes,
		Failures:          snapshot.Failures,
		RequestsPerSecond: rps,
		Latency:           snapshot.LatencySummary(),
		LastError:         snapshot.LastError,
	}
}

// buildResult creates the final LoadTestResult.
func buildResult(
	cfg types.LoadTestConfig,
	startTime, endTime time.Time,
	snapshot StatsSnapshot,
) *types.LoadTestResult {
	elapsed := endTime.Sub(startTime)
	elapsedSec := elapsed.Seconds()

	rps := 0.0
	if elapsedSec > 0 {
		rps = float64(snapshot.TotalRequests()) / elapsedSec
	}

	return &types.LoadTestResult{
		Config:            cfg,
		StartedUnixMs:     startTime.UnixMilli(),
		EndedUnixMs:       endTime.UnixMilli(),
		DurationMs:        types.DurationMsFrom(elapsed),
		TotalRequests:     snapshot.TotalRequests(),
		Successes:         snapshot.Successes,
		Failures:          snapshot.Failures,
		RequestsPerSecond: rps,
		Latency:           snapshot.LatencySummary(),
		StatusCodes:       snapshot.StatusCodesAsStrings(),
		Errors:            snapshot.Errors,
	}
}

// Ensure Orchestrator implements LoadTestRunner
var _ interfaces.LoadTestRunner = (*Orchestrator)(nil)
