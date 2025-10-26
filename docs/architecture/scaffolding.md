# Go Backend Background Services Roadmap

## Goals
- Match Java background behaviours (PLC heartbeat, task scheduler, audit buffering, websocket feeds).
- Centralise enablement via capability flags (`diagnostics`, `inventory`, `vlmControl`).
- Provide hooks for health/end-to-end tests.

## Service Mesh
1. **PLC Heartbeat & Status Poller**
   - Interval configurable via `config.go` (default 5s remote / 30s debug).
   - Emits `MachinePoint` snapshots into in-memory cache; drives `/vlm/system/status`.
   - Publishes diagnostics events on channel `diag.events` for WebSocket hub.
2. **Offline Sync Processor**
   - Uses existing PLCService + Warehouse repositories.
   - Capability guard: `inventory`.
   - Runs job queue with backoff; exposes metrics via `health_handler.go` (to implement).
3. **Audit Buffer & Event Bus**
   - Reuse `AuditService` buffer; schedule flush ticker (2s debug / 5s remote).
   - Provide `audit.events` channel for WebSocket streaming + persistent log.
4. **WebSocket Feed Loop**
   - Observes PLC cache and audit bus; capability `diagnostics` and `vlmControl`.
   - Broadcasts typed payloads (`SystemStatusUpdate`, `AlarmUpdate`).

## Scaffolding Plan
- Create `internal/background` package with `Runner` interface and `JobScheduler`.
- Embed scheduler in `cmd/server` wiring; register jobs based on capability-enabled flag at startup.
- Each job reads interval/enablement from `ConfigService` and reconfigures on capability change (future: watch config).
- Update `health_handler` to aggregate job stats (last run, failures, lag).

## Testing Strategy
1. **Unit Tests**
   - Mock `ConfigService` to flip capabilities; ensure jobs skip execution when disabled.
   - Use fake PLC/Audit repositories to assert payload aggregation.
2. **Integration Tests**
   - Spin up scheduler with short intervals; verify WebSocket hub receives updates using in-memory channel.
   - Exercise emergency-stop + tray-move flows with simulation flag to confirm job respects mode toggles.
3. **Health Contract**
   - Add `/api/v1/health/jobs` endpoint returning job state snapshot; integration tests verify statuses under simulated failure.
4. **Load/Regression**
   - Reuse Java test scenarios: import tray queue, trigger offline sync, confirm job completes and `inventory` endpoints reflect updated state.

## Next Steps
- Implement `internal/background/scheduler.go` (tickers + context cancelation).
- Port PLC heartbeat logic from Java `WebSocketTask` to Go job using `PLCService` read paths.
- Extend config schema with job intervals.
- Write first job unit tests under `internal/background`.
