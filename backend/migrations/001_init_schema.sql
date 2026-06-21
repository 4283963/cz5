-- 烘干机表
CREATE TABLE IF NOT EXISTS dryers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    model VARCHAR(100),
    location VARCHAR(200) NOT NULL,
    capacity DECIMAL(10,2),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 作业记录表
CREATE TABLE IF NOT EXISTS operation_records (
    id SERIAL PRIMARY KEY,
    dryer_id INTEGER NOT NULL REFERENCES dryers(id) ON DELETE CASCADE,
    operation_date DATE NOT NULL,
    grain_type VARCHAR(50) NOT NULL,
    input_weight DECIMAL(10,2) NOT NULL,
    drying_hours DECIMAL(5,2) NOT NULL,
    initial_moisture DECIMAL(5,2) NOT NULL,
    final_moisture DECIMAL(5,2) NOT NULL,
    power_consumption DECIMAL(10,2) NOT NULL,
    quality_factor DECIMAL(10,4),
    energy_grade VARCHAR(10),
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_operation_records_dryer_id ON operation_records(dryer_id);
CREATE INDEX IF NOT EXISTS idx_operation_records_date ON operation_records(operation_date);
CREATE INDEX IF NOT EXISTS idx_dryers_location ON dryers(location);
