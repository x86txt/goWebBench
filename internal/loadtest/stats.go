package loadtest

import (
	"sort"
	"sync"

	"github.com/x86txt/goWebBench/internal/types"
)

// StatsCollector collects and aggregates request statistics in real time.
type StatsCollector struct {
	mu sync.RWMutex

	latencies   []float64 // latencies in ms (unsorted)
	successes   int
	failures    int
	statusCodes map[int]int
	errors      map[string]int
	lastError   string

	bytesRead int64
}

// NewStatsCollector creates a new statistics collector.
func NewStatsCollector() *StatsCollector {
	return &StatsCollector{
		latencies:   make([]float64, 0, 1024),
		statusCodes: make(map[int]int),
		errors:      make(map[string]int),
	}
}

// RecordSuccess records a successful request.
func (sc *StatsCollector) RecordSuccess(latencyMs float64, statusCode int, bytesRead int64) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.latencies = append(sc.latencies, latencyMs)
	sc.successes++
	sc.statusCodes[statusCode]++
	sc.bytesRead += bytesRead
}

// RecordFailure records a failed request.
func (sc *StatsCollector) RecordFailure(latencyMs float64, errorMsg string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.latencies = append(sc.latencies, latencyMs)
	sc.failures++
	sc.errors[errorMsg]++
	sc.lastError = errorMsg
}

// Snapshot returns a copy of current statistics.
func (sc *StatsCollector) Snapshot() StatsSnapshot {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	// Copy latencies for percentile calculation
	latCopy := make([]float64, len(sc.latencies))
	copy(latCopy, sc.latencies)

	// Copy maps
	statusCopy := make(map[int]int, len(sc.statusCodes))
	for k, v := range sc.statusCodes {
		statusCopy[k] = v
	}

	errorCopy := make(map[string]int, len(sc.errors))
	for k, v := range sc.errors {
		errorCopy[k] = v
	}

	return StatsSnapshot{
		Latencies:   latCopy,
		Successes:   sc.successes,
		Failures:    sc.failures,
		StatusCodes: statusCopy,
		Errors:      errorCopy,
		LastError:   sc.lastError,
		BytesRead:   sc.bytesRead,
	}
}

// Reset clears all collected statistics.
func (sc *StatsCollector) Reset() {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.latencies = sc.latencies[:0]
	sc.successes = 0
	sc.failures = 0
	sc.statusCodes = make(map[int]int)
	sc.errors = make(map[string]int)
	sc.lastError = ""
	sc.bytesRead = 0
}

// StatsSnapshot is a point-in-time copy of collected statistics.
type StatsSnapshot struct {
	Latencies   []float64
	Successes   int
	Failures    int
	StatusCodes map[int]int
	Errors      map[string]int
	LastError   string
	BytesRead   int64
}

// TotalRequests returns the total number of requests (success + failure).
func (s StatsSnapshot) TotalRequests() int {
	return s.Successes + s.Failures
}

// LatencySummary computes percentile statistics from the latencies.
func (s StatsSnapshot) LatencySummary() types.LatencySummary {
	n := len(s.Latencies)
	if n == 0 {
		return types.LatencySummary{}
	}

	// Sort for percentile calculation
	sorted := make([]float64, n)
	copy(sorted, s.Latencies)
	sort.Float64s(sorted)

	var sum float64
	for _, v := range sorted {
		sum += v
	}

	return types.LatencySummary{
		MinMs:    types.DurationMs(sorted[0]),
		MaxMs:    types.DurationMs(sorted[n-1]),
		MeanMs:   sum / float64(n),
		MedianMs: types.DurationMs(percentile(sorted, 0.50)),
		P95Ms:    types.DurationMs(percentile(sorted, 0.95)),
		P99Ms:    types.DurationMs(percentile(sorted, 0.99)),
	}
}

// percentile computes the p-th percentile from a sorted slice.
// p should be between 0 and 1 (e.g., 0.95 for 95th percentile).
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}

	// Use linear interpolation method
	idx := p * float64(len(sorted)-1)
	lower := int(idx)
	upper := lower + 1
	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}

	weight := idx - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

// StatusCodesAsStrings returns status codes as string keys for types.LoadTestResult.
func (s StatsSnapshot) StatusCodesAsStrings() map[string]int {
	result := make(map[string]int, len(s.StatusCodes))
	for code, count := range s.StatusCodes {
		result[intToString(code)] = count
	}
	return result
}

// intToString converts an int to string without importing strconv.
func intToString(n int) string {
	if n == 0 {
		return "0"
	}

	neg := n < 0
	if neg {
		n = -n
	}

	// Max int64 is 19 digits
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}

	if neg {
		i--
		buf[i] = '-'
	}

	return string(buf[i:])
}
