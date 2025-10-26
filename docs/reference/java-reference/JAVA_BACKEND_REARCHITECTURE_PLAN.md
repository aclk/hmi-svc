# Java HMI Backend Re-Architecture Plan

## 1. Goals & Constraints
- **Customer-Centric Customisation**: expose all capabilities (PLC control, queue handling, diagnostics, inventory, permissions) as configurable modules so deployments can enable/disable features per customer or per VLM installation.
- **Dual Mode Support**: model "Local/Debug" vs "Remote/Production" as first-class modes with clear capability toggles, not code-path limitations; allow future expansion (e.g., auto, maintenance, hybrid).
- **Internationalisation**: centralise language resources for APIs, logs, UI payloads, and ensure new modules consume locale-aware messages by default.
- **Extensibility & Simulation**: maintain hardware abstraction layers so simulated PLC/laser workflows can run along side real hardware, enabling automated tests and demos.
- **Backwards Compatibility (selective)**: only retain routes needed by refactored clients; legacy `/api` proxy layer will be retired with the existing clients.
- **Operational Transparency**: standardise health metrics, structured logging, and failure-handling to support remote deployments and SLA monitoring.

## 2. Guiding Principles
- **Capability Card Pattern**: decompose business behaviour into self-contained services (e.g., `TrayQueueCapability`, `InventorySyncCapability`, `DeviceDiagnosticsCapability`). Each card defines inputs, outputs, configuration knobs, and dependencies.
- **Configuration-Driven Behaviour**: use a unified configuration layer (database + YAML + feature flags) to express customer-specific requirements; avoid embedding behaviour switches in code constants.
- **API Surface Consistency**: introduce versioned resources (e.g., `/api/v1/queues`, `/api/v1/devices`, `/api/v1/inventory`) with consistent request/response envelopes and error semantics.
- **Event-Driven Updates**: prefer events/WebSocket topics for real-time interactions, backed by persistent state that can survive restarts and support replay.
- **Testability**: provide mocks/adapters for PLC, host WMS, and peripherals so scenarios can be validated without physical hardware.
- **Security & Permissions**: extend RBAC to cover capability toggles (e.g., user has PLC-write ability, inventory approval, diagnostics) and expose configuration per customer.

## 3. Target Architecture Overview

### 3.1 Logical Layers
- **Interface Layer**: REST APIs, GraphQL (optional), WebSocket/STOMP topics.
- **Application Layer**: orchestrations built from capability cards, implementing workflows like "ProcessTrayQueue", "ConfirmInventory", "PerformDiagnostics".
- **Domain Services**: PLC control, queue orchestration, WMS integration, permissions, logging, diagnostics.
- **Infrastructure**: hardware adapters (PLC, laser, display), host clients, persistence repositories, cache layers, messaging hub.
- **Configuration & Feature Flags**: central service providing runtime configuration (mode, enabled capabilities, customer-specific parameters).

### 3.2 Capability Catalogue (initial set)
- `ModeManagementCapability` – manages operational modes, exposes API to switch and query, notifies other capabilities via event bus.
- `TrayQueueCapability` – handles queue ingestion, PLC dispatch, state machine transitions, operator permissions.
- `InventoryCapability` – interfaces with WMS for instruction fetch/confirmation, includes reconciliation rules.
- `DiagnosticsCapability` – wraps text display, laser, and other hardware tests, with simulation support.
- `DeviceMonitorCapability` – encapsulates WebSocket tasks, health checks, telemetry streaming.
- `PermissionCapability` – extends RBAC to cover capability-level access control and tray-specific rights.
- `AuditLoggingCapability` – standardises operator/error logging and ensures internationalisation of messages.
- `IntegrationCapability` – handles signed host requests, token management, endpoint routing, and error policies.

Each capability card exposes:
- API endpoints (REST/WebSocket commands) it serves.
- Required configuration keys (mode, feature flags, external endpoints).
- Dependencies (services, repos, hardware adapters).
- Events emitted/consumed (e.g., `tray.arrived`, `inventory.confirmed`).

### 3.3 Configuration Strategy
- **Central Config Service**: store mode/capability toggles, customer overrides, and locality settings (e.g., PLC IP, laser commands) in a structured config store (e.g., database + config API) to avoid scattered constants.
- **Feature Flagging**: integrate a flag system (e.g., LaunchDarkly or custom table) to turn capabilities on/off per deployment or per operator role.
- **Mode Profiles**: define profiles (`debug`, `production`, `maintenance`) that map to capability sets and configuration defaults. Profiles are override-able per customer.
- **Internationalisation**: maintain resource bundles for API messages, logs, and WebSocket payload labels; capabilities reference message keys, not raw strings.

### 3.4 Data & Persistence
- Normalise queue, instruction, and device status tables with clear relationships and indexes.
- Introduce capability-specific tables for configuration overrides (e.g., `mode_capability_config`, `device_profiles`, `diagnostic_presets`).
- Ensure audit trails capture capability usage (who toggled a capability, who ran diagnostics).

### 3.5 Integration Patterns
- **Host WMS**: wrap existing signed requests in dedicated client with retry/backoff policies, request/response schemas, and structured error handling.
- **Hardware Adapters**: encapsulate PLC, laser, display into interfaces with production and simulation implementations; allow runtime selection via config.
- **Messaging/Event Bus**: adopt an internal event bus (e.g., Spring events, lightweight Kafka) to decouple capability cards and support future asynchronous workflows.
- **Observability**: standard metrics for queue depth, PLC latency, host response times, WebSocket delivery; integrate with Prometheus/Grafana where possible.

## 4. API Surface Proposal (v1)
- `POST /api/v1/modes/{modeId}/activate` – switch operational mode.
- `GET /api/v1/capabilities` / `PATCH /{capabilityId}` – list and configure capability states per customer.
- `POST /api/v1/queues/import` – ingest host queue payloads; supports mode-aware validation.
- `POST /api/v1/queues/{queueId}/confirm` – operator confirmation, returns host/WMS acknowledgement.
- `GET /api/v1/devices/trays/{trayCode}` – unified tray status (PLC + queue context).
- `POST /api/v1/diagnostics/text-display` / `POST /api/v1/diagnostics/laser` – diagnostics interfaces with simulation switch.
- `GET /api/v1/inventory/instructions` – fetch instructions with filtering (mode-aware).
- `POST /api/v1/inventory/{instructionId}/actions` – confirm/increment actions.
- WebSocket topics: `/topic/tray-events`, `/topic/mode-events`, `/topic/health`, `/topic/logs`.

## 5. Internationalisation & Customisation
- Consolidate language resources in `i18n` bundle accessible by all capabilities.
- Provide per-customer locale defaults and allow runtime locale selection per operator session.
- Map capability messages to keys (e.g., `queue.arrival`, `inventory.confirmed`) with multiple locales.
- Document which capabilities rely on custom text (e.g., display presets) and how to override per deployment.

## 6. Migration Strategy
1. **Baseline Alignment**: freeze current Java system behaviour captured in `JAVA_SERVER_CAPABILITY_INVENTORY.md` as the reference.
2. **Capability Extraction**: refactor codebase to isolate capability cards (e.g., extract tray queue logic into dedicated service module) while preserving behaviour.
3. **Configuration Layer**: implement central config service + migrations to move mode toggles, hard-coded constants, and dictionary values into structured configuration.
4. **API Rework**: introduce new `/api/v1` endpoints gradually, leveraging adapter routes that call existing services; deprecate legacy paths once clients modernise.
5. **Integration Abstraction**: create interfaces for PLC, host, and diagnostics, move current implementations behind them, add simulation variants.
6. **Observability Setup**: embed metrics/logging hooks and standardise error envelopes before new clients integrate.
7. **Customisation Playbooks**: document capability combinations for default deployments (e.g., "debug profile", "production profile", "inventory-lite profile"), ensure configuration templates exist.
8. **QA & Simulation**: develop automated scenarios using simulation adapters to validate key workflows without hardware.
9. **Client Alignment**: collaborate with frontend rework to adopt new APIs and capability-driven UI; remove legacy `/api` proxies.
10. **Rollout**: stage deployments (test bench → pilot site → full rollout), with fallback by keeping old Java modules until parity validated.

## 7. Next Steps
- Catalogue capability cards in detail (inputs, outputs, config) and prioritise which to refactor first.
- Design central configuration schema and service API.
- Draft new API contracts (`OpenAPI` spec) for `/api/v1` endpoints.
- Plan refactoring iterations aligning with frontend rebuild timelines.
- Prepare test harnesses leveraging simulation adapters for PLC/laser/WMS.
