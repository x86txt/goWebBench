# CONTEXT.md (Master State)

This file is the **single source of truth** for cross-session context: current architecture decisions, shared contracts, and a running transaction log.

## Project

- **Name**: `goWebBench`
- **Goal**: Full-stack web benchmarking tool (single-request timing + load testing) with **TUI** and **GUI** (Wails + Astro).
- **Plan**: `.cursor/plans/goWebBench-parallel-development.md`

## Current Status

- **Completed**:
  - Agent A foundation scaffold (Go module + shared types/interfaces + base tooling)
  - Agent B HTTP tracer (`internal/benchmark/` implementing `interfaces.BenchmarkRunner`)
  - Agent C load test engine (`internal/loadtest/` implementing `interfaces.LoadTestRunner`)
- **In progress**: None
- **Next**:
  - Agent D: TUI (depends on Agent B & C)
  - Agent E: GUI Backend (depends on Agent B & C)
  - Agent G: Export (depends on Agent B & C)
  - Integration: Test full workflow (TUI and GUI modes) with real HTTP requests

## Key Architecture Decisions (Foundation)

- **Shared contracts live in**:
  - `internal/types/` (config + results)
  - `internal/interfaces/` (module interfaces)
- **Duration unit across shared structs**:
  - `types.DurationMs` is an `int64` **milliseconds** value.
  - Reason: stable for JSON and Wails/TypeScript bindings; avoids `time.Duration` JSON nanoseconds ambiguity.

## Shared Types & Interfaces (Current)

- **Config**: `internal/types/config.go`
  - `types.RequestConfig`
  - `types.LoadTestConfig`, `types.ScenarioConfig`, `types.ScenarioStep`
- **Results**: `internal/types/result.go`
  - `types.TimingResult`, `types.TimingBreakdown`
  - `types.LoadTestUpdate`, `types.LoadTestResult`, `types.LatencySummary`
- **Interfaces**:
  - `internal/interfaces/benchmark.go` → `interfaces.BenchmarkRunner`
  - `internal/interfaces/loadtest.go` → `interfaces.LoadTestRunner`

## Tooling

- `Makefile` targets: `make test`, `make fmt`, `make tidy`, `make build-gui`
- Wails config: `wails.json` (frontend expected at `frontend/`)

## Known Notes / Risks

- Repo currently contains a `README.md` that references `goDnsBench`; we have **not** reconciled naming/docs yet (safe to do later).
- `make build-cli` is intentionally blocked until Agent D adds `cmd/goWebBench/main.go`.

## Transaction Log

### 2025-12-28

- **Transaction**: Agent A foundation scaffold
  - Added `go.mod` (`module github.com/x86txt/goWebBench`, `go 1.25`)
  - Added shared types:
    - `internal/types/config.go`
    - `internal/types/result.go`
  - Added shared interfaces:
    - `internal/interfaces/benchmark.go`
    - `internal/interfaces/loadtest.go`
  - Added tooling/config:
    - `Makefile`
    - `wails.json`

- **Transaction**: Scaffold tracked module directories (placeholders)
  - Added `.gitkeep` placeholders for agent-owned directories:
    - `cmd/goWebBench/`
    - `internal/benchmark/`
    - `internal/loadtest/`
    - `internal/tui/`
    - `internal/api/`
    - `internal/export/`
    - `frontend/`

- **Transaction**: Sanity checks
  - Ran `go fmt ./...`
  - Ran `go test ./...` (clean compile)
  - Ran `go mod tidy` (no changes)

- **Transaction**: Agent C load test engine implementation
  - Added `internal/loadtest/ratelimit.go` – Token bucket rate limiter with Wait/TryAcquire
  - Added `internal/loadtest/stats.go` – Statistics collector with percentile calculation (min/max/mean/median/p95/p99)
  - Added `internal/loadtest/scenario.go` – Weighted random and round-robin request selectors
  - Added `internal/loadtest/worker.go` – Worker pool with request-count and duration modes
  - Added `internal/loadtest/orchestrator.go` – Main orchestrator implementing `interfaces.LoadTestRunner`
  - Removed `internal/loadtest/.gitkeep` placeholder
  - Validated: `go build ./...`, `go vet ./...`, `go fmt ./...` all pass

- **Transaction**: Agent B HTTP tracer implementation
  - Added `internal/benchmark/request.go` – builds `http.Request` + `http.Client` from `types.RequestConfig`
  - Added `internal/benchmark/tracer.go` – `benchmark.Runner` implementing `interfaces.BenchmarkRunner` using `net/http/httptrace`
  - Added `internal/benchmark/tracer_test.go` – `httptest` unit tests (redirects, breakdown, connection reuse, invalid URL)
  - Removed `internal/benchmark/.gitkeep` placeholder
  - Validated: `go fmt ./...`, `go test ./...` all pass

- **Transaction**: Plan progress bookkeeping
  - Updated `.cursor/plans/goWebBench-parallel-development.md` todo statuses for Agents A/B/C to `completed`

