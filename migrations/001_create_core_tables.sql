-- Migration: 001_create_core_tables
-- Description: Core tables for industrial HMI system (simplified from Java LCAP framework)
-- Date: 2024-10-03
-- Based on: Industrial HMI standard requirements, simplified from server/wmsdb/wmslocal.db

-- =============================================================================
-- 1. 用户认证和授权 (User Authentication & Authorization)
-- =============================================================================

-- 用户表 (简化版，去除LCAP复杂字段)
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(64) NOT NULL UNIQUE,
    password VARCHAR(256) NOT NULL,
    display_name VARCHAR(100),
    email VARCHAR(128),
    phone VARCHAR(32),
    role VARCHAR(32) NOT NULL DEFAULT 'operator',  -- admin, supervisor, operator, viewer
    status VARCHAR(32) DEFAULT 'active',            -- active, inactive, locked
    language VARCHAR(10) DEFAULT 'zh_CN',           -- zh_CN, en_US

    -- HMI特定字段
    auto_logout_minutes INTEGER DEFAULT 30,         -- 自动登出时间(分钟)
    can_extract_tray INTEGER DEFAULT 1,             -- 是否可提取托盘
    show_warnings INTEGER DEFAULT 1,                -- 是否显示警告

    -- 审计字段
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    last_login_at DATETIME,
    created_by VARCHAR(64),
    updated_by VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

-- 用户会话表
CREATE TABLE IF NOT EXISTS user_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    session_token VARCHAR(256) NOT NULL UNIQUE,
    ip_address VARCHAR(50),
    user_agent TEXT,
    login_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    logout_at DATETIME,
    expires_at DATETIME NOT NULL,
    is_active INTEGER DEFAULT 1,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX IF NOT EXISTS idx_sessions_token ON user_sessions(session_token);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_active ON user_sessions(is_active, expires_at);

-- 权限托盘映射表 (保留，用于细粒度托盘访问控制)
CREATE TABLE IF NOT EXISTS user_tray_permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    tray_code VARCHAR(50) NOT NULL,
    can_read INTEGER DEFAULT 1,
    can_write INTEGER DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(64),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX IF NOT EXISTS idx_user_tray_user_id ON user_tray_permissions(user_id);
CREATE INDEX IF NOT EXISTS idx_user_tray_tray_code ON user_tray_permissions(tray_code);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_tray_unique ON user_tray_permissions(user_id, tray_code);

-- =============================================================================
-- 2. 系统配置 (System Configuration)
-- =============================================================================

-- 系统参数表 (简化的常量配置)
CREATE TABLE IF NOT EXISTS system_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    setting_key VARCHAR(128) NOT NULL UNIQUE,
    setting_value TEXT,
    setting_type VARCHAR(32) DEFAULT 'string',  -- string, integer, boolean, json
    category VARCHAR(50),                       -- system, plc, wms, warehouse, ui
    description TEXT,
    is_editable INTEGER DEFAULT 1,
    display_order INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_settings_key ON system_settings(setting_key);
CREATE INDEX IF NOT EXISTS idx_settings_category ON system_settings(category);

-- =============================================================================
-- 3. WMS集成相关表 (WMS Integration)
-- =============================================================================

-- WMS连接配置表
CREATE TABLE IF NOT EXISTS wms_connections (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    connection_name VARCHAR(100) NOT NULL,
    host VARCHAR(255) NOT NULL,
    port INTEGER NOT NULL,
    api_key VARCHAR(255),
    timeout_seconds INTEGER DEFAULT 30,
    is_primary INTEGER DEFAULT 0,              -- 是否主连接
    status VARCHAR(32) DEFAULT 'active',       -- active, inactive, error
    last_sync_at DATETIME,
    last_error TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_wms_conn_status ON wms_connections(status);
CREATE INDEX IF NOT EXISTS idx_wms_conn_primary ON wms_connections(is_primary);

-- WMS物料主表
CREATE TABLE IF NOT EXISTS wms_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    item_code VARCHAR(100) NOT NULL UNIQUE,
    item_name VARCHAR(200) NOT NULL,
    category VARCHAR(50),
    brand VARCHAR(100),
    unit VARCHAR(20),
    barcode VARCHAR(100),

    -- 物理属性
    length REAL,
    width REAL,
    height REAL,
    gross_weight REAL,
    net_weight REAL,

    -- 价格信息
    cost_price REAL,
    selling_price REAL,

    -- 库存控制
    min_stock INTEGER DEFAULT 0,
    max_stock INTEGER DEFAULT 0,
    reorder_point INTEGER DEFAULT 0,

    -- 同步信息
    sync_status VARCHAR(32) DEFAULT 'synced',  -- synced, pending, error
    source VARCHAR(32) DEFAULT 'wms',          -- wms, manual, import

    -- 审计字段
    remark TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(64),
    updated_by VARCHAR(64),
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_wms_items_code ON wms_items(item_code);
CREATE INDEX IF NOT EXISTS idx_wms_items_category ON wms_items(category);
CREATE INDEX IF NOT EXISTS idx_wms_items_barcode ON wms_items(barcode);
CREATE INDEX IF NOT EXISTS idx_wms_items_sync_status ON wms_items(sync_status);
CREATE INDEX IF NOT EXISTS idx_wms_items_deleted ON wms_items(deleted_at);

-- =============================================================================
-- 4. 主机队列指令表 (Host Queue Instructions) - 核心业务表
-- =============================================================================

CREATE TABLE IF NOT EXISTS host_instructions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- 指令基本信息
    instruction_id VARCHAR(100) UNIQUE,        -- 外部指令ID
    instruction_type VARCHAR(50) NOT NULL,     -- inbound, outbound, move, inventory
    instruction_name VARCHAR(100),
    priority INTEGER DEFAULT 0,
    sequence_no VARCHAR(50),

    -- 库位/托盘信息
    shelf_code VARCHAR(50),
    tray_code VARCHAR(50),
    grid_id INTEGER,

    -- 物料信息
    item_code VARCHAR(100),
    item_name VARCHAR(200),
    sku_code VARCHAR(100),
    requested_quantity REAL,
    actual_quantity REAL,

    -- 出口信息
    export_id INTEGER,
    export_code VARCHAR(50),
    export_priority INTEGER DEFAULT 0,

    -- 设备信息
    equipment_code VARCHAR(50),
    source_location VARCHAR(100),
    target_location VARCHAR(100),

    -- 执行状态
    status VARCHAR(32) DEFAULT 'pending',      -- pending, queued, executing, completed, failed, cancelled
    execute_progress INTEGER DEFAULT 0,        -- 0-100

    -- 操作员信息
    assigned_operator VARCHAR(64),
    executed_operator VARCHAR(64),

    -- 标记字段
    is_simulation INTEGER DEFAULT 0,
    is_paused INTEGER DEFAULT 0,
    is_urgent INTEGER DEFAULT 0,

    -- PLC集成
    plc_task_id VARCHAR(100),
    plc_sent INTEGER DEFAULT 0,
    laser_sent INTEGER DEFAULT 0,
    display_sent INTEGER DEFAULT 0,

    -- 错误处理
    error_code VARCHAR(50),
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,

    -- 时间记录
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    queued_at DATETIME,
    started_at DATETIME,
    completed_at DATETIME,

    -- 审计字段
    created_by VARCHAR(64),
    updated_by VARCHAR(64),
    notes TEXT,
    source VARCHAR(32) DEFAULT 'wms'
);

-- 索引优化
CREATE INDEX IF NOT EXISTS idx_host_inst_type ON host_instructions(instruction_type);
CREATE INDEX IF NOT EXISTS idx_host_inst_status ON host_instructions(status);
CREATE INDEX IF NOT EXISTS idx_host_inst_tray ON host_instructions(tray_code);
CREATE INDEX IF NOT EXISTS idx_host_inst_grid ON host_instructions(grid_id);
CREATE INDEX IF NOT EXISTS idx_host_inst_item ON host_instructions(item_code);
CREATE INDEX IF NOT EXISTS idx_host_inst_export ON host_instructions(export_id);
CREATE INDEX IF NOT EXISTS idx_host_inst_priority ON host_instructions(priority DESC, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_host_inst_created ON host_instructions(created_at);

-- =============================================================================
-- 5. PLC机器点位表 (Machine Points / PLC Tags)
-- =============================================================================

CREATE TABLE IF NOT EXISTS plc_tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- 点位标识
    tag_name VARCHAR(50) NOT NULL UNIQUE,
    tag_code VARCHAR(50) UNIQUE,
    description VARCHAR(255),
    tag_type VARCHAR(50),                      -- digital, analog, string, alarm
    tag_group VARCHAR(50),                     -- 点位分组

    -- PLC连接信息
    plc_name VARCHAR(50),
    plc_ip VARCHAR(50),
    plc_port INTEGER DEFAULT 502,
    protocol VARCHAR(50) DEFAULT 'modbus-tcp', -- modbus-tcp, opcua, s7

    -- 地址信息
    data_area VARCHAR(20),                     -- M, D, I, Q等
    data_type VARCHAR(20),                     -- BOOL, INT, REAL, STRING等
    address VARCHAR(50),                       -- 实际地址
    bit_offset INTEGER DEFAULT 0,
    byte_length INTEGER DEFAULT 0,

    -- 数值范围
    min_value REAL,
    max_value REAL,
    unit VARCHAR(20),
    scale_factor REAL DEFAULT 1.0,

    -- HMI显示
    display_page VARCHAR(50),                  -- HMI显示页面
    display_area VARCHAR(50),                  -- 显示区域
    display_order INTEGER DEFAULT 0,

    -- 采集控制
    scan_rate_ms INTEGER DEFAULT 1000,         -- 扫描频率(毫秒)
    is_enabled INTEGER DEFAULT 1,
    is_writable INTEGER DEFAULT 0,

    -- 报警配置
    alarm_enabled INTEGER DEFAULT 0,
    alarm_high REAL,
    alarm_low REAL,

    -- 审计字段
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(64),
    updated_by VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_plc_tags_name ON plc_tags(tag_name);
CREATE INDEX IF NOT EXISTS idx_plc_tags_type ON plc_tags(tag_type);
CREATE INDEX IF NOT EXISTS idx_plc_tags_group ON plc_tags(tag_group);
CREATE INDEX IF NOT EXISTS idx_plc_tags_plc_ip ON plc_tags(plc_ip);
CREATE INDEX IF NOT EXISTS idx_plc_tags_enabled ON plc_tags(is_enabled);

-- PLC点位实时值表
CREATE TABLE IF NOT EXISTS plc_tag_values (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tag_id INTEGER NOT NULL,
    tag_name VARCHAR(50) NOT NULL,
    value TEXT,                                -- 存储为文本，支持各种数据类型
    quality VARCHAR(32) DEFAULT 'good',        -- good, bad, uncertain
    timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tag_id) REFERENCES plc_tags(id)
);

CREATE INDEX IF NOT EXISTS idx_plc_values_tag_id ON plc_tag_values(tag_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_plc_values_tag_name ON plc_tag_values(tag_name, timestamp DESC);

-- =============================================================================
-- 6. 操作日志表 (Operation Logs)
-- =============================================================================

CREATE TABLE IF NOT EXISTS operation_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- 操作基本信息
    user_id INTEGER,
    username VARCHAR(64),
    operation_type VARCHAR(50),                -- login, logout, inbound, outbound, config等
    operation_name VARCHAR(100),
    api_endpoint VARCHAR(255),
    http_method VARCHAR(10),

    -- 业务数据
    tray_code VARCHAR(50),
    grid_id INTEGER,
    item_code VARCHAR(100),
    instruction_id VARCHAR(100),

    -- 请求响应
    request_params TEXT,                       -- JSON格式
    response_data TEXT,                        -- JSON格式
    response_time_ms INTEGER,

    -- 结果
    status VARCHAR(32),                        -- success, failed, error
    error_code VARCHAR(50),
    error_message TEXT,

    -- 客户端信息
    ip_address VARCHAR(50),
    user_agent TEXT,

    -- 时间记录
    started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_op_logs_user_id ON operation_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_op_logs_username ON operation_logs(username);
CREATE INDEX IF NOT EXISTS idx_op_logs_type ON operation_logs(operation_type);
CREATE INDEX IF NOT EXISTS idx_op_logs_tray ON operation_logs(tray_code);
CREATE INDEX IF NOT EXISTS idx_op_logs_started ON operation_logs(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_op_logs_status ON operation_logs(status);

-- =============================================================================
-- 7. 系统错误/告警日志 (Error & Alarm Logs)
-- =============================================================================

CREATE TABLE IF NOT EXISTS system_alarms (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- 告警信息
    alarm_code VARCHAR(50),
    alarm_type VARCHAR(50),                    -- error, warning, info
    alarm_level INTEGER DEFAULT 0,             -- 0=info, 1=warning, 2=error, 3=critical
    alarm_message TEXT NOT NULL,

    -- 业务关联
    instruction_id VARCHAR(100),
    tray_code VARCHAR(50),
    grid_id INTEGER,
    plc_tag_name VARCHAR(50),

    -- 状态
    status VARCHAR(32) DEFAULT 'active',       -- active, acknowledged, resolved

    -- 处理信息
    acknowledged_by VARCHAR(64),
    acknowledged_at DATETIME,
    resolved_by VARCHAR(64),
    resolved_at DATETIME,
    resolution_notes TEXT,

    -- 时间记录
    occurred_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_alarms_code ON system_alarms(alarm_code);
CREATE INDEX IF NOT EXISTS idx_alarms_type ON system_alarms(alarm_type);
CREATE INDEX IF NOT EXISTS idx_alarms_level ON system_alarms(alarm_level);
CREATE INDEX IF NOT EXISTS idx_alarms_status ON system_alarms(status);
CREATE INDEX IF NOT EXISTS idx_alarms_occurred ON system_alarms(occurred_at DESC);

-- =============================================================================
-- 8. 数据字典表 (Data Dictionary)
-- =============================================================================

CREATE TABLE IF NOT EXISTS dictionaries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    dict_code VARCHAR(50) NOT NULL UNIQUE,
    dict_name VARCHAR(100) NOT NULL,
    dict_type VARCHAR(50),                     -- system, business, ui
    description TEXT,
    is_editable INTEGER DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS dictionary_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    dict_code VARCHAR(50) NOT NULL,
    item_key VARCHAR(50) NOT NULL,
    item_value VARCHAR(200) NOT NULL,
    item_label VARCHAR(200),                   -- 显示标签
    item_color VARCHAR(50),                    -- UI颜色
    item_icon VARCHAR(50),                     -- UI图标
    sort_order INTEGER DEFAULT 0,
    is_active INTEGER DEFAULT 1,
    remark TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (dict_code) REFERENCES dictionaries(dict_code)
);

CREATE INDEX IF NOT EXISTS idx_dict_items_code ON dictionary_items(dict_code);
CREATE INDEX IF NOT EXISTS idx_dict_items_key ON dictionary_items(item_key);
CREATE UNIQUE INDEX IF NOT EXISTS idx_dict_items_unique ON dictionary_items(dict_code, item_key);

-- =============================================================================
-- 9. HMI界面配置表 (HMI Screen Configuration)
-- =============================================================================

CREATE TABLE IF NOT EXISTS hmi_screens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    screen_code VARCHAR(50) NOT NULL UNIQUE,
    screen_name VARCHAR(100) NOT NULL,
    screen_type VARCHAR(50),                   -- main, popup, dialog
    layout_config TEXT,                        -- JSON格式布局配置
    allowed_roles VARCHAR(255),                -- 逗号分隔的角色列表
    is_active INTEGER DEFAULT 1,
    sort_order INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_hmi_screens_code ON hmi_screens(screen_code);

-- =============================================================================
-- 10. 外部设备表 (External Devices)
-- =============================================================================

-- 文本显示屏
CREATE TABLE IF NOT EXISTS text_displays (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    display_code VARCHAR(50) NOT NULL UNIQUE,
    display_name VARCHAR(100),
    ip_address VARCHAR(50),
    port INTEGER,
    protocol VARCHAR(50) DEFAULT 'tcp',
    location VARCHAR(100),
    status VARCHAR(32) DEFAULT 'active',
    last_heartbeat_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_displays_code ON text_displays(display_code);
CREATE INDEX IF NOT EXISTS idx_displays_status ON text_displays(status);

-- 激光指示器
CREATE TABLE IF NOT EXISTS laser_pointers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    laser_code VARCHAR(50) NOT NULL UNIQUE,
    laser_name VARCHAR(100),
    ip_address VARCHAR(50),
    port INTEGER,
    protocol VARCHAR(50) DEFAULT 'tcp',
    location VARCHAR(100),
    status VARCHAR(32) DEFAULT 'active',
    last_heartbeat_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_lasers_code ON laser_pointers(laser_code);
CREATE INDEX IF NOT EXISTS idx_lasers_status ON laser_pointers(status);
