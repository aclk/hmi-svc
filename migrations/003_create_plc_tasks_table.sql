-- Migration: 003_create_plc_tasks_table
-- Description: Create PLC tasks table for tracking warehouse automation tasks
-- Date: 2024-10-03
-- Note: New table for PLC task management with simulation support

-- PLC任务表
CREATE TABLE IF NOT EXISTS plc_tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id VARCHAR(100) NOT NULL UNIQUE,
    task_type VARCHAR(50) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    priority INTEGER DEFAULT 0,
    tray_code VARCHAR(50),
    source_location VARCHAR(100),
    target_location VARCHAR(100),
    grid_code VARCHAR(50),
    item_code VARCHAR(100),
    quantity INTEGER DEFAULT 0,
    export_id INTEGER,
    user_id VARCHAR(50),
    simulation BOOLEAN DEFAULT 0,
    estimated_time INTEGER DEFAULT 0,
    actual_time INTEGER DEFAULT 0,
    progress INTEGER DEFAULT 0,
    error_code VARCHAR(50),
    error_message VARCHAR(500),
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    plc_response TEXT,
    metadata TEXT,
    queued_at DATETIME,
    started_at DATETIME,
    completed_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_plc_tasks_task_id ON plc_tasks(task_id);
CREATE INDEX IF NOT EXISTS idx_plc_tasks_task_type ON plc_tasks(task_type);
CREATE INDEX IF NOT EXISTS idx_plc_tasks_status ON plc_tasks(status);
CREATE INDEX IF NOT EXISTS idx_plc_tasks_priority ON plc_tasks(priority);
CREATE INDEX IF NOT EXISTS idx_plc_tasks_tray_code ON plc_tasks(tray_code);
CREATE INDEX IF NOT EXISTS idx_plc_tasks_grid_code ON plc_tasks(grid_code);
CREATE INDEX IF NOT EXISTS idx_plc_tasks_created_at ON plc_tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_plc_tasks_deleted_at ON plc_tasks(deleted_at);

-- 组合索引用于查询待执行任务
CREATE INDEX IF NOT EXISTS idx_plc_tasks_pending ON plc_tasks(status, priority, created_at);
