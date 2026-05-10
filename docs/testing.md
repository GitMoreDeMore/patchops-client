# PatchOps Testing Guide

## Overview

PatchOps uses a two-layer testing strategy:

| Layer | Tool | Count | What it covers |
|-------|------|-------|---------------|
| Go backend | `go test` | 34 tests | Database CRUD, app logic, gateway permissions |
| React frontend | Vitest + Testing Library | 26 tests | Pure functions, component rendering |

All tests run **without** AWS credentials, network access, or a running Wails app.

## Prerequisites

The root Go package (`app_test.go`) shares its package with `main.go`, which uses `//go:embed` to bundle frontend assets. The embedded filenames include **Vite content hashes** (e.g. `index-CwWIGUwy.css`), so the built frontend must exist on disk for `go test` to compile the root package.

```bash
# Required before running root-package Go tests (after clean or fresh clone)
task frontend:build
```

**When this matters:**
- After `task clean` (deletes `frontend/dist`)
- After a fresh clone (no `frontend/dist` yet)
- If `task dev` was running during a test run (dev server can rebuild mid-test, changing asset hashes)

**When it doesn't matter:**
- Subpackage tests (`go test ./internal/...`) skip the root package entirely and always work
- Once built, you can run `task test:all` repeatedly without rebuilding

## Running Tests

```bash
# Go tests (with race detector)
go test -race ./...

# Frontend tests
cd frontend && npm test

# Both (via Taskfile)
task test:all

# Go coverage report
task test:coverage
```

## Architecture: Interfaces for Testability

The original codebase had concrete types wired directly — `app.go` held a `*database.DB`, `*aws.Client`, and `*gateway.Gateway`. This made it impossible to test app logic without a real database and live AWS connection.

We introduced three interfaces that the concrete types already satisfy:

### `database.Store` (`internal/database/store.go`)

Defines every method on `*DB` (~75 methods). Consumers (`app.go`, `sync.go`, `gateway.go`, `search.go`, `graph.go`, `demo.go`) accept `database.Store` instead of `*database.DB`.

- **Real implementation**: `*database.DB` (unchanged — satisfies the interface as-is)
- **Test double**: `testutil.MockStore` — struct with function fields
- **In-memory DB**: `database.OpenAt(":memory:")` for database-layer tests

### `aws.AWSClient` (`internal/aws/interfaces.go`)

Wraps `*aws.Client`'s public methods: `Configure`, `IsConfigured`, `TestConnection`, `SSM()`, `EC2()`, `RG()`, and the higher-level helpers (`GetPatchBaseline`, `GetCommandOutput`, `GetCommandSteps`, `GetStepOutput`).

- **Real implementation**: `*aws.Client`
- **Test double**: `testutil.MockAWSClient`

### `gateway.Checker` (`internal/gateway/interfaces.go`)

Wraps `*gateway.Gateway`'s public methods: `Check`, `CheckAndReport`, `LogAudit`, `GetConfig`, `Reload`, `Toggle`, `GetAuditLog`, `AddSessionOverride`, `RemoveSessionOverride`.

- **Real implementation**: `*gateway.Gateway`
- **Test double**: `testutil.MockGateway`

All three have compile-time checks (`var _ Interface = (*ConcreteType)(nil)`) so the build fails if the interface drifts from the implementation.

## Mock Pattern

Mocks use **function fields** (no framework). Set only the fields your test needs:

```go
db := &testutil.MockStore{
    GetAllPatchStatesFn: func() ([]types.PatchComplianceItem, error) {
        return []types.PatchComplianceItem{
            {InstanceID: "i-001", ComplianceStatus: "NON_COMPLIANT", MissingCount: 3},
        }, nil
    },
}
app := &App{db: db, aws: &testutil.MockAWSClient{}, gateway: &testutil.MockGateway{}}
items, err := app.GetAttentionItems()
```

Unset function fields return safe zero values (empty slices, nil errors, false booleans).

## Test Files

### Go

| File | Tests | Strategy |
|------|-------|----------|
| `internal/database/database_test.go` | 18 | Real in-memory SQLite via `OpenAt(":memory:")` |
| `app_test.go` | 9 | Mocked dependencies (`MockStore`, `MockAWSClient`, `MockGateway`) |
| `internal/gateway/gateway_test.go` | 7 | Direct struct construction (no DB or filesystem) |

#### Database Tests (`internal/database/database_test.go`)

Tests the real SQL queries against an in-memory SQLite database. Each test gets a fresh database via `newTestDB(t)`.

Covers:
- Settings CRUD (get/set/upsert, int conversion, fallbacks)
- Instance upsert, lookup, name map
- Patch state upsert and joined queries
- Patch replace (transaction + delete + reinsert)
- Maintenance window CRUD with boolean conversion
- Execution CRUD, recent/all queries
- Baseline CRUD with is_default flag
- Fleet summary (aggregation across instances, patches, windows)
- Attention config JSON round-trip through settings
- ClearAllData (demo mode cleanup)
- Window tasks, targets, operation map
- SSM document CRUD and existence check
- Resource groups with member resolution

#### App Tests (`app_test.go`)

Tests the business logic in `app.go` with all dependencies mocked. Creates an `App` via `newTestApp()` which returns the app + its three mocks.

Covers:
- `GetAttentionConfig` — default config when no setting exists, config from DB
- `SetAttentionConfig` — JSON serialization to settings table
- `GetAttentionItems` — all disabled returns empty, non-compliant detection with severity, failed executions within/outside lookback window, offline instances, threshold filtering
- `GetFleetSummary` — pass-through to database
- `GetSyncInterval` — default value (300s)

**Note**: Methods that call `runtime.EventsEmit` (Wails context) cannot be tested without a running Wails app. Gateway-blocked method tests are skipped for this reason.

#### Gateway Tests (`internal/gateway/gateway_test.go`)

Tests the gateway's allow/block logic using direct struct construction (no DB, no filesystem).

Covers:
- Empty config blocks all actions
- Configured actions are allowed
- Case-insensitive matching
- `CheckAndReport` boolean wrapper
- Session overrides (add/remove)
- Toggle add/remove (in-memory only)
- `GetConfig` returns current state

### Frontend

| File | Tests | What |
|------|-------|------|
| `src/lib/useSyncRefresh.test.ts` | 6 | `formatRelativeTime` — seconds, minutes, hours, edge cases |
| `src/lib/exportCSV.test.ts` | 5 | CSV generation, escaping, empty data, transforms, missing fields |
| `src/lib/components/StatusIndicator.test.tsx` | 9 | Badge colors for all status categories |
| `src/lib/components/SummaryCard.test.tsx` | 6 | Label/value rendering, color variants, zero values |

#### Test Setup (`src/test/setup.ts`)

Mocks the Wails runtime (`window.runtime` and `window.go.main.App`) so components that call `invoke()` or `listen()` don't crash. The default mock returns `undefined` for all backend calls.

#### Mock Invoke Helper (`src/test/mockInvoke.ts`)

Per-test helper to configure backend responses:

```typescript
import { mockInvoke } from "../test/mockInvoke";

mockInvoke({
  GetFleetSummary: { total_instances: 42, compliant_count: 40 },
  GetAttentionItems: [],
});
```

## What's NOT Tested (and Why)

| Area | Reason |
|------|--------|
| `main.go` | Wails bootstrap — no logic |
| `internal/aws/*.go` | Direct SDK calls (Amazon's responsibility) |
| `internal/sync/sync.go` | Requires real AWS responses; covered by integration testing |
| `internal/demo/demo.go` | Static seed data |
| Charts (DonutChart, BarChart) | SVG rendering — visual, not logical |
| Sidebar, Breadcrumb | No logic, purely structural |
| CSS/styling | Visual — use manual testing or visual regression tools |
| Methods calling `runtime.EventsEmit` | Requires running Wails context |

## Adding New Tests

### Go: Testing a new `app.go` method

1. Use `newTestApp()` to get mocked dependencies
2. Set the mock function fields your method calls
3. Call the method and assert the result

```go
func TestMyNewMethod(t *testing.T) {
    app, db, _, _ := newTestApp()
    db.GetAllInstancesFn = func() ([]types.ManagedInstance, error) {
        return []types.ManagedInstance{{InstanceID: "i-001"}}, nil
    }
    result, err := app.MyNewMethod()
    if err != nil { t.Fatal(err) }
    // assertions...
}
```

### Go: Testing a new database method

1. Use `newTestDB(t)` to get a fresh in-memory database
2. Seed data with existing upsert methods
3. Call your new method and verify

```go
func TestMyNewQuery(t *testing.T) {
    db := newTestDB(t)
    db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-001", PingStatus: "Online"})
    // test your new query...
}
```

**Important**: If you add a new method to `*DB`, you must also add it to the `Store` interface in `store.go` and to `MockStore` in `testutil/mockdb.go`, or the build will fail.

### Frontend: Testing a new component

```tsx
import { render, screen } from "@testing-library/react";
import MyComponent from "./MyComponent";

it("renders correctly", () => {
    render(<MyComponent prop="value" />);
    expect(screen.getByText("expected text")).toBeInTheDocument();
});
```

For components that call the backend, use `mockInvoke`:

```tsx
import { mockInvoke } from "../../test/mockInvoke";

beforeEach(() => {
    mockInvoke({ GetData: { items: [] } });
});
```

## File Map

```
├── app_test.go                              # App logic tests (mocked deps)
├── internal/
│   ├── database/
│   │   ├── store.go                         # Store interface (75 methods)
│   │   ├── testhelpers.go                   # OpenAt() for in-memory SQLite
│   │   └── database_test.go                 # DB layer tests (real SQLite)
│   ├── aws/
│   │   └── interfaces.go                    # AWSClient interface
│   ├── gateway/
│   │   ├── interfaces.go                    # Checker interface
│   │   └── gateway_test.go                  # Gateway tests (no DB/filesystem)
│   └── testutil/
│       ├── mockdb.go                        # MockStore
│       ├── mockaws.go                       # MockAWSClient
│       └── mockgateway.go                   # MockGateway
├── frontend/
│   ├── vite.config.ts                       # Vitest config block
│   ├── src/
│   │   ├── test/
│   │   │   ├── setup.ts                     # Wails runtime mock
│   │   │   └── mockInvoke.ts                # Per-test backend mock helper
│   │   └── lib/
│   │       ├── useSyncRefresh.test.ts       # formatRelativeTime tests
│   │       ├── exportCSV.test.ts            # CSV generation tests
│   │       └── components/
│   │           ├── StatusIndicator.test.tsx  # Badge color tests
│   │           └── SummaryCard.test.tsx      # Card rendering tests
└── Taskfile.yml                             # test, test:coverage, test:all tasks
```
