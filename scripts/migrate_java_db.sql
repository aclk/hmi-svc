-- 数据库迁移脚本：从Java后端vlm-hmi.db迁移PLC相关数据到Go后端数据库
-- 执行方式：sqlite3 ./data/vlm_device.db < scripts/migrate_java_db.sql

-- 先attach旧数据库
ATTACH DATABASE 'vlm-hmi.db' AS java_db;

-- 创建machine_point表（PLC点位配置）
CREATE TABLE IF NOT EXISTS machine_point (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    tag_name VARCHAR(50) DEFAULT NULL,
    description VARCHAR(255) DEFAULT NULL,
    tag_type VARCHAR(50) DEFAULT NULL,
    page_number INTEGER DEFAULT NULL,
    protocol VARCHAR(50) DEFAULT NULL,
    plc_ip VARCHAR(20) DEFAULT NULL,
    port INTEGER DEFAULT 0,
    plc_data_area VARCHAR(20) DEFAULT NULL,
    plc_data_type VARCHAR(20) DEFAULT NULL,
    plc_address VARCHAR(50) DEFAULT NULL,
    addr_offset INTEGER DEFAULT 0,
    loop INTEGER DEFAULT 0,
    max_value DECIMAL(15,2) DEFAULT NULL,
    min_value DECIMAL(15,2) DEFAULT NULL,
    state VARCHAR(10) DEFAULT NULL,
    plc_addr_type VARCHAR DEFAULT NULL,
    unit VARCHAR DEFAULT NULL,
    disable_flag INTEGER DEFAULT 0,
    lenth INTEGER DEFAULT 0,
    page VARCHAR(20) DEFAULT NULL,
    page_area VARCHAR(20) DEFAULT NULL,
    operate_screen_ip VARCHAR(20) DEFAULT NULL,
    created_time DATETIME DEFAULT NULL,
    updated_time DATETIME DEFAULT NULL,
    created_by VARCHAR(255) DEFAULT NULL,
    updated_by VARCHAR(255) DEFAULT NULL
);

-- 创建laser表（激光配置）
CREATE TABLE IF NOT EXISTS laser (
    laser_ip TEXT,
    laser_port TEXT,
    bottomDistance INTEGER,
    topDistance INTEGER,
    mibuZ INTEGER,
    topmibuZ INTEGER,
    dibuX INTEGER,
    dibuY INTEGER,
    dibumibuX INTEGER,
    dibumibuY INTEGER,
    topbumibuX INTEGER,
    topbumibuY INTEGER,
    trayX INTEGER,
    trayY INTEGER,
    trayZ INTEGER
);

-- 创建operator_log表（历史操作日志）
CREATE TABLE IF NOT EXISTS operator_log (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    operator_id TEXT NOT NULL,
    container_no TEXT,
    operator_ip TEXT,
    login_time DATETIME,
    login_out_time DATETIME,
    operator_start_time DATETIME,
    operator_end_time DATETIME,
    operator_menu TEXT,
    operator_name TEXT,
    api_name TEXT,
    operator_result INTEGER,
    response_time INTEGER,
    error_code TEXT,
    error_detail TEXT,
    operator_user_id INTEGER,
    operator_role INTEGER,
    tray_code INTEGER,
    request_param TEXT
);

-- 迁移machine_point数据（PLC点位配置，549条记录）
INSERT OR REPLACE INTO machine_point SELECT * FROM java_db.machine_point;

-- 迁移laser数据（激光配置，1条记录）
INSERT OR REPLACE INTO laser SELECT * FROM java_db.laser;

-- 迁移operator_log数据（历史操作日志，391条记录）
INSERT OR REPLACE INTO operator_log SELECT * FROM java_db.operator_log;

-- 创建索引优化查询性能
CREATE INDEX IF NOT EXISTS idx_machine_point_tag_name ON machine_point(tag_name);
CREATE INDEX IF NOT EXISTS idx_machine_point_plc_ip ON machine_point(plc_ip);
CREATE INDEX IF NOT EXISTS idx_operator_log_operator_id ON operator_log(operator_id);
CREATE INDEX IF NOT EXISTS idx_operator_log_login_time ON operator_log(login_time);

-- 分离数据库连接
DETACH DATABASE java_db;

-- 验证迁移结果
SELECT 'Migration Summary:' as info;
SELECT 'machine_point records:' as table_name, COUNT(*) as count FROM machine_point;
SELECT 'laser records:' as table_name, COUNT(*) as count FROM laser;
SELECT 'operator_log records:' as table_name, COUNT(*) as count FROM operator_log;