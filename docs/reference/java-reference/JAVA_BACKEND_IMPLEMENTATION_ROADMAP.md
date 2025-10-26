# Implementation Roadmap

This roadmap outlines incremental phases to deliver the re-architected backend while minimizing disruption. Each phase assumes the frontend/client is being rebuilt in parallel and legacy `/api` routes can be retired.

## Phase 0 – Readiness (1-2 weeks)
- Finalise capability matrix, API contracts, and configuration schema (done in docs).
- Set up architecture baseline: branching strategy, coding standards, testing framework updates.
- Identify core team, align with frontend schedule, define success metrics.

Deliverables:
- Architecture/design review sign-off.
- Project plan with milestones and owners.

Risks:
- Scope creep if capability definitions change; mitigate via change-control process.

## Phase 1 – Configuration Service & Mode Management (2-3 weeks)
- Create configuration service module with tables (`mode_profiles`, `customer_capability_config`, `device_profiles`, `feature_flags`).
- Implement `/api/v1/modes` and `/api/v1/capabilities` base endpoints.
- Add configuration caching, change events, audit logging for config changes.
- Migrate existing `LcapConstant` usage to configuration service.

Deliverables:
- Config service API + migrations.
- Mode switch API with event publishing.
- Unit/integration tests for configuration resolution.

Risks:
- Legacy code still reading constants; ensure compatibility wrappers or dual-write during transition.

## Phase 2 – Capability Extraction (Tray Queue & Permissions) (3-4 weeks)
- Refactor tray queue logic into `TrayQueueCapability` module.
- Abstract PLC adapter (real vs simulated) and integrate with capability config.
- Update queue ingestion/confirmation endpoints `/queues/*` and WebSocket events.
- Extend RBAC to capability scopes; update permission endpoints and caches.
- Ensure audit logging for queue operations is standardized.

Deliverables:
- Tray queue module with tests and PLC abstraction.
- Updated permission service with capability-based checks.
- Harmonized WebSocket events for tray workflow.

Risks:
- PLC abstraction may require hardware testing; plan simulator parity.

## Phase 3 – Inventory & Integration Services (3-4 weeks)
- Wrap WMS integration logic inside IntegrationCapability with retry/backoff and token lifecycle.
- Implement `/inventory/instructions` and `/inventory/{id}/actions` endpoints.
- Introduce integration status APIs (`/integrations/wms/status`/`config`).
- Align queue confirmation workflow with new inventory actions.

Deliverables:
- Integration client module (with simulation support).
- Inventory API endpoints and tests.
- Enhanced logging/metrics for host calls.

Risks:
- Host API contract drift; coordinate with WMS team, maintain feature toggles for rollbacks.

## Phase 4 – Diagnostics & Device Monitoring (3 weeks)
- Modularise DiagnosticsCapability (text display, laser, presets) with simulation mode.
- Build DeviceMonitorCapability to orchestrate WebSocket scheduling tasks via `/devices/tasks` endpoints.
- Standardize health check outputs and metrics.

Deliverables:
- Diagnostics API endpoints & event streams.
- Device monitoring task scheduler with configuration support.
- Test harness for diagnostics simulation.

Risks:
- Hardware-specific dependencies; ensure test environment supports simulation.

## Phase 5 – Logging, Observability & Internationalisation (2-3 weeks)
- Implement AuditLoggingCapability, unify log envelopes and `/logs` API.
- Integrate metrics and tracing (Prometheus, Grafana dashboards if available).
- Finalize i18n resource bundles for capabilities, ensure locale awareness across responses/websockets.

Deliverables:
- Logging service, WS log stream, dashboards.
- Internationalised message bundles per capability.

Risks:
- Coordinating logging schema changes with operations; provide backward-compatible sink integration.

## Phase 6 – QA, Simulation, and Rollout (3+ weeks)
- Develop end-to-end automated tests utilizing simulation adapters.
- Conduct integration testing with new frontend.
- Pilot deployment (single customer or staging environment).
- Monitor metrics, collect feedback, iterate before full rollout.

Deliverables:
- Simulation-based test suite.
- Pilot release with monitoring plan.
- Deployment runbooks and rollback strategies.

Risks:
- Simulation may not cover all edge cases; schedule dedicated hardware time.

## Ongoing Tasks & Coordination
- **Frontend Alignment**: ensure UI consumes new `/api/v1` endpoints and WebSocket topics; expose capability toggles in admin UI.
- **Documentation**: maintain API docs, capability cards, config guide; provide customer-specific playbooks.
- **Change Management**: communicate mode/capability feature availability to customers, provide training materials.
- **Security Review**: re-assess authentication, authorization, and data privacy for new endpoints.

## Implementation Checklist Summary
1. Configuration service in place with migrations.
2. Modular capabilities extracted with tests.
3. New API surface operational and documented.
4. WebSocket topics unified and internationalised.
5. Observability and logging standardised.
6. Simulation/test harness validated.
7. Frontend integration complete.
8. Pilot deployment executed and lessons captured.

## Next Steps
- Assign timelines/resources per phase.
- Prepare detailed task breakdown (e.g., Jira stories) for Phase 1 kick-off.
- Initiate POC for configuration service to mitigate risk before full refactor.
