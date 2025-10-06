-- Migration: 002_create_warehouse_tables
-- Description: Create warehouse grids, trays, and inventory tables
-- Date: 2024-10-03
-- Note: Extended warehouse management tables beyond Java version

-- 库位表
CREATE TABLE IF NOT EXISTS warehouse_grids (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    grid_code VARCHAR(50) NOT NULL UNIQUE,
    grid_name VARCHAR(100),
    tray_code VARCHAR(50),
    status VARCHAR(20) DEFAULT 'empty',
    item_code VARCHAR(100),
    item_name VARCHAR(200),
    current_quantity INTEGER DEFAULT 0,
    capacity INTEGER DEFAULT 100,
    unit VARCHAR(20),
    batch_number VARCHAR(50),
    expiry_date VARCHAR(50),
    production_date VARCHAR(50),
    location VARCHAR(100),
    zone VARCHAR(50),
    level INTEGER DEFAULT 1,
    position INTEGER DEFAULT 1,
    temperature REAL,
    humidity REAL,
    last_inbound_at DATETIME,
    last_outbound_at DATETIME,
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_grids_grid_code ON warehouse_grids(grid_code);
CREATE INDEX IF NOT EXISTS idx_grids_tray_code ON warehouse_grids(tray_code);
CREATE INDEX IF NOT EXISTS idx_grids_status ON warehouse_grids(status);
CREATE INDEX IF NOT EXISTS idx_grids_item_code ON warehouse_grids(item_code);
CREATE INDEX IF NOT EXISTS idx_grids_zone ON warehouse_grids(zone);

-- 托盘表
CREATE TABLE IF NOT EXISTS warehouse_trays (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tray_code VARCHAR(50) NOT NULL UNIQUE,
    tray_name VARCHAR(100),
    tray_type VARCHAR(50),
    status VARCHAR(20) DEFAULT 'idle',
    current_grid_code VARCHAR(50),
    target_location VARCHAR(100),
    zone VARCHAR(50),
    capacity INTEGER DEFAULT 100,
    current_load INTEGER DEFAULT 0,
    max_weight INTEGER DEFAULT 500,
    current_weight INTEGER DEFAULT 0,
    width INTEGER DEFAULT 0,
    height INTEGER DEFAULT 0,
    depth INTEGER DEFAULT 0,
    priority INTEGER DEFAULT 0,
    last_move_at DATETIME,
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_trays_tray_code ON warehouse_trays(tray_code);
CREATE INDEX IF NOT EXISTS idx_trays_status ON warehouse_trays(status);
CREATE INDEX IF NOT EXISTS idx_trays_current_grid_code ON warehouse_trays(current_grid_code);
CREATE INDEX IF NOT EXISTS idx_trays_zone ON warehouse_trays(zone);
CREATE INDEX IF NOT EXISTS idx_trays_priority ON warehouse_trays(priority);

-- 库存表
CREATE TABLE IF NOT EXISTS warehouse_inventory (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    item_code VARCHAR(100) NOT NULL,
    item_name VARCHAR(200),
    item_type VARCHAR(50),
    category VARCHAR(50),
    grid_code VARCHAR(50),
    tray_code VARCHAR(50),
    quantity INTEGER DEFAULT 0 NOT NULL,
    available_qty INTEGER DEFAULT 0,
    reserved_qty INTEGER DEFAULT 0,
    unit VARCHAR(20),
    batch_number VARCHAR(50),
    expiry_date VARCHAR(50),
    production_date VARCHAR(50),
    supplier VARCHAR(200),
    cost REAL DEFAULT 0,
    price REAL DEFAULT 0,
    status VARCHAR(20) DEFAULT 'normal',
    zone VARCHAR(50),
    location VARCHAR(100),
    min_stock_level INTEGER DEFAULT 0,
    max_stock_level INTEGER DEFAULT 0,
    reorder_point INTEGER DEFAULT 0,
    last_inbound_at DATETIME,
    last_outbound_at DATETIME,
    last_count_at DATETIME,
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_inventory_item_code ON warehouse_inventory(item_code);
CREATE INDEX IF NOT EXISTS idx_inventory_grid_code ON warehouse_inventory(grid_code);
CREATE INDEX IF NOT EXISTS idx_inventory_tray_code ON warehouse_inventory(tray_code);
CREATE INDEX IF NOT EXISTS idx_inventory_batch_number ON warehouse_inventory(batch_number);
CREATE INDEX IF NOT EXISTS idx_inventory_item_type ON warehouse_inventory(item_type);
CREATE INDEX IF NOT EXISTS idx_inventory_category ON warehouse_inventory(category);
CREATE INDEX IF NOT EXISTS idx_inventory_status ON warehouse_inventory(status);
CREATE INDEX IF NOT EXISTS idx_inventory_zone ON warehouse_inventory(zone);

-- 插入测试数据
INSERT INTO warehouse_grids (grid_code, grid_name, status, capacity, zone, level, position) VALUES
    ('A1-01', 'A区1号库位01', 'empty', 100, 'A', 1, 1),
    ('A1-02', 'A区1号库位02', 'empty', 100, 'A', 1, 2),
    ('A1-03', 'A区1号库位03', 'empty', 100, 'A', 1, 3),
    ('B1-01', 'B区1号库位01', 'empty', 150, 'B', 1, 1),
    ('B1-02', 'B区1号库位02', 'empty', 150, 'B', 1, 2);

INSERT INTO warehouse_trays (tray_code, tray_name, tray_type, status, zone, capacity, max_weight) VALUES
    ('T001', '托盘001', 'standard', 'idle', 'A', 100, 500),
    ('T002', '托盘002', 'standard', 'idle', 'A', 100, 500),
    ('T003', '托盘003', 'heavy', 'idle', 'B', 150, 1000),
    ('T004', '托盘004', 'standard', 'idle', 'B', 100, 500);
