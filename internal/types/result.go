package types

// TimingBreakdown is an httpstat-style breakdown of a single HTTP request.
type TimingBreakdown struct {
	DNSLookupMs        DurationMs `json:"dnsLookupMs,omitempty"`
	TCPConnectMs       DurationMs `json:"tcpConnectMs,omitempty"`
	TLSHandshakeMs     DurationMs `json:"tlsHandshakeMs,omitempty"`
	ServerProcessingMs DurationMs `json:"serverProcessingMs,omitempty"` // aka TTFB (server wait)
	ContentTransferMs  DurationMs `json:"contentTransferMs,omitempty"`
	TotalMs            DurationMs `json:"totalMs,omitempty"`
}

// TimingResult is the result of a single request timing test.
type TimingResult struct {
	Request RequestConfig `json:"request"`

	// Start/End are Unix timestamps in milliseconds.
	StartUnixMs int64 `json:"startUnixMs,omitempty"`
	EndUnixMs   int64 `json:"endUnixMs,omitempty"`

	StatusCode int    `json:"statusCode,omitempty"`
	Proto      string `json:"proto,omitempty"` // e.g. "HTTP/1.1", "HTTP/2.0"

	RemoteAddr       string `json:"remoteAddr,omitempty"`
	ConnectionReused bool   `json:"connectionReused,omitempty"`

	BytesRead int64 `json:"bytesRead,omitempty"`

	Timings TimingBreakdown `json:"timings"`

	// Error is a human-readable error string (empty on success).
	Error string `json:"error,omitempty"`
}

// LatencySummary summarizes latencies in milliseconds.
type LatencySummary struct {
	MinMs    DurationMs `json:"minMs,omitempty"`
	MaxMs    DurationMs `json:"maxMs,omitempty"`
	MeanMs   float64    `json:"meanMs,omitempty"`
	MedianMs DurationMs `json:"medianMs,omitempty"`
	P95Ms    DurationMs `json:"p95Ms,omitempty"`
	P99Ms    DurationMs `json:"p99Ms,omitempty"`
}

// LoadTestUpdate is emitted during a load test run for real-time UIs.
type LoadTestUpdate struct {
	ElapsedMs DurationMs `json:"elapsedMs,omitempty"`

	TotalRequests int `json:"totalRequests,omitempty"`
	Successes     int `json:"successes,omitempty"`
	Failures      int `json:"failures,omitempty"`

	RequestsPerSecond float64 `json:"requestsPerSecond,omitempty"`

	Latency LatencySummary `json:"latency,omitempty"`

	// LastError is a best-effort recent error (if any).
	LastError string `json:"lastError,omitempty"`
}

// LoadTestResult is the final aggregated result of a load test run.
type LoadTestResult struct {
	Config LoadTestConfig `json:"config"`

	StartedUnixMs int64      `json:"startedUnixMs,omitempty"`
	EndedUnixMs   int64      `json:"endedUnixMs,omitempty"`
	DurationMs    DurationMs `json:"durationMs,omitempty"`

	TotalRequests int `json:"totalRequests,omitempty"`
	Successes     int `json:"successes,omitempty"`
	Failures      int `json:"failures,omitempty"`

	RequestsPerSecond float64 `json:"requestsPerSecond,omitempty"`

	Latency LatencySummary `json:"latency,omitempty"`

	// StatusCodes maps HTTP status code (as string) to count.
	StatusCodes map[string]int `json:"statusCodes,omitempty"`

	// Errors maps error string to count.
	Errors map[string]int `json:"errors,omitempty"`
}
