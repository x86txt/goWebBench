package types

import "time"

// DurationMs represents a duration in milliseconds.
//
// We intentionally use a millisecond integer for shared config/result types because:
// - It’s stable for JSON and Wails/TypeScript bindings (a plain number).
// - It avoids ambiguity around time.Duration JSON encoding (nanoseconds).
type DurationMs int64

func (d DurationMs) Duration() time.Duration { return time.Duration(d) * time.Millisecond }

func DurationMsFrom(d time.Duration) DurationMs { return DurationMs(d.Milliseconds()) }

// RequestConfig defines a single HTTP request.
// This is used for both single-request timing tests and load tests.
type RequestConfig struct {
	URL     string            `json:"url"`
	Method  string            `json:"method,omitempty"`  // default: GET
	Headers map[string]string `json:"headers,omitempty"` // request headers
	Body    string            `json:"body,omitempty"`    // request body (raw string)

	// TimeoutMs is a per-request timeout. 0 means "use the caller/default".
	TimeoutMs DurationMs `json:"timeoutMs,omitempty"`

	// Transport/behavior knobs. These are intentionally simple; Agent B can expand as needed.
	InsecureSkipVerify bool `json:"insecureSkipVerify,omitempty"`
	FollowRedirects    bool `json:"followRedirects,omitempty"` // default: true
	MaxRedirects       int  `json:"maxRedirects,omitempty"`    // default: 10 (when FollowRedirects is true)

	DisableCompression bool `json:"disableCompression,omitempty"`
	DisableKeepAlives  bool `json:"disableKeepAlives,omitempty"`
}

// ScenarioStep is one selectable request in a scenario.
// Weight controls selection probability in weighted scenarios (defaults to 1).
type ScenarioStep struct {
	Name    string        `json:"name,omitempty"`
	Request RequestConfig `json:"request"`
	Weight  int           `json:"weight,omitempty"`
}

// ScenarioConfig defines how load tests choose requests to execute.
type ScenarioConfig struct {
	Steps []ScenarioStep `json:"steps"`
}

// LoadTestConfig defines a load test run.
//
// Mode is determined by fields:
// - If TotalRequests > 0: run until that many requests have completed.
// - Else if DurationMs > 0: run until the duration elapses.
// - Else: invalid config.
type LoadTestConfig struct {
	Scenario ScenarioConfig `json:"scenario"`

	// Concurrency is the number of worker goroutines issuing requests in parallel.
	Concurrency int `json:"concurrency"`

	// MaxRPS limits overall request rate (token bucket). 0 means unlimited.
	MaxRPS float64 `json:"maxRps,omitempty"`

	// DurationMs is the wall-clock duration for duration-based runs.
	DurationMs DurationMs `json:"durationMs,omitempty"`

	// TotalRequests is the number of requests for request-count-based runs.
	TotalRequests int `json:"totalRequests,omitempty"`

	// UpdateIntervalMs controls how frequently the engine emits progress updates.
	// 0 means "engine default".
	UpdateIntervalMs DurationMs `json:"updateIntervalMs,omitempty"`

	// Seed makes weighted selection deterministic when set (0 means "random").
	Seed int64 `json:"seed,omitempty"`
}
