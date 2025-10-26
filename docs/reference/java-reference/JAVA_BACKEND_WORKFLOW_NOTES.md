# Workflow Notes & Sequence Highlights

This document captures key workflows in textual form to aid future sequence diagrams. Each workflow references the capability matrix, API contracts, and configuration model.

## 1. Tray Queue Dispatch (Remote Mode)
1. **Instruction Import**: InventoryCapability pulls host instructions (`/inventory/instructions` or webhook) and invokes TrayQueueCapability to ingest via `/queues/import`.
2. **Validation**: TrayQueueCapability checks mode (must allow PLC writes), verifies operator/tray permissions, and avoids duplicate `sequenceNo` entries.
3. **PLC Slot Selection**: SystemCache reflects pending trays; capability reads PLC `getTray_queueId*` tags to identify free slots.
4. **PLC Write**: If a slot is available, capability writes tray code, queue ID, status bits via PLC adapter.
5. **Event Publishing**: WebSocket `/topic/tray-events` emits `tray.dispatched`. Audit log recorded.
6. **Operator UI**: Web client receives event, updates queue screen. If operator acknowledges arrival (`/queues/{sequenceNo}/confirm`), capability writes completion status and notifies InventoryCapability to call WMS.
7. **WMS Ack**: IntegrationCapability posts to host endpoint (e.g., `/admin/inOrBound/singleConfirmInOutBound`), logs response.

## 2. Tray Arrival & Pickup
1. **Polling**: DeviceMonitorCapability schedules `trayArrival` task (interval from config). PLC read returns statuses.
2. **State Transition**: When status becomes `PICK_UP_FIRST/SECOND`, event `tray.arrived` emitted on `/topic/tray-events`.
3. **Operator Confirms**: UI calls `/queues/{sequenceNo}/confirm`. Capability updates state, writes queue ID back to PLC (for traceability), marks `dealStatus=false` in DB.
4. **Logging**: AuditLoggingCapability stores operator action, localized message.

## 3. Inventory Confirmation
1. **Query**: Operator requests pending instructions via `/inventory/instructions` (filters by status/tray). InventoryCapability ensures mode/config allow action.
2. **Action**: Operator submits `CONFIRM`/`PARTIAL_CONFIRM` via `/inventory/{id}/actions`. Capability validates quantity, ensures tray queue state consistent.
3. **Host Update**: IntegrationCapability posts confirmation data to WMS (signed request). Retries according to config if failure occurs.
4. **State Update**: HostQueueInstruction record updated (`executeStatus`, `dealStatus`). WebSocket event `inventory.confirmed` posted.

## 4. Diagnostics Execution (Simulation Mode)
1. **Request**: Operator triggers `/diagnostics/laser` with `simulation=true`.
2. **Capability Check**: DiagnosticsCapability verifies capability enabled for current mode/customer.
3. **Simulation Adapter**: Instead of real socket, simulated adapter records command and returns stubbed success.
4. **Event**: `/topic/diagnostic-events` emits `diagnostic.executed` with simulation flag. Audit log stored.

## 5. Mode Switch Workflow
1. **API Call**: Authorized user calls `POST /modes/{modeId}/activate`.
2. **Validation**: ModeManagementCapability checks capability dependencies (e.g., cannot enter debug if certain hardware tasks running).
3. **Config Update**: Mode `active` stored in config service (`mode_profiles`, `customer_capability_config`).
4. **Event**: `/topic/mode-events` publishes mode change. Capabilities subscribe and adjust behaviour (e.g., TrayQueue toggles simulation flag).
5. **Audit**: Record mode switch with reason, requester.

## 6. Health Check Cycle
1. **Scheduling**: DeviceMonitorCapability start health task via `/devices/tasks/healthCheck/start`.
2. **Checks**:
   - Ping host IP (config from device profile).
   - Port reachability.
   - Call WMS health API via IntegrationCapability.
3. **Result**: Aggregated status published to `/topic/health`. If failure, user notified and capability may trigger fallback (switch to debug mode or stop queue ingestion).
4. **Logging**: Failures recorded with severity.

## 7. Permission Update
1. **Admin UI** uses `/permissions/users` to list users with capabilities.
2. **Update**: Admin submits patch with roles/capabilities/tray list.
3. **Capability Impact**: PermissionCapability updates RBAC tables, and if tray access changes, TrayQueue capability reloads ACL cache.
4. **Notification**: Optional event on `/topic/mode-events` or `/topic/logs` to signal config change.

## 8. Configuration Override Flow
1. **Retrieve**: `GET /api/v1/config/customers/{customerId}` returns effective configuration (mode + overrides).
2. **Modify**: Admin patches capability config (`/api/v1/config/customers/{customerId}/capabilities/{capabilityId}`) to enable simulation or adjust PLC profile.
3. **Propagation**: Configuration service emits change event; subscribing capabilities refresh settings.
4. **Audit**: Changes logged with user and diff.

## Future Diagram TODOs
- Sequence diagrams for queue ingest → PLC write → WMS acknowledgement.
- Activity diagram showing mode switch impacts across capabilities.
- State machine diagram for queue entry (imported → pending → dispatched → arrived → confirmed → reconciled).
