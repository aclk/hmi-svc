-- 数据库字段优化脚本
-- 修复字段名称拼写错误和优化数据类型

-- 1. 修复 machine_point 表的字段名称拼写错误: lenth -> length
BEGIN TRANSACTION;

-- 创建新的优化表结构
CREATE TABLE machine_point_new (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    tag_name VARCHAR(50) NOT NULL,                    -- 标签名称，设为NOT NULL
    description VARCHAR(255) DEFAULT '',               -- 描述，默认空字符串
    tag_type VARCHAR(50) DEFAULT '',                   -- 标签类型
    page_number INTEGER DEFAULT NULL,                  -- 页面编号
    protocol VARCHAR(50) DEFAULT 'ModbusTCP',          -- 协议，默认ModbusTCP
    plc_ip VARCHAR(20) NOT NULL,                       -- PLC IP，设为NOT NULL
    port INTEGER DEFAULT 502,                          -- 端口，默认502
    plc_data_area VARCHAR(20) DEFAULT '',              -- PLC数据区域
    plc_data_type VARCHAR(20) DEFAULT '',              -- PLC数据类型
    plc_address VARCHAR(50) DEFAULT '',                -- PLC地址
    addr_offset INTEGER DEFAULT 0,                     -- 地址偏移
    loop INTEGER DEFAULT 0,                            -- 循环
    max_value DECIMAL(15,2) DEFAULT NULL,              -- 最大值
    min_value DECIMAL(15,2) DEFAULT NULL,              -- 最小值
    state VARCHAR(10) DEFAULT 'normal',                -- 状态，默认normal
    plc_addr_type VARCHAR(20) DEFAULT '',              -- PLC地址类型
    unit VARCHAR(20) DEFAULT '',                       -- 单位
    disable_flag INTEGER DEFAULT 0 CHECK (disable_flag IN (0, 1)), -- 禁用标志，约束0或1
    length INTEGER DEFAULT 0,                          -- 修复拼写: lenth -> length
    page VARCHAR(20) DEFAULT '',                       -- 页面
    page_area VARCHAR(20) DEFAULT '',                  -- 页面区域
    operate_screen_ip VARCHAR(20) DEFAULT '',          -- 操作屏IP
    created_time DATETIME DEFAULT CURRENT_TIMESTAMP,   -- 创建时间，默认当前时间
    updated_time DATETIME DEFAULT CURRENT_TIMESTAMP,   -- 更新时间，默认当前时间
    created_by VARCHAR(255) DEFAULT 'system',          -- 创建者，默认system
    updated_by VARCHAR(255) DEFAULT 'system'           -- 更新者，默认system
);

-- 迁移数据到新表
INSERT INTO machine_point_new (
    id, tag_name, description, tag_type, page_number, protocol, plc_ip, port,
    plc_data_area, plc_data_type, plc_address, addr_offset, loop, max_value,
    min_value, state, plc_addr_type, unit, disable_flag, length, page,
    page_area, operate_screen_ip, created_time, updated_time, created_by, updated_by
)
SELECT
    id,
    COALESCE(tag_name, '') as tag_name,
    COALESCE(description, '') as description,
    COALESCE(tag_type, '') as tag_type,
    page_number,
    COALESCE(protocol, 'ModbusTCP') as protocol,
    COALESCE(plc_ip, '') as plc_ip,
    COALESCE(port, 502) as port,
    COALESCE(plc_data_area, '') as plc_data_area,
    COALESCE(plc_data_type, '') as plc_data_type,
    COALESCE(plc_address, '') as plc_address,
    COALESCE(addr_offset, 0) as addr_offset,
    COALESCE(loop, 0) as loop,
    max_value,
    min_value,
    COALESCE(state, 'normal') as state,
    COALESCE(plc_addr_type, '') as plc_addr_type,
    COALESCE(unit, '') as unit,
    COALESCE(disable_flag, 0) as disable_flag,
    COALESCE(lenth, 0) as length,  -- 修复字段名称
    COALESCE(page, '') as page,
    COALESCE(page_area, '') as page_area,
    COALESCE(operate_screen_ip, '') as operate_screen_ip,
    COALESCE(created_time, CURRENT_TIMESTAMP) as created_time,
    COALESCE(updated_time, CURRENT_TIMESTAMP) as updated_time,
    COALESCE(created_by, 'system') as created_by,
    COALESCE(updated_by, 'system') as updated_by
FROM machine_point;

-- 删除旧表
DROP TABLE machine_point;

-- 重命名新表
ALTER TABLE machine_point_new RENAME TO machine_point;

-- 创建优化的索引
CREATE UNIQUE INDEX idx_machine_point_tag_name ON machine_point(tag_name);
CREATE INDEX idx_machine_point_plc_ip ON machine_point(plc_ip);
CREATE INDEX idx_machine_point_page ON machine_point(page);
CREATE INDEX idx_machine_point_disable_flag ON machine_point(disable_flag);
CREATE INDEX idx_machine_point_plc_ip_page ON machine_point(plc_ip, page);
CREATE INDEX idx_machine_point_created_time ON machine_point(created_time);

-- 2. 优化 laser 表结构
CREATE TABLE laser_new (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,     -- 添加主键ID
    laser_ip TEXT NOT NULL,                            -- 激光IP，设为NOT NULL
    laser_port TEXT DEFAULT '8080',                    -- 激光端口，默认8080
    bottom_distance INTEGER DEFAULT 0,                 -- 底部距离
    top_distance INTEGER DEFAULT 0,                    -- 顶部距离
    mibu_z INTEGER DEFAULT 0,                          -- 密布Z
    top_mibu_z INTEGER DEFAULT 0,                      -- 顶部密布Z
    dibu_x INTEGER DEFAULT 0,                          -- 底部X
    dibu_y INTEGER DEFAULT 0,                          -- 底部Y
    dibu_mibu_x INTEGER DEFAULT 0,                     -- 底部密布X
    dibu_mibu_y INTEGER DEFAULT 0,                     -- 底部密布Y
    top_bu_mibu_x INTEGER DEFAULT 0,                   -- 顶部密布X
    top_bu_mibu_y INTEGER DEFAULT 0,                   -- 顶部密布Y
    tray_x INTEGER DEFAULT 0,                          -- 托盘X
    tray_y INTEGER DEFAULT 0,                          -- 托盘Y
    tray_z INTEGER DEFAULT 0,                          -- 托盘Z
    created_time DATETIME DEFAULT CURRENT_TIMESTAMP,   -- 创建时间
    updated_time DATETIME DEFAULT CURRENT_TIMESTAMP,   -- 更新时间
    created_by VARCHAR(255) DEFAULT 'system',          -- 创建者
    updated_by VARCHAR(255) DEFAULT 'system'           -- 更新者
);

-- 迁移 laser 数据
INSERT INTO laser_new (
    laser_ip, laser_port, bottom_distance, top_distance, mibu_z, top_mibu_z,
    dibu_x, dibu_y, dibu_mibu_x, dibu_mibu_y, top_bu_mibu_x, top_bu_mibu_y,
    tray_x, tray_y, tray_z, created_time, updated_time, created_by, updated_by
)
SELECT
    COALESCE(laser_ip, '') as laser_ip,
    COALESCE(laser_port, '8080') as laser_port,
    COALESCE(bottomDistance, 0) as bottom_distance,
    COALESCE(topDistance, 0) as top_distance,
    COALESCE(mibuZ, 0) as mibu_z,
    COALESCE(topmibuZ, 0) as top_mibu_z,
    COALESCE(dibuX, 0) as dibu_x,
    COALESCE(dibuY, 0) as dibu_y,
    COALESCE(dibumibuX, 0) as dibu_mibu_x,
    COALESCE(dibumibuY, 0) as dibu_mibu_y,
    COALESCE(topbumibuX, 0) as top_bu_mibu_x,
    COALESCE(topbumibuY, 0) as top_bu_mibu_y,
    COALESCE(trayX, 0) as tray_x,
    COALESCE(trayY, 0) as tray_y,
    COALESCE(trayZ, 0) as tray_z,
    CURRENT_TIMESTAMP as created_time,
    CURRENT_TIMESTAMP as updated_time,
    'system' as created_by,
    'system' as updated_by
FROM laser;

-- 删除旧表
DROP TABLE laser;

-- 重命名新表
ALTER TABLE laser_new RENAME TO laser;

-- 创建激光表索引
CREATE INDEX idx_laser_ip ON laser(laser_ip);

COMMIT;

-- 创建触发器自动更新 updated_time
CREATE TRIGGER update_machine_point_updated_time
    AFTER UPDATE ON machine_point
    FOR EACH ROW
BEGIN
    UPDATE machine_point SET updated_time = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER update_laser_updated_time
    AFTER UPDATE ON laser
    FOR EACH ROW
BEGIN
    UPDATE laser SET updated_time = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

-- 验证优化结果
SELECT 'Optimization Summary:' as info;
SELECT 'machine_point records:' as table_name, COUNT(*) as count FROM machine_point;
SELECT 'laser records:' as table_name, COUNT(*) as count FROM laser;

-- 显示新的表结构
.schema machine_point
.schema laser