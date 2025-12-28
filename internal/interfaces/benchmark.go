package interfaces

import (
	"context"

	"github.com/x86txt/goWebBench/internal/types"
)

// BenchmarkRunner measures timings for a single HTTP request.
// Implemented by Agent B (HTTP tracer).
type BenchmarkRunner interface {
	RunTimingTest(ctx context.Context, req types.RequestConfig) (*types.TimingResult, error)
}
