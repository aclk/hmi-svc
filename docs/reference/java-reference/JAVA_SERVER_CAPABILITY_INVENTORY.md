# Java Server Capability Inventory

This document captures the current functionality provided by the original Spring Boot based WMS Operator backend. It will serve as the baseline for future modernization work and for aligning the Go reimplementation with production behaviour.

## Module Layout
- `wms-operator-controller/`: REST controllers grouped by domain (login, permission, machine management, screen operations, third-party integrations) plus global interceptors and error handlers.
- `wms-operator-service/`: Business services, PLC adapters, queue processors, schedulers, authentication logic, and MyBatis mappers for database access.
- `wms-operator-bean/`: POJOs, DTOs, enums, and MyBatis entity definitions shared across layers.
- `wms-operator-communication/`: HTTP client wrappers, signature utilities, outbound queue payloads, and third-party token caching for WMS host calls.
- `wms-operator-common/`: Cross-cutting constants (`ServiceConstants`), exception types, localization keys, and contextual helpers used throughout the stack.
- `wms-operator-communication` & `wms-operator-service/service/listen`: Background workers, PLC queue listeners, and WebSocket push tasks that glue PLC hardware and UI.

## API Domains
### Authentication & Session Management
- `SysLoginController` exposes `/gw/screenDev/v1/sys/tologining`, `/logout`, `/getCurrentUser`, enforcing locale-aware responses and JWT issuance (`wms-operator-controller/.../login/SysLoginController.java:58`).
- `ApiLoginController` under `/api/login` delivers service-level authentication for host integrations.
- Security filters handle token verification and user context hydration (`wms-operator-controller/.../security/filter/JWTAuthenticationFilter.java:35`).

### Authorization & User Administration
- `UserPermissionController` manages user-role-resource associations, tray permissions, and bulk updates (`wms-operator-controller/.../permission/UserPermissionController.java:57`).
- `OperatorController` provides CRUD for operator profiles and shadow users (`wms-operator-controller/.../operator/OperatorController.java:24`).

### Machine & PLC Control
- `MachineController` serves legacy PLC endpoints under `/gw/screenDev/v1/sys/machine/*`, covering tag reads, single/batch writes, queue operations, withdrawals, and configuration fetches (`wms-operator-controller/.../management/MachineController.java:37`).
- `MachinePointServiceImpl` translates requests into PLC reads/writes, enforces batching, validation, and integrates with queue listeners (`wms-operator-service/.../service/machine/impl/MachinePointServiceImpl.java:120`).
- PLC operations run through `PlcOperateService` (Modbus TCP) with support for simulated data during offline development.

### Tray Queue & Host Coordination
- `MachineListener` maintains FIFO queueing, duplicate suppression, PLC task lifecycle, and pending tray state (`wms-operator-service/.../service/listen/MachineListener.java:29`).
- `/processQueue` and `/processQueueBatch` feed the listener; `/getAll`, `/remove`, `/withDraw` expose monitoring and control.

### Screen & Manual Station APIs
- `ScreenInstructionController` receives and stores host-dispatched queue instructions for manual stations (`wms-operator-controller/.../screen/ScreenInstructionController.java:20`).
- `HostQueueInstructionController` exposes CRUD and status endpoints for queue entries consumed by the UI (`wms-operator-controller/.../screen/HostQueueInstructionController.java:24`).
- `ScreenController` proxies the legacy `/rest/**` surface, relaying instruction execution (`/rest/instructionIn|Out|Stop`), grid and tray CRUD (`/rest/v2/api/grid/*`, `/rest/v2/api/tray/*`), goods lookup, inventory actions, borrowing flows, and miscellaneous queue callbacks through `QueueApiClient` (`wms-operator-controller/.../screen/ScreenController.java:39`).
- `ForwardHostController` offers straight-through forwarding under `/gw/screenDev/v1/forward/*` for host APIs that do not require local business logic (`wms-operator-controller/.../management/ForwardHostController.java:22`).

### Third-Party WMS Integration
- `WmsThirdController` handles synchronization, acknowledgements, tray confirmation, and inventory coordination under `/api/third/*` (`wms-operator-controller/.../third/WmsThirdController.java:31`).
- `QueueApiClient` signs and dispatches HTTP requests to external WMS services while caching tokens (`wms-operator-service/.../communication/client/QueueApiClient.java:12`).

#### Host Handshake
1. **Signature headers** – every outbound request includes `ak`, `timestamp`, and `signature=HMAC(ak,sk,timestamp)` generated in `QueueApiClient.createApiHeaders` (`QueueApiClient.java:60`).
2. **Token acquisition** – per-user bearer tokens are lazily generated via `/admin/third/generateToken` and cached in `ThirdUserTokenCache` with TTL enforcement (`QueueApiClient.java:93`).
3. **Endpoint targeting** – high-priority calls use `baseUrl`, but legacy or low-frequency operations fall back to `lowBaseUrl`; device host/port overrides are read from `WmsAddrEntity` (`QueueApiClient.java:42`).
4. **Payload normalization** – controllers often convert DTOs to `Map<String,Object>` before calling the client so that host APIs receive expected field names without additional serialization (`ScreenInstructionServiceImpl.java:245`).
5. **Queue push** – `/api/third/saveAndProcessQueue` sends tray queue data to PLC and notifies the host; subsequent confirmation endpoints (`/confirmInOutShelf`, `/inventoryInOutShelf`) echo completion status back to WMS (`WmsThirdController.java:55`).

### Dictionaries, Menus, and Configuration
- `ApiDictionaryController`, `MenuController`, and `StorageReasonController` return localized key-value dictionaries, menu hierarchies, and storage metadata for the UI (`wms-operator-controller/.../common/ApiDictionaryController.java:24`).
- `CommonDictionaryService` and MyBatis mappers hydrate these catalogues from the database.

### Logging, Diagnostics, and Support APIs
- `OperatorLogController` and `ErrorLogController` accept structured logs, deliver log history, and drive operational dashboards (`wms-operator-controller/.../error/OperatorLogController.java:28`).
- Operator logs enrich entries with operator usernames by looking up `LcapUser` identifiers before returning localized results (`OperatorLogController.java:20`).
- Error logs persist start/end timestamps, stack traces, and user context; the `/error/log` + `/error/end/log` flow allows the UI to stream live error telemetry and close incidents when resolved (`ErrorLogController.java:23`).
- `TestController` exposes PLC and laser diagnostic endpoints used during commissioning and maintenance (`wms-operator-controller/.../common/TestController.java:19`).
- WebSocket endpoints broadcast queue and tray updates to clients (`wms-operator-controller/.../common/WebSocketController.java:20`).

## Service Layer & Background Components
- `MachinePointServiceImpl` coordinates PLC reads, writes, batch operations, tray config snapshots, and includes safeguards for queue overruns.
- `MachineListener` runs a single-thread executor that writes tray instructions to PLC when capacity permits, increments task IDs, and tracks execution order (`wms-operator-service/.../service/listen/MachineListener.java:200`).
- `ScreenInstructionServiceImpl` persists queue instructions, orchestrates PLC updates, and synchronizes with host systems (`wms-operator-service/.../service/screen/impl/ScreenInstructionServiceImpl.java:34`).
- `QueueApiClient` handles token lifecycle, signature headers, and retries for host communication.
- Additional schedulers and jobs under `service/schedules` manage periodic sync (inventory, alarms) and housekeeping.

## Detailed Workflow Highlights
### Tray Extraction & Queue Dispatch
1. **Queue ingestion** – `/gw/screenDev/v1/sys/machine/processQueue` receives a `MachineWriteInfoVO` containing the tray code, queue ID, and optional PLC tag overrides (`wms-operator-controller/.../management/MachineController.java:154`). Typical payload:
   ```json
   {"value":"102","queueId":4123,"tagName":"getTray_queueId1"}
   ```
2. **Permission gate** – controller verifies user login, tray authorisation, and “extract tray” flags before allowing the operation (`MachineController.java:161`).
3. **Queue listener** – `MachinePointServiceImpl.processQueue` enriches the command with status metadata and forwards it to `MachineListener.addToQueue`, which deduplicates jobs by `(tray, queueId)` and stores them in a blocking queue (`wms-operator-service/.../service/machine/impl/MachinePointServiceImpl.java:735`).
4. **PLC execution** – the `MachineListener.WriteTrayTask` loop checks PLC slot availability, writes tray code, operation bits, queue/task IDs, and increments a persisted counter for task IDs via `IConstantMapper` (`wms-operator-service/.../service/listen/MachineListener.java:220`).
5. **Monitoring** – `MachineListener.readTask` aggregates executing, pending, and queued tray states (including PLC feedback) into `WriteQueueTaskInfo` records for UI polling (`MachineListener.java:96`).

### Host Instruction Lifecycle
1. **Inbound queue sync** – `/api/screen/dispatchQueue` and `/api/third/saveAndProcessQueue` persist host-dispatched `HostQueueInstructionDto` entries, clearing unfinished records and skipping duplicates based on `sequenceNo` (`ScreenInstructionServiceImpl.java:58`).
2. **Immediate dispatch** – when `LcapConstant` indicates remote mode, the service converts queue entities to `MachineWriteInfoVO` jobs, verifies PLC occupancy, and enqueues trays via `processQueue`; failures are collected for retry visibility (`ScreenInstructionServiceImpl.java:229`).
3. **Operator confirmation** – `/api/third/confirmInOutShelf` marks executions as complete, posts confirmations to WMS endpoints, and attempts to write the host `sequenceNo` back into the matching PLC queue slot; otherwise it issues a withdrawal command and sends auxiliary laser instructions (`WmsThirdController.java:55`).
4. **UI consumption** – `/api/third/getGridByHMI` combines PLC readings with host grid data, highlights active grids, and emits laser guidance commands as needed (`ScreenInstructionServiceImpl.java:286`).

### Inventory & Borrow/Return Flows
- `/rest/v2/api/grid/*`, `/rest/v2/api/tray/*`, `/rest/v2/api/goods/*` endpoints proxy host APIs through `QueueApiClient`, attaching signed headers (ak/timestamp/signature) and user-level bearer tokens fetched via `ThirdUserTokenCache` (`QueueApiClient.java:64`).
- Borrowing, stocking, and tray call operations (`/rest/createBorrowedGrid`, `/rest/stokingGoods`, `/rest/trayCall`, etc.) pass JSON payloads straight to the host while handling encryption (AES) and pagination parameters expected by legacy clients (`ScreenController.java:39`).

### Front-End Messaging & Request Queue Delivery
1. **Queue buffering** – `RequestQueueDeliveryServiceImpl.deliverRequestQueueList` clears the receive queue, pushes new `RequestQueueInfo` records, and schedules PLC status polling (`wms-operator-service/.../service/requestqueue/impl/RequestQueueDeliveryServiceImpl.java:38`).
2. **Processing thresholds** – `SystemCache` maintains capped `receive`, `process`, and `pushFailure` queues with configurable capacities to avoid overwhelming workstations (`SystemCache.java:31`).
3. **Tray arrival simulation** – `GetTrayTransportInfoTask` (triggered every 20 ms in absence of PLC integration) pops the next tray, moves it to the process queue, and emits a `PickUpPageMessage` through WebSocket channels (`GetTrayTransportInfoTask.java:23`).
4. **Offline operator handling** – failed pushes caused by disconnected operators are stashed in `SystemCache.putMsgForPushFailureReqMsgList`; `PushUnLoginPickUpMessageTask` retries delivery every 10 seconds until acknowledged (`RequestQueueDeliveryServiceImpl.java:118`).
5. **Shutdown safety** – `@PreDestroy` hooks drain scheduler thread pools to prevent orphaned polling threads during graceful service stops (`RequestQueueDeliveryServiceImpl.java:150`).

### Business State Catalogs
- **PLC Tray Status** (`EnumConstants.PLCStatus`): `0`=本地队列中, `1`=等待中, `2`=执行中, `3/4`=缓存位, `5/6`=拣取一层/二层, `7`=完成。状态 `5/6` 触发 WebSocket `/topic/trayArrived` 推送，提示操作员处理托盘。
- **Host Queue Execution** (`ExecuteStatusEnum`): `1`=待执行, `2`=执行中, `3`=已完成, `4`=失败。HMI 在确认时写回 `executeStatus=3` 并设置 `dealStatus=false` 以允许后续调度。
- **关键标记字段** (`HostQueueInstructionEntity`):
  - `dealStatus` 防止同一行重复写 PLC；`pauseMark` 代表主机暂停任务。
  - `textScreenSendMark`/`laserSendMark` 记录外设指令是否已下发；`hostSendMark`/`repeatStatus` 表示与主机交互状态。
  - `source` 区分指令来源（订单/手动等），驱动不同的回执接口。
- **托盘权限**：`LcapUser.isExtractTray == 1` + `LcapPerTrayMapping` 列表共同决定操作者可调度的托盘编码；缺失权限时 `/processQueue` 将返回提示。

### Real-Time Monitoring & WebSocket Channels
- `WebSocketTask` orchestrates multiple scheduled jobs (tray arrival checks, lift diagnostics, charging/shield polling, route health checks) and streams results over STOMP topics such as `/topic/trayArrived`, `/topic/getRunningStatus`, `/topic/checkhealth` (`wms-operator-controller/.../task/WebSocketTask.java:20`).
- `/api/screenDev/v1` WebSocket endpoints toggle these jobs via `WebSocketController`, allowing clients to start/stop tasks like manual positioning (`/getPositionPage`), tray state sampling, or remote service health checks (`WebSocketController.java:24`).
- PLC polling helpers reuse `IMachinePointService.getMultiplePLCValues`, converting results into map payloads for the subscribed UI (500 ms cadence by default).
- Health checks cascade through ping → port → optional API status calls, each wrapped with retries and pushed to `/topic/checkhealth`; failures surface localized error messages for operators monitoring remote WMS services (`WebSocketTask.java:166`).
- Scheduler resources (`ScheduledExecutorService`) manage task lifecycles, with each consumer-specific task retaining its own `ScheduledFuture` for safe cancellation and restart.

### Hardware & Diagnostic Utilities
- `TestController` exposes an extensive suite for LED text displays and laser positioning, bridging to TCP sockets managed by `TestServiceImpl` (`wms-operator-controller/.../common/TestController.java:19`).
- Display tests (`/textTest`, `/textTestAll`, `/textTestPosition`) send raw commands to IP-configurable controllers (default port `4000`), while `DisplayMapper` persists configuration values for reuse (`TestServiceImpl.java:34`).
- Laser routines connect to `SERVER_IP:2020`, issuing commands like `LASER_ON`, `MOVE X=0,Y=0,Z=1200,id=1`, and directional macros; cyclical scans use scheduled executors to iterate through calculated coordinates (`TestServiceImpl.java:53`).
- Calibration endpoints (`/changeBottomDistance`, `/getBottomDistance`) maintain offsets stored through `LaserMapper`, enabling rapid restore of saved positions after maintenance.
- Each diagnostic action returns a localized `Result` wrapper indicating success or failure, giving field technicians immediate feedback from the UI.
- Additional laser commands (`LASER_ON/OFF`, `MOVE X/Y/Z`, 四角预设) allow快速校准上下层，所有偏移数据通过 `LaserMapper` 持久化 (`TestServiceImpl.java:130`).

### WMS Interaction Patterns
1. **队列入库** – 主机调用 `/api/screen/dispatchQueue`（或 `/api/third/saveAndProcessQueue`）批量推送 `HostQueueInstructionDto`；HMI 清理未执行记录后插入并尝试写 PLC (`ScreenInstructionServiceImpl.java:58`).
2. **队列下发** – HMI 读取 PLC `getTray_queueId*`，避免覆盖正执行的托盘，仅对空槽调用 `machinePointService.processQueue` (`ScreenInstructionServiceImpl.java:241`).
3. **执行回执** – 操作完成后 `/api/third/confirmInOutShelf` 更新 `executeStatus=3`、写入 PLC 队列号，并调用主机 `/admin/inOrBound/*` 接口确认 (`WmsThirdController.java:55`).
4. **库存复核** – 前端通过 `/api/third/getInventoryInstruction` → `/getInventoryDetail` 查询任务，并在 `/inventoryInOutShelf` 提交上下架结果，使用 `QueueApiClient.postHostGenericApi` 携带用户级 Bearer Token。
5. **健康探测** – `/api/third/checkTray` + WebSocket 健康检查确保主机服务在线；失败信息实时推送给操作员以便人工接管。

## Authentication & Permission Flows
### Form Login Sequence (`/gw/screenDev/v1/sys/tologining`)
1. **Credential verification** – Spring Security authenticates `LoginUser{userName,password}` via the configured `AuthenticationManager`; success returns a `JwtUser` with authorities and language metadata (`wms-operator-controller/.../login/SysLoginController.java:62`).
2. **Context hydration** – the authenticated principal is stored in `UserContext` for downstream dictionary lookups and logging (`SysLoginController.java:88`).
3. **Authorization payload** – controller collects granted authorities, language, and user profile information (including tray extraction mode) by querying `LcapUserService` (`SysLoginController.java:103`).
4. **Session policy** – auto logout interval is fetched from the `AUTO_LOGIN_OUT_INTERVAL` dictionary (`ICommonDictionaryMapper`) and defaults to 30 minutes if unspecified (`SysLoginController.java:122`).
5. **JWT creation** – `JwtTokenUtils.createToken` signs a bearer token embedding roles and language with an expiration derived from the auto logout interval (`SysLoginController.java:129`).
6. **Route bootstrap** – complete route metadata is assembled from `LcapResource` records and returned to the UI alongside the token (`SysLoginController.java:133`).
7. **Localization** – response messages go through `GlobalExceptionHandler` resources, ensuring the UI receives language-specific success or error codes.

### Logout & Token Revocation
- `/gw/screenDev/v1/sys/logout` strips the bearer token and inserts it into the `JwtBlacklistService` store to prevent reuse (`SysLoginController.java:190`).
- Blacklist storage is in-memory but designed for pluggable persistence; every request passes through security filters that check this blacklist before granting access.

### Permission Data Model Snapshot
| Table / Entity | Purpose | Key Columns | Primary Services |
| --- | --- | --- | --- |
| `LcapUser` (`wms-operator-bean/.../permission/pojo/LcapUser.java:14`) | Stores operator profiles, login metadata, tray permissions flags, and auto logout settings | `userName`, `userType`, `language`, `autoLogOutInterval`, `isExtractTray` | `LcapUserService`, `SysLoginController`, `MachineController` |
| `LcapRole` (`wms-operator-bean/.../permission/pojo/LcapRole.java:11`) | Defines role records surfaced to JWT claims | `roleCode`, `roleName`, `description` | `LcapRoleService`, role mappers |
| `LcapPermission` (`wms-operator-bean/.../permission/pojo/LcapPermission.java:11`) | Represents functional permissions bound to routes or trays | `permissionCode`, `permissionName` | `LcapPermissionService` |
| `LcapUserRoleMapping` (`wms-operator-bean/.../permission/pojo/LcapUserRoleMapping.java:11`) | Many-to-many link between users and roles | `userId`, `roleId` | `LcapUserRoleMappingServiceImpl` |
| `LcapPerResMapping` (`wms-operator-bean/.../permission/pojo/LcapPerResMapping.java:10`) | Maps permissions to screen resources (menus/routes) | `permissionId`, `resourceId` | `LcapPerResMappingServiceImpl`, `ScreenController` |
| `LcapResource` (`wms-operator-bean/.../permission/pojo/LcapResource.java:11`) | Hierarchical menu/route definitions consumed by the HMI client | `resourceId`, `parentId`, `name`, `enName`, `description` | `SysLoginController#getRouteData`, `LcapResourceServiceImpl` |
| `LcapPerTrayMapping` (`wms-operator-bean/.../permission/pojo/LcapPerTrayMapping.java:11`) | Associates users/roles with tray access rights, enforced during queue operations | `userId`, `trayCode` | `MachineController`, `LcapPerTrayMappingServiceImpl` |
| `JwtBlacklist` (in-memory map inside `JwtBlacklistService.java:21`) | Tracks revoked tokens to support logout semantics | Token string, expiry timestamp | Security filters, `SysLoginController` |

### Permission Enforcement Touchpoints
- `MachineController.processQueue` checks tray entitlements via `LcapPerTrayMappingService`, ensuring operators can only extract authorized trays (`wms-operator-controller/.../management/MachineController.java:166`).
- `/api/users` endpoints in `OperatorController` manage CRUD for `LcapUser` entities and shadow users, feeding the same tables referenced above (`wms-operator-controller/.../operator/OperatorController.java:24`).
- Security filters (`JWTAuthenticationFilter`) decode tokens, hydrate `JwtUser`, and attach permissions/language to the request context for downstream localization (`wms-operator-controller/.../security/filter/JWTAuthenticationFilter.java:35`).

## Key Data Structures & DTOs
- **PLC Point Definition** – `MachinePositionInfo` models the `machine_point` table, including address, data area, offset, and cached value; `MachinePointCache` memoises lookups with read/write locks (`wms-operator-service/.../caches/MachinePointCache.java:12`).
- **Write Requests** – `MachineWriteInfo` and `MachineWriteInfoVO` capture PLC tag writes, associated queue IDs, status flags, and nested code/status pairs enabling multi-tag updates (`wms-operator-bean/.../management/pojo/MachineWriteInfoVO.java:14`).
- **Tray Snapshot** – `TrayWrapInfo` groups PLC tags for a tray slot (tray code, storage location, status, queue ID, task ID) so `MachineListener` can copy and manipulate them atomically (`wms-operator-service/.../service/listen/TrayWrapInfo.java:12`).
- **Queue Records** – `HostQueueInstructionEntity`, `WriteQueueTaskInfo`, and `RequestQueueInfo` persist host queues, surface PLC execution state, and feed downstream pick/put dashboards (`wms-operator-bean/.../management/vo/WriteQueueTaskInfo.java:6`).
- **Token Cache Entry** – `WmsUserTokenDTO` stores external WMS tokens with calculated expiry timestamps; `ThirdUserTokenCache` provides thread-safe retrieval and eviction (`wms-operator-bean/.../operator/dto/WmsUserTokenDTO.java:8`).

## Configuration & Feature Flags
- **Routing constants** – `ServiceConstants` defines `/gw/screenDev/v1`, `/api`, success/error keys, and message templates, ensuring controllers share consistent prefixes (`wms-operator-common/.../context/ServiceConstants.java:5`).
- **Simulation/local mode** – `LcapConstant` records (IDs `1` and `2`) toggle between local simulator and host-connected operation; certain APIs short-circuit when running offline (`ScreenInstructionServiceImpl.java:216`).
- **Queue sizing** – `SystemCache` exposes configurable queue capacities via `message.receivequeue.size` and `message.processqueue.size` and offers guarded enqueue/poll semantics for front-end messaging (`wms-operator-service/.../caches/SystemCache.java:32`).
- **Device connectivity** – PLC addresses, data areas, and offsets are read from `machine_point`; scheduled heartbeats (`PLCHeartBeatJob`, `LaserHeartBeatJob`) poll key registers at configurable intervals to ensure hardware availability (`wms-operator-service/.../job/PLCHeartBeatJob.java:40`).
- **External API credentials** – `QueueApiClient` pulls `api.client.{ak,sk,baseUrl,lowBaseUrl}` plus host/port overrides from `WmsAddrEntity`, signs each call, and manages per-user bearer tokens with automatic refresh (`wms-operator-service/.../communication/client/QueueApiClient.java:42`).

## Known Observations & Pain Points
- **Two-slot assumption** – PLC orchestration targets exactly two tray registers (`getTray_*1/2`); adding more lanes would ripple through controller switch logic, cache initialisation, and listener workflows (`MachineListener.java:60`).
- **Persistence leakage** – service methods directly construct `LambdaQueryWrapper`/`QueryWrapper` instances, blending repository and business rules and complicating unit testing (`ScreenInstructionServiceImpl.java:85`).
- **Error propagation** – numerous branches throw generic `RuntimeException`, relying on the global handler for translation but obscuring root-cause taxonomy for clients and monitoring.
- **Best-effort retries** – enqueue failures during `saveAndProcessQueue` capture sequence IDs but do not trigger automated retries or DLQ handling, leaving reconciliation to operators (`ScreenInstructionServiceImpl.java:256`).
- **Configuration sprawl** – behavioural switches span YAML (`message.*`), DB constants (`LcapConstant`), and hard-coded defaults (`ServiceConstants`), increasing environment drift risk.
- **Simulation gaps** – while PLC services can mimic hardware, ancillary actions (laser commands, host callbacks) still execute in “simulated” paths without abstractions, limiting offline/end-to-end testing.

## Data & Persistence Dependencies
- MyBatis mappers (`MachinePointMapper`, `HostQueueInstructionMapper`, `LcapUserRoleMappingMapper`, etc.) back every service with database access.
- Caches (`MachinePointCache`, `SystemCache`, `ThirdUserTokenCache`) optimise PLC metadata, queue sizing, and token reuse.
- Database schemas (SQLite/MySQL via `wmsdb`) store tray definitions, queue records, dictionary values, permission joins, and audit logs.

## Integration Points
- PLC integration relies on Modbus TCP via `PlcOperateService`, supporting both physical controllers and simulated responses configured through service flags.
- Host WMS interactions leverage signed REST calls, queue push/pull endpoints, and token caching; fallback URLs are configurable via `WmsAddrEntity`.
- Laser/diagnostic utilities interact with external devices through TCP clients inside `TestService`.
- WebSocketTask pushes tray status and heartbeat information to subscribed UI clients.

## Scheduled Jobs & Heartbeats
- `PLCHeartBeatJob` pings configured PLC registers every 3 seconds to validate connectivity and update machine heartbeat state (`wms-operator-service/.../job/PLCHeartBeatJob.java:40`).
- `LaserHeartBeatJob` drives a 60-second keep-alive for the laser measurement device, re-sending commands when connectivity drops (`wms-operator-service/.../job/LaserHeartBeatJob.java:34`).
- Additional listener start-up hooks (e.g., `MachineListener#startQueueListener`) bootstrap queue processing threads at application launch, acting as de facto daemons for tray dispatching.

## Error Handling & Observability
- `GlobalExceptionHandler` maps exceptions to localized error codes, standardising API responses (`wms-operator-controller/.../handler/GlobalExceptionHandler.java:20`).
- Structured logging uses `lombok.extern.slf4j.Slf4j` throughout services and listeners. Operator/error logs are persisted for forensic analysis.
- Health checks and watchdog logic exist in scheduled tasks and PLC readbacks, ensuring PLC access gaps are surfaced quickly.

## Modernization Targets (Proposed)
1. **API Surface Consolidation** – catalogue and classify every `/gw`, `/api`, and `/rest` endpoint, introduce versioned prefixes, and deprecate redundant routes while maintaining backward compatibility.
2. **Service Decomposition** – clarify boundaries between queue orchestration, PLC access, and host sync; extract interfaces for easier substitution in the Go rewrite and for simulation/real-mode toggles.
3. **Configuration Hygiene** – migrate hard-coded constants (host IDs, queue sizes, PLC addresses) into a centralized config model with environment overrides.
4. **Error & Audit Standardisation** – align response envelopes, error codes, and audit events, ensuring Go services can emit the same structures.
5. **Testing & Simulation** – formalize mocked PLC and host clients behind feature flags so automated tests can exercise queue flows without hardware.
6. **Documentation & Schema Sharing** – produce OpenAPI/Swagger definitions and ERDs to accompany this capability map, simplifying future parity validation.

This inventory should be updated as we analyse deeper service internals or retire legacy branches. It will also serve as the roadmap checkpoint before implementing API compliance and structural upgrades in the existing Java service.
