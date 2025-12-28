package interfaces

import (
	"context"

	"github.com/x86txt/goWebBench/internal/types"
)

// LoadTestUpdateFunc receives real-time progress updates from a load test run.
// The engine should tolerate a nil callback.
type LoadTestUpdateFunc func(update types.LoadTestUpdate)

// LoadTestRunner runs a load test and returns aggregated results.
// Implemented by Agent C (load test engine).
type LoadTestRunner interface {
	Run(ctx context.Context, cfg types.LoadTestConfig, onUpdate LoadTestUpdateFunc) (*types.LoadTestResult, error)
}
