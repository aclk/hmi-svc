# Proposed /api/v1 Contract Sketch

This document outlines indicative REST/WS contracts for the re-architected backend. Final OpenAPI specs will need to be derived from these sketches.

## 1. Mode & Capability Management

### 1.1 GET /api/v1/modes
Retrieve available modes and their status.
```json
{
  "data": [
    { "modeId": "debug", "name": "Local Debug", "active": false },
    { "modeId": "remote", "name": "Remote Production", "active": true },
    { "modeId": "maintenance", "name": "Maintenance", "active": false }
  ]
}
```

### 1.2 POST /api/v1/modes/{modeId}/activate
Switch to a new mode (requires permission).
```json
{
  "requestedBy": "alice",
  "reason": "PLC commissioning"
}
```
Response: `202 Accepted` with mode-change event streamed over `/topic/mode-events`.

### 1.3 GET /api/v1/capabilities
List capability cards and their configuration.
```json
{
  "data": [
    {
      "capabilityId": "trayQueue",
      "enabled": true,
      "config": {
        "maxPending": 50,
        "simulation": false,
        "plcProfile": "vlm-01"
      },
      "supportedModes": ["debug", "remote"]
    }
  ]
}
```

### 1.4 PATCH /api/v1/capabilities/{capabilityId}
Update capability configuration (per customer or per mode).
```json
{
  "enabled": true,
  "config": {
    "simulation": true,
    "plcProfile": "vlm-sim"
  }
}
```

## 2. Tray Queue & PLC Operations

### 2.1 POST /api/v1/queues/import
Ingest host queue instructions.
```json
{
  "source": "wms",
  "instructions": [
    {
      "sequenceNo": "Q12345",
      "trayCode": "T001",
      "gridId": 9001,
      "exportCode": "EXP-01",
      "payload": { ... }
    }
  ]
}
```
Response includes accepted/duplicate IDs.

### 2.2 POST /api/v1/queues/{sequenceNo}/dispatch
Manually dispatch or retry a queue entry.
```json
{
  "trigger": "operator",
  "parameters": { "traySlot": 1 }
}
```

### 2.3 POST /api/v1/queues/{sequenceNo}/confirm
Confirm completion (operator action).
```json
{
  "status": "COMPLETED",
  "notes": "Tray retrieved",
  "operator": "alice"
}
```

### 2.4 DELETE /api/v1/queues/{sequenceNo}
Remove/cancel a queue entry (with audit logging).

WebSocket topic `/topic/tray-events` emits events:
```json
{
  "event": "tray.arrived",
  "trayCode": "T001",
  "queueId": "Q12345",
  "slot": 1,
  "status": "PICK_UP_FIRST"
}
```

## 3. Inventory Integrations

### 3.1 GET /api/v1/inventory/instructions
Query inventory instructions awaiting action.
Query parameters: `status`, `trayCode`, `page`, `size`.

### 3.2 POST /api/v1/inventory/{instructionId}/actions
Submit inventory action (confirm, partially confirm, cancel).
```json
{
  "action": "CONFIRM",
  "operator": "bob",
  "quantity": 12.5,
  "items": [ ... ]
}
```

Response includes host acknowledgement payload.

## 4. Diagnostics & Hardware

### 4.1 POST /api/v1/diagnostics/text-display
```json
{
  "ip": "10.11.1.161",
  "message": "Welcome",
  "position": "center",
  "simulation": false
}
```

### 4.2 POST /api/v1/diagnostics/laser
```json
{
  "profile": "vlm-default",
  "command": "MOVE",
  "args": { "x": 200, "y": 80, "z": 1200 },
  "simulation": true
}
```

### 4.3 GET /api/v1/diagnostics/calibrations
List saved laser/display presets.

### 4.4 POST /api/v1/diagnostics/calibrations
Create or update calibration.

WebSocket `/topic/diagnostic-events` publishes updates when diagnostics run (success/failure).

## 5. Device Monitoring

### 5.1 GET /api/v1/devices/tasks/{taskName}/start
Start monitoring task (e.g., `trayArrival`, `runningStatus`, `healthCheck`).
Parameters may include polling interval, tag list.

### 5.2 DELETE /api/v1/devices/tasks/{taskName}
Stop a monitoring task.

### 5.3 GET /api/v1/devices/trays/{trayCode}
Retrieve current PLC status with queue context.

WebSocket topics:
- `/topic/device-metrics`: periodic PLC readings, statuses.
- `/topic/health`: remote service health updates.

## 6. Permissions & Operators

### 6.1 GET /api/v1/permissions/users
List users with role/capability access.

### 6.2 PATCH /api/v1/permissions/users/{userId}
Update capabilities and tray access for a user.

### 6.3 POST /api/v1/sessions/login
Modernised login endpoint (includes mode, locale, capability summary).

```json
{
  "username": "alice",
  "password": "***",
  "mode": "remote",
  "locale": "en_US"
}
```
Response includes token, capability matrix, route map.

## 7. Logging & Audit

### 7.1 POST /api/v1/logs
Submit structured log (operator action, error, diagnostic event).

### 7.2 GET /api/v1/logs
Query logs with filters (time range, severity, capability, user).

WebSocket `/topic/logs` streams critical events.

## 8. Integration Management

### 8.1 GET /api/v1/integrations/wms/status
Check WMS host reachability (ping/port/API).

### 8.2 POST /api/v1/integrations/wms/refresh-token
Force refresh of user/token mapping (for maintenance).

### 8.3 GET /api/v1/integrations/wms/config
Retrieve integration configuration (base URLs, retry policies).

## 9. Internationalisation
- All responses follow envelope `{ data, meta, errors }` with locale-aware messages retrieved via message keys.
- Client passes `Accept-Language` or `locale` in session login; server uses fallback rules if translation missing.

## 10. WebSocket Topics Summary
| Topic | Payload | Publisher |
| --- | --- | --- |
| `/topic/mode-events` | Mode changes, capability toggles | ModeManagementCapability |
| `/topic/tray-events` | Tray status updates, queue transitions | TrayQueueCapability |
| `/topic/diagnostic-events` | Diagnostics run results | DiagnosticsCapability |
| `/topic/device-metrics` | PLC readings, device telemetry | DeviceMonitorCapability |
| `/topic/health` | Remote WMS health checks | DeviceMonitorCapability / IntegrationCapability |
| `/topic/logs` | Audit/error logs | AuditLoggingCapability |

## Next Steps
- Convert this sketch to full OpenAPI definitions with request/response models.
- Define authentication schemes (JWT bearer, capability scopes).
- Align frontend requirements with capability toggles for UI modules.
