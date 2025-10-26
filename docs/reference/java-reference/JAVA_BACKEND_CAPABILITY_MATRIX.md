# Capability Matrix and Configuration Notes

This document complements the re-architecture plan by detailing the major capability cards, their responsibilities, configuration hooks, and dependencies. It is intended to serve as the blueprint for modularising the Java backend (and guiding the Go implementation).

## Capability Overview

| Capability | Description | Primary APIs / Events | Key Config / Flags | Dependencies |
| --- | --- | --- | --- | --- |
| ModeManagementCapability | Manages operational modes (local/debug, remote/production, future modes). Emits mode change events. | `GET/POST /api/v1/modes`, `/topic/mode-events` | `mode.active`, customer-specific overrides | Config store, permission service, event bus |
| TrayQueueCapability | Handles queue ingestion, PLC dispatch, state transitions, operator permissions, WebSocket notifications. | `POST /api/v1/queues/import`, `POST /api/v1/queues/{id}/dispatch`, `/topic/tray-events` | `capabilities.trayQueue.enabled`, `mode.profile`, PLC connection info | PLC adapter, `LcapPerTrayMapping`, SystemCache, MachinePoint repository |
| InventoryCapability | Pulls WMS instructions, handles confirmations, reconciliation, host acknowledgements. | `GET /api/v1/inventory/instructions`, `POST /api/v1/inventory/{id}/actions` | WMS endpoints, token settings, capability flag | `QueueApiClient`, token cache, HostQueueInstruction repository |
| DiagnosticsCapability | Text display and laser control (real & simulated). Supports scripted cycles and calibration persistence. | `POST /api/v1/diagnostics/text-display`, `POST /api/v1/diagnostics/laser`, `/topic/diagnostic-events` | Device IP/ports, simulation toggle, preset profiles | Display/Laser adapters, `LaserMapper`, `DisplayMapper` |
| DeviceMonitorCapability | WebSocket scheduling for tray arrivals, lift status, charging/shield states, remote health checks. | `GET /api/v1/devices/tasks/{task}/start`, `/topic/health`, `/topic/device-metrics` | Polling intervals, mode gating, event subscriptions | MachinePointService, `QueueApiClient`, WebSocket hub |
| PermissionCapability | Maintains user/role/resource/tray mappings; enforces capability-level access. | `GET/POST /api/v1/permissions`, integrated checks | `capabilities.*.requiredRole`, tray ACLs | RBAC tables, security filters |
| AuditLoggingCapability | Structured operator/error logging, audit trails, i18n messages. | `POST /api/v1/logs`, `/topic/logs` | Log retention, severity thresholds, locale keys | Log repositories, i18n bundle |
| IntegrationCapability | Signed requests to WMS, retry/backoff, endpoint routing, token lifecycle. | `QueueApiClient` operations | `integration.baseUrl`, `ak/sk`, retry policy | RestTemplate adapter, token cache, config service |

## Capability Details

### 1. ModeManagementCapability
- **Responsibility**: store and broadcast active operational mode, expose API for switching, and enforce mode-specific capability behaviour.
- **Configuration**:
  - `mode.active` (e.g., `debug`, `remote`, `maintenance`).
  - Customer overrides stored in `mode_capability_config` table.
  - Feature flags to enable or disable modes per deployment.
- **Interactions**:
  - On mode change, publishes events consumed by TrayQueue, DeviceMonitor, Diagnostics to adjust behaviour.
  - Integrates with PermissionCapability to restrict who can switch modes.

### 2. TrayQueueCapability
- **Responsibility**: ingest host queue instructions, validate permissions, write PLC registers, maintain queue state, and notify operators.
- **Inputs**:
  - Host queue payloads (via InventoryCapability).
  - Operator commands (process queue, remove, withdraw, manual overrides).
  - Mode context (local vs remote) to decide simulation or live write.
- **Outputs**:
  - PLC writes (tag updates), WebSocket events, updated queue records.
  - Audit logs for each operator action.
- **Config**:
  - `trayQueue.maxPending`, `trayQueue.simulationEnabled`, per-tray permissions, PLC connection map.
  - Mode profile determines whether PLC writes are real or simulated during debug.
- **Dependencies**:
  - PLC adapter for read/write, SystemCache for queue buffers, MachinePoint repository, PermissionCapability.

### 3. InventoryCapability
- **Responsibility**: coordinate with WMS host for instruction retrieval, confirmation, and inventory reconciliations.
- **Inputs**:
  - WMS endpoints & credentials, host queue data.
  - Operator confirmation payloads.
- **Outputs**:
  - Host acknowledgements, inventory updates, queue status changes.
- **Config**:
  - `integration.inventory.*` endpoints, token TTL, retry strategy, per-customer process rules (partial confirmations).
- **Dependencies**:
  - IntegrationCapability (QueueApiClient), HostQueueInstruction repository, audit logging.

### 4. DiagnosticsCapability
- **Responsibility**: manage text display messages, laser movements, and diagnostics scripts.
- **Inputs**: operator commands, preset configurations, simulation flags.
- **Outputs**: device commands, WebSocket notifications, calibration data.
- **Config**: device IP/ports, command templates, speed/coordinate presets per customer.
- **Dependencies**: hardware adapters (display/laser), persistence for calibration (LaserMapper, DisplayMapper), Mode context.

### 5. DeviceMonitorCapability
- **Responsibility**: schedule device polling, tray arrival detection, health checks, and push telemetry.
- **Config**: polling frequency, monitored tags, remote health endpoints, fallback intervals.
- **Dependencies**: MachinePointService, IntegrationCapability, WebSocket hub, ModeManagement to adjust frequency in debug vs production.

### 6. PermissionCapability
- **Responsibility**: manage user roles, capability entitlements, tray-specific ACLs, and internationalised messages.
- **Config**: role-capability mapping, tray restrictions, default profiles per customer.
- **Dependencies**: RBAC tables, login service, auditing.

### 7. AuditLoggingCapability
- **Responsibility**: store and stream operator actions, errors, and diagnostics events with locale-aware messages.
- **Config**: retention policies, severity thresholds, external log sink integration.
- **Dependencies**: log repositories, WebSocket, Mode context (to tag logs with mode).

### 8. IntegrationCapability
- **Responsibility**: maintain API signatures, token lifecycle, endpoint routing, and error classification.
- **Config**: base URLs (high/low priority), keys, timeouts, retry/backoff per endpoint, per-customer overrides.
- **Dependencies**: RestTemplate, token cache, configuration service, audit logging.

## Configuration Schema Sketch
- `mode_profiles` table: defines capabilities enabled per mode, default configuration values.
- `customer_capability_config`: overrides per customer/site (e.g., `customer_id`, `capability_id`, `enabled`, `config_json`).
- `device_profiles`: store PLC/laser/display connection details, simulation toggles.
- Feature flag service/table to toggle capabilities at runtime.

## Next Steps
- Finalise configuration schemas and add to migration plan.
- Expand capability cards with detailed workflows (e.g., state diagrams for tray queue, inventory confirmation).
- Align API contracts and OpenAPI definitions with capability outputs.
- Coordinate with frontend team to map capability cards to UI modules.
