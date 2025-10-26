# Configuration Schema Concepts

This document sketches the configuration model needed for capability-driven deployments.

## 1. Core Entities

### 1.1 Mode Profiles
`mode_profiles` table (or config document) defines preset behaviour for each operational mode.
```json
{
  "modeId": "remote",
  "displayName": "Remote Production",
  "capabilities": {
    "trayQueue": { "enabled": true, "config": { "simulation": false } },
    "inventory": { "enabled": true },
    "diagnostics": { "enabled": true, "config": { "simulation": false } }
  },
  "pollingIntervals": {
    "trayArrival": 500,
    "runningStatus": 1000
  },
  "locales": ["en_US", "zh_CN"]
}
```

### 1.2 Customer Overrides
`customer_capability_config` table overrides defaults per customer/site.
```
Columns: customer_id, capability_id, mode_id (nullable), enabled, config_json, updated_by, updated_at
```
Example entry:
```json
{
  "customerId": "ACME-W1",
  "capabilityId": "diagnostics",
  "modeId": "remote",
  "enabled": true,
  "config": { "simulation": true, "laserProfile": "compact-vlm" }
}
```

### 1.3 Device Profiles
Defines PLC/laser/display connection details per physical installation.
```json
{
  "profileId": "vlm-01",
  "plc": { "ip": "192.168.1.100", "port": 502, "protocol": "modbus" },
  "laser": { "ip": "10.11.1.161", "port": 2020 },
  "display": { "ip": "10.11.1.161", "port": 4000 },
  "simulation": false
}
```

### 1.4 Feature Flags
`feature_flags` table (or external flag service) to toggle capabilities/behaviour at runtime.
```
Columns: flag_key, description, default_value, scope (global/customer/user), expires_at
```
Example flags: `trayQueue.simulation`, `diagnostics.enabled`, `inventory.partialConfirm`.

## 2. Configuration Resolution Order
1. **Mode profile defaults**.
2. **Customer overrides** (per capability/mode).
3. **Feature flags** (runtime toggles).
4. **User/session overrides** (e.g., operator chooses simulation).

All resolved configs should be available through a Configuration Service API:
- `GET /api/v1/config/effective?mode=remote&customer=ACME`
- `PATCH /api/v1/config/capabilities/{capabilityId}` to update overrides.

## 3. Internationalisation Bundles
Store message keys per capability under `i18n/{locale}/capabilities/{capabilityId}.properties`.
Example:
```
# en_US/i18n/capabilities/trayQueue.properties
tray.arrival=Tray {0} arrived at slot {1}
action.confirm.success=Queue {0} confirmed successfully
```

Allow customer-specific overrides via optional `i18n/{customerId}/{locale}` bundles.

## 4. Telemetry & Metrics Config
- `metrics.enabled` flag and per-capability metrics config (frequency, retained metrics).
- `logging.levels` map per capability.
- `alerts` configuration for thresholds (e.g., PLC latency > X).

## 5. Security & Permissions Config
- Capability roles mapped in config: `capability.roles.trayQueue = ["ROLE_OPERATOR", "ROLE_ADMIN"]`.
- Tray ACLs pulled from DB but can be preloaded via JSON for new deployments.

## 6. Deployment Templates
Provide template files per mode:
- `config-debug.yaml`
- `config-remote.yaml`
- `config-maintenance.yaml`

Each template references device profiles, enabled capabilities, logging levels, and integration endpoints.

## 7. API for Configuration Management
- `GET /api/v1/config/modes`
- `GET /api/v1/config/customers/{customerId}`
- `PATCH /api/v1/config/customers/{customerId}/capabilities/{capabilityId}`
- `POST /api/v1/config/device-profiles`

## 8. Next Steps
- Formalise schema into migrations (SQL / JSON schema).
- Implement configuration service with caching + change events.
- Align frontend admin UI to manage these configurations.
