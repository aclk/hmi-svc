-- Migration: 004_seed_initial_data
-- Description: Seed initial data for HMI system setup (simplified schema)
-- Date: 2024-10-03

-- =============================================================================
-- 1. 默认用户数据
-- =============================================================================

-- 创建默认用户 (密码: admin123, operator123, viewer123)
-- 使用bcrypt加密，成本因子10
INSERT OR IGNORE INTO users (username, password, display_name, role, status, language, can_extract_tray, show_warnings)
VALUES
    ('admin', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z2qY6wdcB3o6z7q5q9Xv4H12', '系统管理员', 'admin', 'active', 'zh_CN', 1, 1),
    ('supervisor', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z2qY6wdcB3o6z7q5q9Xv4H12', '主管', 'supervisor', 'active', 'zh_CN', 1, 1),
    ('operator', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z2qY6wdcB3o6z7q5q9Xv4H12', '操作员', 'operator', 'active', 'zh_CN', 1, 1),
    ('viewer', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z2qY6wdcB3o6z7q5q9Xv4H12', '查看员', 'viewer', 'active', 'zh_CN', 0, 0);

-- =============================================================================
-- 2. 系统参数配置
-- =============================================================================

INSERT OR IGNORE INTO system_settings (setting_key, setting_value, setting_type, category, description, is_editable, display_order)
VALUES
    -- 系统配置
    ('system.name', 'VLM HMI System', 'string', 'system', '系统名称', 1, 1),
    ('system.version', '2.0.0', 'string', 'system', '系统版本', 0, 2),
    ('system.company', 'Your Company', 'string', 'system', '公司名称', 1, 3),
    ('system.language.default', 'zh_CN', 'string', 'system', '默认语言', 1, 4),
    ('system.timezone', 'Asia/Shanghai', 'string', 'system', '时区', 1, 5),

    -- PLC配置
    ('plc.simulation_mode', 'true', 'boolean', 'plc', 'PLC模拟模式', 1, 10),
    ('plc.default_ip', '192.168.1.100', 'string', 'plc', '默认PLC IP地址', 1, 11),
    ('plc.default_port', '502', 'integer', 'plc', '默认PLC端口', 1, 12),
    ('plc.connection_timeout', '5', 'integer', 'plc', 'PLC连接超时(秒)', 1, 13),
    ('plc.task_timeout', '300', 'integer', 'plc', 'PLC任务超时(秒)', 1, 14),
    ('plc.max_retries', '3', 'integer', 'plc', '最大重试次数', 1, 15),
    ('plc.scan_rate', '1000', 'integer', 'plc', '扫描频率(毫秒)', 1, 16),

    -- WMS配置
    ('wms.sync_interval', '300', 'integer', 'wms', 'WMS同步间隔(秒)', 1, 20),
    ('wms.auto_sync', 'true', 'boolean', 'wms', '是否自动同步', 1, 21),
    ('wms.connection_timeout', '30', 'integer', 'wms', 'WMS连接超时(秒)', 1, 22),

    -- 仓库配置
    ('warehouse.default_grid_capacity', '100', 'integer', 'warehouse', '默认库位容量', 1, 30),
    ('warehouse.default_tray_capacity', '100', 'integer', 'warehouse', '默认托盘容量', 1, 31),
    ('warehouse.auto_allocate', 'true', 'boolean', 'warehouse', '是否自动分配库位', 1, 32),

    -- UI配置
    ('ui.session_timeout', '1800', 'integer', 'ui', '会话超时(秒)', 1, 40),
    ('ui.auto_refresh_interval', '5', 'integer', 'ui', '自动刷新间隔(秒)', 1, 41),
    ('ui.items_per_page', '20', 'integer', 'ui', '每页显示条数', 1, 42),
    ('ui.theme', 'industrial-dark', 'string', 'ui', '界面主题', 1, 43),
    ('ui.touch_mode', 'true', 'boolean', 'ui', '触摸模式', 1, 44),

    -- 日志配置
    ('log.retention_days', '30', 'integer', 'system', '日志保留天数', 1, 50),
    ('log.operation_log_enabled', 'true', 'boolean', 'system', '是否记录操作日志', 1, 51),
    ('log.alarm_log_enabled', 'true', 'boolean', 'system', '是否记录告警日志', 1, 52),

    -- 安全配置
    ('security.password_min_length', '6', 'integer', 'system', '密码最小长度', 1, 60),
    ('security.max_login_attempts', '5', 'integer', 'system', '最大登录尝试次数', 1, 61),
    ('security.lockout_duration', '300', 'integer', 'system', '账户锁定时长(秒)', 1, 62);

-- =============================================================================
-- 3. WMS连接配置
-- =============================================================================

INSERT OR IGNORE INTO wms_connections (connection_name, host, port, timeout_seconds, is_primary, status)
VALUES ('Primary WMS', '192.168.118.16', 8089, 30, 1, 'active');

-- =============================================================================
-- 4. 数据字典
-- =============================================================================

-- 指令类型字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('instruction_type', '指令类型', 'business', '主机队列指令类型');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('instruction_type', 'inbound', 'inbound', '入库', 'blue', 1, 1),
    ('instruction_type', 'outbound', 'outbound', '出库', 'orange', 2, 1),
    ('instruction_type', 'move', 'move', '移库', 'purple', 3, 1),
    ('instruction_type', 'inventory', 'inventory', '盘点', 'green', 4, 1);

-- 指令状态字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('instruction_status', '指令状态', 'business', '主机队列指令状态');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('instruction_status', 'pending', 'pending', '待执行', 'gray', 1, 1),
    ('instruction_status', 'queued', 'queued', '已入队', 'blue', 2, 1),
    ('instruction_status', 'executing', 'executing', '执行中', 'yellow', 3, 1),
    ('instruction_status', 'completed', 'completed', '已完成', 'green', 4, 1),
    ('instruction_status', 'failed', 'failed', '失败', 'red', 5, 1),
    ('instruction_status', 'cancelled', 'cancelled', '已取消', 'gray', 6, 1);

-- PLC任务类型字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('plc_task_type', 'PLC任务类型', 'system', 'PLC任务类型定义');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('plc_task_type', 'move_tray', 'move_tray', '移动托盘', 'blue', 1, 1),
    ('plc_task_type', 'inbound', 'inbound', '入库', 'green', 2, 1),
    ('plc_task_type', 'outbound', 'outbound', '出库', 'orange', 3, 1),
    ('plc_task_type', 'pickup', 'pickup', '取货', 'purple', 4, 1),
    ('plc_task_type', 'putdown', 'putdown', '放货', 'cyan', 5, 1),
    ('plc_task_type', 'emergency', 'emergency', '紧急停止', 'red', 6, 1),
    ('plc_task_type', 'maintenance', 'maintenance', '维护模式', 'yellow', 7, 1);

-- PLC任务状态字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('plc_task_status', 'PLC任务状态', 'system', 'PLC任务状态定义');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('plc_task_status', 'pending', 'pending', '待执行', 'gray', 1, 1),
    ('plc_task_status', 'queued', 'queued', '已入队', 'blue', 2, 1),
    ('plc_task_status', 'executing', 'executing', '执行中', 'yellow', 3, 1),
    ('plc_task_status', 'completed', 'completed', '已完成', 'green', 4, 1),
    ('plc_task_status', 'failed', 'failed', '失败', 'red', 5, 1),
    ('plc_task_status', 'cancelled', 'cancelled', '已取消', 'gray', 6, 1),
    ('plc_task_status', 'timeout', 'timeout', '超时', 'orange', 7, 1);

-- 用户角色字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('user_role', '用户角色', 'system', '用户角色定义');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('user_role', 'admin', 'admin', '系统管理员', 'red', 1, 1),
    ('user_role', 'supervisor', 'supervisor', '主管', 'orange', 2, 1),
    ('user_role', 'operator', 'operator', '操作员', 'blue', 3, 1),
    ('user_role', 'viewer', 'viewer', '查看员', 'gray', 4, 1);

-- 库位状态字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('grid_status', '库位状态', 'business', '库位状态定义');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('grid_status', 'empty', 'empty', '空闲', 'gray', 1, 1),
    ('grid_status', 'occupied', 'occupied', '占用', 'green', 2, 1),
    ('grid_status', 'reserved', 'reserved', '预留', 'blue', 3, 1),
    ('grid_status', 'locked', 'locked', '锁定', 'red', 4, 1),
    ('grid_status', 'maintenance', 'maintenance', '维护', 'yellow', 5, 1);

-- 托盘状态字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('tray_status', '托盘状态', 'business', '托盘状态定义');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('tray_status', 'idle', 'idle', '空闲', 'gray', 1, 1),
    ('tray_status', 'moving', 'moving', '移动中', 'blue', 2, 1),
    ('tray_status', 'at_port', 'at_port', '在出口', 'green', 3, 1),
    ('tray_status', 'loading', 'loading', '装载中', 'yellow', 4, 1),
    ('tray_status', 'error', 'error', '故障', 'red', 5, 1);

-- 告警级别字典
INSERT OR IGNORE INTO dictionaries (dict_code, dict_name, dict_type, description)
VALUES ('alarm_level', '告警级别', 'system', '告警级别定义');

INSERT OR IGNORE INTO dictionary_items (dict_code, item_key, item_value, item_label, item_color, sort_order, is_active)
VALUES
    ('alarm_level', '0', 'info', '提示', 'blue', 1, 1),
    ('alarm_level', '1', 'warning', '警告', 'yellow', 2, 1),
    ('alarm_level', '2', 'error', '错误', 'orange', 3, 1),
    ('alarm_level', '3', 'critical', '严重', 'red', 4, 1);

-- =============================================================================
-- 5. HMI界面配置
-- =============================================================================

INSERT OR IGNORE INTO hmi_screens (screen_code, screen_name, screen_type, allowed_roles, is_active, sort_order)
VALUES
    ('home', '主页', 'main', 'admin,supervisor,operator,viewer', 1, 1),
    ('warehouse', '仓库管理', 'main', 'admin,supervisor,operator', 1, 2),
    ('inventory', '库存查询', 'main', 'admin,supervisor,operator,viewer', 1, 3),
    ('instructions', '指令队列', 'main', 'admin,supervisor,operator', 1, 4),
    ('plc_monitor', 'PLC监控', 'main', 'admin,supervisor', 1, 5),
    ('alarms', '告警管理', 'main', 'admin,supervisor,operator', 1, 6),
    ('users', '用户管理', 'main', 'admin', 1, 7),
    ('settings', '系统设置', 'main', 'admin,supervisor', 1, 8),
    ('reports', '报表统计', 'main', 'admin,supervisor,viewer', 1, 9);

-- =============================================================================
-- 6. 示例PLC点位配置
-- =============================================================================

INSERT OR IGNORE INTO plc_tags (tag_name, description, tag_type, tag_group, plc_ip, plc_port, data_area, data_type, address, is_enabled, is_writable)
VALUES
    ('TRAY_POSITION', '托盘位置', 'analog', 'status', '192.168.1.100', 502, 'D', 'INT', 'D100', 1, 0),
    ('TRAY_MOVING', '托盘运动状态', 'digital', 'status', '192.168.1.100', 502, 'M', 'BOOL', 'M10.0', 1, 0),
    ('EMERGENCY_STOP', '急停按钮', 'digital', 'safety', '192.168.1.100', 502, 'I', 'BOOL', 'I0.0', 1, 0),
    ('MOTOR_SPEED', '电机速度', 'analog', 'motor', '192.168.1.100', 502, 'D', 'REAL', 'D200', 1, 1),
    ('GRID_SENSOR_01', '库位传感器01', 'digital', 'sensor', '192.168.1.100', 502, 'I', 'BOOL', 'I1.0', 1, 0),
    ('EXPORT_01_READY', '出口01就绪', 'digital', 'export', '192.168.1.100', 502, 'M', 'BOOL', 'M20.0', 1, 0);

-- =============================================================================
-- 7. 外部设备配置
-- =============================================================================

INSERT OR IGNORE INTO text_displays (display_code, display_name, ip_address, port, location, status)
VALUES
    ('DISPLAY_01', '1号显示屏', '192.168.1.201', 8001, 'EXPORT_01', 'active'),
    ('DISPLAY_02', '2号显示屏', '192.168.1.202', 8001, 'EXPORT_02', 'active');

INSERT OR IGNORE INTO laser_pointers (laser_code, laser_name, ip_address, port, location, status)
VALUES
    ('LASER_01', '1号激光指示器', '192.168.1.211', 8002, 'EXPORT_01', 'active'),
    ('LASER_02', '2号激光指示器', '192.168.1.212', 8002, 'EXPORT_02', 'active');
