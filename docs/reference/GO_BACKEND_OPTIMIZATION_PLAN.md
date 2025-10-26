# Go Backend Optimization Plan

## 1. Current Assessment
- **Architecture vs Reality**: The repository advertises a full DDD layout, yet many handlers still return mocked data (e.g., `MachineOperate`, PLC interactions) and lack real integrations.
- **Configuration**: `config.yaml` offers basic server/PLC/WMS settings but no capability toggles, mode profiles, or customer overrides.
- **Capability Coupling**: Business logic, simulation flags, and permission checks are scattered; no modular separation matching the capability matrix (tray queues, diagnostics, inventory, etc.).
- **Eventing & Observability**: WebSocket broadcasts exist ad-hoc; metrics/logging are inconsistent. There is no central audit/health reporting.
- **Testing**: Limited test coverage; high-level workflows (queue → PLC → WMS) are not validated.
- **Docs Drift**: `ARCHITECTURE_SUMMARY.md` claims advanced features (CQRS, event sourcing, etc.) that are not actually implemented; risks misalignment with stakeholders.

## 2. Optimization Goals
1. **Align with Capability Model** from the re-architecture plan (mode management, tray queue, inventory, diagnostics, etc.).
2. **Introduce Configuration Service** (mode profiles + customer overrides) to drive capability behaviour.
3. **Implement Realistic Integrations** for PLC/WMS with simulation adapters.
4. **Standardize APIs** on the proposed `/api/v1` contracts, ensuring envelope responses and error handling.
5. **Enhance Observability** with structured logging, metrics, and WebSocket telemetry aligned with capabilities.
6. **Increase Test Coverage** via unit + integration tests using simulator adapters.

## 3. Gap Analysis & Required Workstreams
| Area | Current State | Required Changes |
| --- | --- | --- |
| Mode & Config | Hardcoded constants (`LcapConstant` equivalent missing) | Build config service (mode profiles, customer overrides), implement `/modes` endpoints |
| Tray Queue | Handlers return mock responses, no PLC bridging | Extract `TrayQueueCapability`, connect to PLC service, add permission checks & WebSocket events |
| Inventory | Minimal or stubbed endpoints | Implement inventory APIs, integrate with WMS client, align DB models |
| Diagnostics | Handlers simulate responses with placeholders | Modularize diagnostics capability, support device profiles & simulation flags |
| Device Monitoring | Polling logic sparse/inconsistent | Centralize scheduler, expose `/devices/tasks`, push consistent events |
| Permissions | Basic JWT & RBAC scaffolding | Extend to capability/tray scopes, integrate with config service |
| Logging/Health | Mixed logging formats, limited health endpoints | Introduce audit logging capability, metrics, health checks per capability |

## 4. Optimization Roadmap (High-Level)
1. **Phase 1 – Foundation**
   - Implement configuration service (mode profiles, capability overrides) + `/modes` & `/capabilities` endpoints.
   - Refactor configuration loading (replace direct `config.GetString(...)` calls with capability-aware resolver).
   - Update docs to reflect actual capabilities.
2. **Phase 2 – Tray & Permissions**
   - Build `TrayQueueCapability` module.
   - Abstract PLC adapter (real vs simulator) with configuration toggle.
   - Implement `/queues/import`, `/queues/{id}/dispatch`, `/queues/{id}/confirm` + WebSocket events.
   - Extend permission middleware to enforce capability scopes and tray ACLs.
3. **Phase 3 – Inventory & Integrations**
   - Refine WMS client (signed requests, retry policy) under IntegrationCapability.
   - Expose `/inventory` APIs and align DB models.
   - Connect queue confirmation to inventory confirmations.
4. **Phase 4 – Diagnostics & Monitoring**
   - Restructure text display/laser functions into DiagnosticsCapability.
   - Create DeviceMonitor scheduler with `/devices/tasks` endpoints and metrics.
5. **Phase 5 – Observability & Testing**
   - Implement audit log service, metrics exporter, structured logging.
   - Build simulator-based integration tests leveraging new capability interfaces.

## 5. Immediate Action Items
- Add capability/config scaffolding to Go codebase (e.g., `internal/capabilities/<name>` packages).
- Replace mocked responses in machine/diagnostics handlers with TODO wrappers pointing to capability interfaces.
- Begin migrating configuration to new schema (introduce `mode_profiles.json` or DB table).
- Align README/ARCHITECTURE summary with actual roadmap to manage expectations.

## 6. Risks & Mitigations
- **Scope Creep**: Breaking down capability work ensures incremental deliverables; prioritize tray queue + config first.
- **Hardware Dependence**: Use simulator adapters to unblock testing; schedule hardware validation sprints.
- **Documentation Drift**: Keep `docs/` updates in lockstep with implementation changes; version design docs if plan evolves.
- **Frontend Integration**: Coordinate API contract changes with the new client to avoid mismatch.

## 7. References
- [JAVA_BACKEND_REARCHITECTURE_PLAN.md](JAVA_BACKEND_REARCHITECTURE_PLAN.md)
- [JAVA_BACKEND_CAPABILITY_MATRIX.md](JAVA_BACKEND_CAPABILITY_MATRIX.md)
- [JAVA_BACKEND_IMPLEMENTATION_ROADMAP.md](JAVA_BACKEND_IMPLEMENTATION_ROADMAP.md)
- [JAVA_BACKEND_CONFIG_SCHEMA.md](JAVA_BACKEND_CONFIG_SCHEMA.md)
- [JAVA_BACKEND_API_CONTRACTS.md](JAVA_BACKEND_API_CONTRACTS.md)

This optimization plan should be refined into task-level tickets (e.g., Jira) before starting Phase 1.
