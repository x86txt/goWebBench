---
name: Parallel Agent Development Strategy
overview: Organize the goWebBench implementation into independent work units that can be developed in parallel by multiple agents, with clear interfaces and shared types defined upfront to avoid conflicts.
todos:
  - id: agent-a-foundation
    content: "Agent A: Create foundation - go.mod, shared types, interfaces, project structure"
    status: completed
  - id: agent-b-tracer
    content: "Agent B: Implement HTTP tracer with httptrace hooks (DNS, TCP, TLS, TTFB, transfer)"
    status: completed
    dependencies:
      - agent-a-foundation
  - id: agent-c-loadtest
    content: "Agent C: Implement load test engine (worker pool, rate limiting, stats aggregation, scenarios)"
    status: completed
    dependencies:
      - agent-a-foundation
      - agent-b-tracer
  - id: agent-d-tui
    content: "Agent D: Build Bubbletea TUI with timing visualization and load test dashboard"
    status: pending
    dependencies:
      - agent-b-tracer
      - agent-c-loadtest
  - id: agent-e-gui-backend
    content: "Agent E: Create Wails bindings (app.go) exposing benchmark and load test methods"
    status: pending
    dependencies:
      - agent-b-tracer
      - agent-c-loadtest
  - id: agent-f-gui-frontend
    content: "Agent F: Build Astro frontend with charts (waterfall, latency, throughput) and configuration UI"
    status: pending
    dependencies:
      - agent-e-gui-backend
  - id: agent-g-export
    content: "Agent G: Implement export functionality (JSON, CSV, HTML reports)"
    status: pending
    dependencies:
      - agent-b-tracer
      - agent-c-loadtest
  - id: integration-testing
    content: "Integration: Test full workflow (TUI and GUI modes) with real HTTP requests"
    status: pending
    dependencies:
      - agent-d-tui
      - agent-f-gui-frontend
  - id: ci-go-tests
    content: "After MVP functional: Add comprehensive *_test.go files for CI (go test ./...)"
    status: pending
    dependencies:
      - agent-b-tracer
      - agent-c-loadtest
---

# goWebBench - Parallel Development Strategy

## Core Principle

Define **interfaces and shared types first**, then assign independent modules to different agents.

## Development Phases

### Phase 1: Foundation (Single Agent - Sequential)

**Agent A** sets up the foundation:

- Project scaffolding (`go.mod`, `wails.json`, directory structure)
- Shared type definitions (`internal/types/`)
- Core interfaces for timing and load testing

### Phase 2: Parallel Development (Multiple Agents)

```mermaid
graph TB
    subgraph phase1 [Phase 1: Foundation - Agent A]
        Scaffold[Project Scaffolding]
        Types[Shared Types]
        Interfaces[Core Interfaces]
    end
    
    subgraph phase2 [Phase 2: Parallel - Agents B, C, D, E]
        AgentB[Agent B:<br/>HTTP Tracer]
        AgentC[Agent C:<br/>Load Test Engine]
        AgentD[Agent D:<br/>TUI]
        AgentE[Agent E:<br/>GUI Backend]
    end
    
    subgraph phase3 [Phase 3: Dependent - Agents F, G]
        AgentF[Agent F:<br/>GUI Frontend]
        AgentG[Agent G:<br/>Export/Charts]
    end
    
    Scaffold --> Types
    Types --> Interfaces
    Interfaces --> AgentB
    Interfaces --> AgentC
    Interfaces --> AgentD
    Interfaces --> AgentE
    AgentB --> AgentC
    AgentB --> AgentD
    AgentB --> AgentE
    AgentC --> AgentD
    AgentC --> AgentE
    AgentE --> AgentF
    AgentB --> AgentG
    AgentC --> AgentG
```

## Work Division

### **Agent A: Foundation** (Sequential - Must Complete First)

**Files:**

- `go.mod` with module `github.com/x86txt/goWebBench`
- `internal/types/result.go` - Shared result types
- `internal/types/config.go` - Configuration types
- `internal/interfaces/benchmark.go` - Benchmark interface
- `internal/interfaces/loadtest.go` - Load test interface
- `wails.json` - Wails configuration
- `Makefile` - Build commands

**Dependencies:** None

**Deliverables:**

- Shared type definitions all agents will use
- Interface contracts for core operations
- Project structure ready for parallel work

---

### **Agent B: HTTP Tracer** (Independent)

**Files:**

- `internal/benchmark/tracer.go` - httptrace implementation
- `internal/benchmark/request.go` - Request builder
- `internal/benchmark/tracer_test.go` - Unit tests with httptest

**Dependencies:**

- ✅ `internal/types/result.go` (from Agent A)
- ✅ `internal/interfaces/benchmark.go` (from Agent A)

**Work Scope:**

- Implement `net/http/httptrace` hooks for DNS, TCP, TLS, TTFB
- Single request timing measurement
- Error handling and connection reuse
- **No dependency on load testing or UI**

**Testing Strategy:**

- Use `net/http/httptest` for deterministic tests
- Mock DNS resolver for controlled timing
- Self-signed TLS certificates for HTTPS testing

---

### **Agent C: Load Test Engine** (Depends on B)

**Files:**

- `internal/loadtest/orchestrator.go` - Worker pool
- `internal/loadtest/worker.go` - Request workers
- `internal/loadtest/ratelimit.go` - Rate limiting
- `internal/loadtest/stats.go` - Statistics aggregation
- `internal/loadtest/scenario.go` - Multi-URL scenarios
- `internal/loadtest/*_test.go` - Unit tests

**Dependencies:**

- ✅ `internal/types/` (from Agent A)
- ✅ `internal/interfaces/` (from Agent A)
- ✅ `internal/benchmark/tracer.go` (from Agent B) - **uses HTTP tracer**

**Work Scope:**

- Worker pool with configurable concurrency
- Rate limiting using token bucket
- Real-time statistics (percentiles, histograms)
- Scenario support (multi-URL, weighted distribution)
- **No dependency on UI components**

**Testing Strategy:**

- Mock HTTP client for controlled timing
- In-memory statistics collection
- Deterministic rate limiting tests

---

### **Agent D: TUI** (Depends on B & C)

**Files:**

- `internal/tui/app.go` - Main Bubbletea model
- `internal/tui/views/timing.go` - Timing breakdown view
- `internal/tui/views/loadtest.go` - Load test dashboard
- `internal/tui/styles.go` - Lipgloss styling
- `cmd/goWebBench/main.go` - Entry point with `--tui` flag

**Dependencies:**

- ✅ `internal/benchmark/` (from Agent B)
- ✅ `internal/loadtest/` (from Agent C)
- ✅ `internal/types/` (from Agent A)

**Work Scope:**

- Bubbletea application structure
- Single request timing visualization (httpstat-style)
- Load test progress dashboard
- Keyboard navigation
- **No dependency on GUI or Wails**

**Testing Strategy:**

- Mock benchmark results for UI rendering
- Test view updates with sample data

---

### **Agent E: GUI Backend (Wails Bindings)** (Depends on B & C)

**Files:**

- `app.go` - Wails App struct with bound methods
- `internal/api/benchmark.go` - Benchmark API methods
- `internal/api/loadtest.go` - Load test API methods
- `internal/api/events.go` - Event emission for frontend

**Dependencies:**

- ✅ `internal/benchmark/` (from Agent B)
- ✅ `internal/loadtest/` (from Agent C)
- ✅ `internal/types/` (from Agent A)

**Work Scope:**

- Wails method bindings (`RunTimingTest`, `StartLoadTest`, etc.)
- Context management for async operations
- Event emission for real-time updates
- Error handling and response formatting
- **No dependency on frontend code**

**Testing Strategy:**

- Unit tests for API methods
- Mock Wails context

---

### **Agent F: GUI Frontend (Astro + Charts)** (Depends on E)

**Files:**

- `frontend/src/pages/index.astro` - Main page
- `frontend/src/components/ConfigPanel.astro` - Request config
- `frontend/src/components/TimingWaterfall.tsx` - Waterfall chart
- `frontend/src/components/LatencyChart.tsx` - Latency histogram
- `frontend/src/components/ThroughputChart.tsx` - Throughput over time
- `frontend/src/lib/stores/results.ts` - State management
- `frontend/package.json` - Dependencies (Recharts, etc.)

**Dependencies:**

- ✅ `app.go` and Wails bindings (from Agent E)
- ✅ Auto-generated `wailsjs/` bindings

**Work Scope:**

- Astro page layout
- React components for charts (using Recharts)
- Real-time updates via Wails events
- Configuration UI forms
- Results table
- **No dependency on backend implementation details**

**Testing Strategy:**

- Component testing with mock data
- Visual regression testing

---

### **Agent G: Export & Advanced Features** (Depends on B & C)

**Files:**

- `internal/export/json.go` - JSON exporter
- `internal/export/csv.go` - CSV exporter
- `internal/export/html.go` - HTML report generator
- Integration with GUI for export UI

**Dependencies:**

- ✅ `internal/benchmark/` (from Agent B)
- ✅ `internal/loadtest/` (from Agent C)
- ✅ `internal/types/` (from Agent A)

**Work Scope:**

- Export result data to JSON/CSV
- Standalone HTML reports with embedded charts
- Export UI integration
- **Can work in parallel with Agents D, E, F**

---

## Dependency Graph Summary

```
Phase 1 (Sequential):
A: Foundation → [Types, Interfaces, Config]

Phase 2 (Parallel after A completes):
B: HTTP Tracer (uses Types/Interfaces)
C: Load Test Engine (uses Types/Interfaces + HTTP Tracer)
D: TUI (uses HTTP Tracer + Load Test Engine)
E: GUI Backend (uses HTTP Tracer + Load Test Engine)

Phase 3 (Parallel after E completes):
F: GUI Frontend (uses GUI Backend)

Phase 4 (Can run anytime after B & C):
G: Export (uses HTTP Tracer + Load Test Engine)
```

## Conflict Prevention Strategy

### 1. **Shared Types Contract**

All agents agree on types defined by Agent A:

```go
// internal/types/result.go
type TimingResult struct {
    DNSLookup     time.Duration
    TCPConnection time.Duration
    TLSHandshake  time.Duration
    ServerProcess time.Duration
    ContentTransfer time.Duration
    // ...
}
```

### 2. **Interface Contracts**

Agents implement interfaces defined by Agent A:

```go
// internal/interfaces/benchmark.go
type BenchmarkRunner interface {
    RunTimingTest(ctx context.Context, req RequestConfig) (*TimingResult, error)
}
```

### 3. **File Ownership**

Each agent owns a distinct directory:

- Agent B: `internal/benchmark/`
- Agent C: `internal/loadtest/`
- Agent D: `internal/tui/`
- Agent E: `app.go`, `internal/api/`
- Agent F: `frontend/`
- Agent G: `internal/export/`

### 4. **Integration Points**

- Wails bindings (Agent E) generate TypeScript in `frontend/src/lib/wailsjs/`
- Agents can work on their modules without touching shared code after Phase 1

## Communication Protocol

1. **Agent A** creates PR with foundation, gets approval
2. **Agents B, C, D, E** create separate branches from foundation
3. Agents work in parallel on their modules
4. Each agent creates PR when module is complete
5. Integration testing happens when all modules merge

## Success Criteria Per Agent

- ✅ **Agent A**: All agents can import and use shared types
- ✅ **Agent B**: Can measure timing of a single HTTP request
- ✅ **Agent C**: Can run concurrent load tests and collect stats
- ✅ **Agent D**: TUI runs and displays results
- ✅ **Agent E**: GUI backend methods are callable from frontend
- ✅ **Agent F**: GUI displays charts and real-time updates
- ✅ **Agent G**: Results can be exported to JSON/CSV/HTML
