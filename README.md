# PatchOps

A desktop application for AWS patch management — consolidating patch baselines, resource groups, maintenance windows, compliance, execution history, and live monitoring into a single dashboard.

## Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| Backend | **Go** | AWS API calls, data processing, SQLite caching |
| Frontend | **React 18 + TypeScript** | UI components, state management |
| Desktop | **Wails v2** | Native desktop app with Go backend + web frontend |
| Database | **SQLite** (CGO) | Local cache, settings, audit logs |
| Bundler | **Vite** | Dev server with HMR, production builds |
| AWS | **AWS SDK for Go v2** | Native SDK, no CLI dependency |

## Screenshots

| Fleet Dashboard | Compliance View |
|---|---|
| ![Fleet Dashboard](docs/screenshots/fleet-dashboard.png) | ![Compliance](docs/screenshots/compliance.png) |

| Maintenance Windows | Window Detail |
|---|---|
| ![Maintenance Windows](docs/screenshots/maintenance-windows.png) | ![Window Detail](docs/screenshots/maintenance-window-detail.png) |

| Instance Detail | Execution History |
|---|---|
| ![Instance Detail](docs/screenshots/instance-detail.png) | ![Execution History](docs/screenshots/execution-history.png) |

| Live Monitor | Settings |
|---|---|
| ![Live Monitor](docs/screenshots/live-monitor.png) | ![Settings](docs/screenshots/settings.png) |

| Search |
|---|
| ![Search](docs/screenshots/search.png) |

## Features

- **Fleet Dashboard** — summary cards, compliance bar, non-compliant instances, recent executions
- **Instance Detail** — per-instance patch list, compliance status, severity breakdown
- **Patch Compliance** — fleet-wide compliance view with filtering (All / Compliant / Non-Compliant)
- **Maintenance Windows** — window list with task pipeline view (pre-check, patch, post-check) and resource group targets
- **Patch Baselines** — custom and default baselines with detail view
- **Resource Groups** — groups with tag queries and member instances
- **Execution History** — per-window execution history with task invocations and command output
- **Live Monitor** — real-time polling during active patch runs with per-instance status cards
- **SSM Documents** — browse SSM documents used in tasks
- **Patching Calendar** — schedule visualization
- **Relationship Graph** — visual map of how instances, groups, windows, baselines, and tasks connect
- **Patch Preview** — preview what patches would be applied
- **Global Search** — typeahead search across instances, windows, baselines, groups, and executions
- **Console Panel** — collapsible log panel showing every command and event
- **Demo Mode** — seeded sample data so you can explore the full app without AWS access
- **Background Auto-Sync** — pulls data from AWS on connect, then refreshes on a configurable interval
- **API Gateway** — allow-list enforcement for all AWS API calls with toggle switches in Settings and audit logging

## Architecture

```mermaid
graph TB
    subgraph Desktop["PatchOps Binary"]
        direction TB
        subgraph Frontend["Frontend — React + TypeScript"]
            UI[Pages & Components]
            Search[Global Search]
            Console[Console Panel]
        end

        subgraph IPC["Wails v2 IPC"]
            Bind[Bound Methods]
        end

        subgraph Backend["Backend — Go"]
            Sync[Background Sync<br/><i>auto every 5 min</i>]
            Monitor[Live Monitor<br/><i>10s polling</i>]
            Gateway[API Gateway<br/><i>allowed_actions.json</i>]
        end

        subgraph Storage["Local Storage"]
            DB[(SQLite<br/>patchops.db)]
            Config[allowed_actions.json]
        end
    end

    subgraph AWS["AWS APIs"]
        SSM[SSM<br/><i>Patches, MWs, Compliance</i>]
        EC2[EC2<br/><i>Instance metadata</i>]
        RG[Resource Groups<br/><i>Group membership</i>]
        STS[STS<br/><i>Identity verification</i>]
    end

    UI -->|invoke| Bind
    Bind -->|read| DB
    Bind --> Gateway
    Gateway -->|check| Config
    Gateway -->|allowed| SSM & EC2 & RG & STS
    Sync -->|write| DB
    Sync --> Gateway
    Monitor --> Gateway
    Monitor -->|events| UI
    Sync -->|events| UI
```

```mermaid
graph LR
    subgraph Data Flow
        direction LR
        A[Connect to AWS] --> B[Background Sync]
        B --> C[AWS APIs]
        C --> D[SQLite Cache]
        D --> E[Pages read from cache]
        E --> F[Instant page loads]
    end

    subgraph Live Monitoring
        direction LR
        G[Select MW] --> H[Start Monitor]
        H --> I[Poll AWS every 10s]
        I --> J[Emit events to UI]
        J --> K[Real-time status cards]
    end
```

All pages read from SQLite cache. Background sync writes to SQLite. Every AWS API call is gated through `allowed_actions.json` — disable an action and it's blocked before reaching AWS.

## Prerequisites

- **Go** 1.21+ — https://go.dev/dl/
- **Node.js** 18+ — https://nodejs.org
- **Wails CLI** — `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **GCC** (Windows) — `choco install mingw` (needed for CGO/SQLite)

## Getting Started

```bash
# Clone
git clone https://github.com/GitMoreDeMore/patchops-client.git
cd patchops-client

# Install frontend deps
cd frontend && npm install && cd ..

# Dev mode (hot reload)
wails dev

# Or use task runner
task dev
```

### Windows (PowerShell)

```powershell
# One-time setup (ensures Go, Wails, MinGW on PATH)
.\scripts\setup.ps1

# Dev mode
.\scripts\dev.ps1

# Build release
.\scripts\build.ps1
```

### Build Release

```bash
wails build -ldflags "-s -w" -trimpath
```

Output: `build/bin/patchops.exe` (Windows) or `build/bin/patchops` (macOS/Linux)

## Portable Deployment

PatchOps is fully portable. Copy the binary to any folder and run it — no installer, no runtime dependencies.

```
PatchOps/
  patchops.exe            # The binary
  allowed_actions.json    # Auto-created on first run
  patchops.db             # Auto-created, local SQLite cache
```

## AWS Configuration

On first launch, go to **Settings** to configure your AWS profile and region. PatchOps reads credentials from:

1. Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`)
2. AWS credentials file (`~/.aws/credentials`)
3. SSO via cached tokens (`aws sso login --profile <name>`)

### Read-Only

All 17 AWS API calls are **read-only** (Describe / List / Get). No write operations. See the full list in Settings under "Allowed AWS API Actions" or in the gateway source.

### API Gateway

Every AWS call passes through a gateway that checks `allowed_actions.json` before executing. Toggle individual actions on/off in Settings. Disabled actions are blocked before reaching AWS. All calls are audit-logged.

## Project Structure

```
patchops-client/
  main.go                    # Wails entry point
  app.go                     # App struct, all bound methods
  wails.json                 # Wails config
  Taskfile.yml               # Task runner (build, dev, test, etc.)
  frontend/                  # React + TypeScript UI
    src/
      App.tsx                # Root component, routing, layout
      lib/
        types.ts             # TypeScript interfaces
        components/          # Reusable UI components
        pages/               # Page views
        wailsjs/             # Auto-generated Wails bindings
  internal/                  # Go backend packages
    aws/                     # AWS SDK client, credentials, API calls
    database/                # SQLite schema, migrations, CRUD
    demo/                    # Demo mode data seeder
    gateway/                 # API allow-list enforcement + audit
    graph/                   # Relationship graph builder
    monitor/                 # Live patch run polling
    search/                  # Cross-entity search
    sync/                    # Background sync engine
    types/                   # Shared data types
  scripts/                   # PowerShell helpers for Windows dev
```

## License

Proprietary. Internal use only.
