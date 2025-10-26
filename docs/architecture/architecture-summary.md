# Go Backend Architecture Overview

## 🚧 Current Status
- DDD folder layout (domain/application/infrastructure/shared) established; many handlers still return mock data while capability services are wired in.
- Google Wire powers dependency injection for HTTP handlers, repositories, and shared services.
- The new configuration service exposes `/api/v1/modes` and `/api/v1/capabilities`, enabling capability toggles per operational mode and customer.
- PLC and WMS integrations remain stubbed; tray queue, inventory, and diagnostics capabilities are being carved out in upcoming phases.
- Documentation is being realigned with the optimization roadmap in `docs/GO_BACKEND_OPTIMIZATION_PLAN.md`.

## 🏗️ Layered Architecture
```
go-backend/
├── cmd/server/                   # Application bootstrap & Wire injectors
├── internal/
│   ├── domain/                   # Capability-oriented domains (machine, inventory, tray, ...)
│   ├── application/              # Coarse services & use-case orchestration
│   ├── infrastructure/           # Adapters (config, persistence, http, simulator, ...)
│   └── shared/                   # Cross-cutting abstractions (types, constants)
├── pkg/                          # Reusable helpers (logging, response, ...)
└── config.yaml                   # Active environment configuration
```

### Domain Layer Highlights
- `domain/machine`, `domain/warehouse`, `domain/operator` provide emerging aggregates and service interfaces.
- Capability-oriented packages (`tray`, `inventory`, `diagnostics`) are being modelled; most handlers currently reference placeholder services until integrations land.

### Application Layer Highlights
- `internal/application/services` hosts coarse-grained services (machine, warehouse, config, etc.).
- `ConfigService` normalises capability metadata and merges mode/customer overrides for handler guards.
- Command/query buses exist as scaffolding for future segregation of reads vs writes.

### Infrastructure Layer Highlights
- `config` loads YAML/ENV configuration, applies runtime defaults, and exposes typed helpers.
- `http` contains Gin router/handlers, middleware, and capability-aware helper utilities.
- `database`, `persistence`, `websocket`, `simulator` directory stubs are ready for concrete adapters.

## 🎯 Capability & Mode Configuration
- `config.yaml` / `config.example.yaml` now ship canonical `active_mode`, `modes`, `capabilities`, and `customer_capabilities` blocks.
- Handlers call `helpers.RequireCapability` to gate routes (e.g., tray queue, machine operations) and detect simulation mode via config overrides.
- Future phases will persist capability decisions and expose management endpoints for mode switching and customer overrides.

## 🗺️ Roadmap Snapshot
1. **Foundation (In Progress)** – Finalise capability scaffolding, replace mock responses, document real contracts.
2. **Tray & Permissions** – Implement tray queue capability with PLC adapter abstraction and capability-aware RBAC.
3. **Inventory & Integrations** – Wire WMS client, inventory APIs, and data persistence.
4. **Diagnostics & Monitoring** – Device monitoring scheduler, diagnostics capability, telemetry endpoints.
5. **Observability & Testing** – Structured audit logging, metrics exporter, simulator-backed integration tests.

## 🧪 Testing Posture
- Unit coverage remains limited; new capability code will ship with table-driven tests (≥80% per touched package).
- `make test` / `make test-coverage` power backend CI checks; simulator-based integration suites are planned alongside capability rollout.

## 📚 References
- `docs/GO_BACKEND_OPTIMIZATION_PLAN.md` – Detailed optimization roadmap and phase breakdown.
- `docs/JAVA_BACKEND_IMPLEMENTATION_ROADMAP.md` – Legacy system parity references.
- `API-SPEC.md` – Contract expectations for `/api/v1` endpoints (update alongside capability work).
