package loadtest

import (
	"context"
	"sync"

	"github.com/x86txt/goWebBench/internal/interfaces"
	"github.com/x86txt/goWebBench/internal/types"
)

// workerResult is the result of a single request execution by a worker.
type workerResult struct {
	LatencyMs  float64
	StatusCode int
	BytesRead  int64
	Error      string
	Success    bool
}

// worker represents a single load test worker goroutine.
type worker struct {
	id       int
	runner   interfaces.BenchmarkRunner
	selector RequestSelector
	limiter  *RateLimiter
	stats    *StatsCollector
}

// newWorker creates a new worker.
func newWorker(
	id int,
	runner interfaces.BenchmarkRunner,
	selector RequestSelector,
	limiter *RateLimiter,
	stats *StatsCollector,
) *worker {
	return &worker{
		id:       id,
		runner:   runner,
		selector: selector,
		limiter:  limiter,
		stats:    stats,
	}
}

// run executes requests until the context is cancelled or requestChan is closed.
// For request-count mode, requestChan sends a signal for each request to execute.
// For duration mode, requestChan is nil and the worker runs until ctx is done.
func (w *worker) run(ctx context.Context, requestChan <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		// In request-count mode, wait for a request signal
		if requestChan != nil {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-requestChan:
				if !ok {
					return // channel closed, no more requests
				}
			}
		}

		// Wait for rate limiter
		if err := w.limiter.Wait(ctx); err != nil {
			return // context cancelled
		}

		// Get next request from scenario
		reqCfg := w.selector.Next()

		// Execute the request
		result := w.executeRequest(ctx, reqCfg)

		// Record stats
		if result.Success {
			w.stats.RecordSuccess(result.LatencyMs, result.StatusCode, result.BytesRead)
		} else {
			w.stats.RecordFailure(result.LatencyMs, result.Error)
		}

		// In duration mode without request channel, just loop
		// (the context cancellation handles stopping)
	}
}

// executeRequest runs a single request and returns the result.
func (w *worker) executeRequest(ctx context.Context, reqCfg types.RequestConfig) workerResult {
	result, err := w.runner.RunTimingTest(ctx, reqCfg)
	if err != nil {
		return workerResult{
			LatencyMs: 0,
			Error:     err.Error(),
			Success:   false,
		}
	}

	if result.Error != "" {
		return workerResult{
			LatencyMs: float64(result.Timings.TotalMs),
			Error:     result.Error,
			Success:   false,
		}
	}

	return workerResult{
		LatencyMs:  float64(result.Timings.TotalMs),
		StatusCode: result.StatusCode,
		BytesRead:  result.BytesRead,
		Success:    true,
	}
}

// workerPool manages a pool of workers.
type workerPool struct {
	workers []*worker
	wg      sync.WaitGroup
}

// newWorkerPool creates a new worker pool.
func newWorkerPool(
	concurrency int,
	runner interfaces.BenchmarkRunner,
	selector RequestSelector,
	limiter *RateLimiter,
	stats *StatsCollector,
) *workerPool {
	workers := make([]*worker, concurrency)
	for i := 0; i < concurrency; i++ {
		workers[i] = newWorker(i, runner, selector, limiter, stats)
	}
	return &workerPool{
		workers: workers,
	}
}

// startRequestCount starts all workers in request-count mode.
// Workers pull from requestChan until it's closed.
func (wp *workerPool) startRequestCount(ctx context.Context, requestChan <-chan struct{}) {
	for _, w := range wp.workers {
		wp.wg.Add(1)
		go w.run(ctx, requestChan, &wp.wg)
	}
}

// startDuration starts all workers in duration mode.
// Workers run until ctx is cancelled.
func (wp *workerPool) startDuration(ctx context.Context) {
	for _, w := range wp.workers {
		wp.wg.Add(1)
		go w.run(ctx, nil, &wp.wg)
	}
}

// wait waits for all workers to complete.
func (wp *workerPool) wait() {
	wp.wg.Wait()
}
