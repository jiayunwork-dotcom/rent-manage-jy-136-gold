-- 创建枚举类型
CREATE TYPE room_status AS ENUM ('vacant', 'rented', 'under_maintenance');
CREATE TYPE contract_status AS ENUM ('pending_sign', 'active', 'expired', 'terminated', 'renewed');
CREATE TYPE payment_cycle AS ENUM ('monthly', 'quarterly', 'half_yearly', 'yearly');
CREATE TYPE bill_status AS ENUM ('pending', 'paid', 'overdue', 'partial_paid');
CREATE TYPE repair_status AS ENUM ('submitted', 'confirmed', 'in_progress', 'completed', 'closed');

-- 房源表
CREATE TABLE properties (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    address TEXT NOT NULL,
    total_area DECIMAL(10,2) NOT NULL,
    property_fee_total DECIMAL(10,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 房间表
CREATE TABLE rooms (
    id SERIAL PRIMARY KEY,
    property_id INTEGER NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    room_number VARCHAR(50) NOT NULL,
    area DECIMAL(10,2) NOT NULL,
    orientation VARCHAR(20),
    has_private_bathroom BOOLEAN DEFAULT false,
    furniture_list TEXT,
    base_monthly_rent DECIMAL(10,2) NOT NULL,
    status room_status DEFAULT 'vacant',
    current_tenant_id INTEGER,
    last_water_reading DECIMAL(10,2) DEFAULT 0,
    last_electricity_reading DECIMAL(10,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 房间状态变更历史
CREATE TABLE room_status_history (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    old_status room_status,
    new_status room_status NOT NULL,
    reason TEXT,
    changed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 租客表
CREATE TABLE tenants (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    id_card VARCHAR(18) UNIQUE NOT NULL,
    phone VARCHAR(20) NOT NULL,
    emergency_contact VARCHAR(50),
    emergency_phone VARCHAR(20),
    work_unit VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 租住历史
CREATE TABLE rental_history (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    contract_id INTEGER,
    check_in_date DATE NOT NULL,
    check_out_date DATE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 合同表
CREATE TABLE contracts (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    previous_contract_id INTEGER REFERENCES contracts(id),
    contract_number VARCHAR(50) UNIQUE NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    monthly_rent DECIMAL(10,2) NOT NULL,
    deposit_amount DECIMAL(10,2) NOT NULL,
    payment_cycle payment_cycle NOT NULL,
    deposit_type VARCHAR(20) NOT NULL,
    status contract_status DEFAULT 'pending_sign',
    signed_at TIMESTAMP,
    deposit_returned DECIMAL(10,2) DEFAULT 0,
    deposit_deduction_reason TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 合同提醒
CREATE TABLE contract_reminders (
    id SERIAL PRIMARY KEY,
    contract_id INTEGER NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    reminder_type VARCHAR(20) NOT NULL,
    reminder_date DATE NOT NULL,
    is_read BOOLEAN DEFAULT false,
    is_sent BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 退租结算单
CREATE TABLE settlement_records (
    id SERIAL PRIMARY KEY,
    contract_id INTEGER NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    room_id INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    settlement_date DATE NOT NULL,
    check_out_date DATE NOT NULL,
    deposit_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    unpaid_bills DECIMAL(10,2) NOT NULL DEFAULT 0,
    damage_compensation DECIMAL(10,2) NOT NULL DEFAULT 0,
    repair_costs DECIMAL(10,2) NOT NULL DEFAULT 0,
    refund_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    remarks TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 水电阶梯定价配置
CREATE TABLE utility_pricing (
    id SERIAL PRIMARY KEY,
    type VARCHAR(20) NOT NULL,
    tier INTEGER NOT NULL,
    min_usage DECIMAL(10,2) NOT NULL,
    max_usage DECIMAL(10,2),
    price_per_unit DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(type, tier)
);

-- 账单表
CREATE TABLE bills (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    contract_id INTEGER NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    bill_number VARCHAR(50) UNIQUE NOT NULL,
    billing_period_start DATE NOT NULL,
    billing_period_end DATE NOT NULL,
    due_date DATE NOT NULL,
    rent_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    water_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    water_usage DECIMAL(10,2) DEFAULT 0,
    electricity_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    electricity_usage DECIMAL(10,2) DEFAULT 0,
    property_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    late_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    total_amount DECIMAL(10,2) NOT NULL,
    paid_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    status bill_status DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 账单支付记录
CREATE TABLE bill_payments (
    id SERIAL PRIMARY KEY,
    bill_id INTEGER NOT NULL REFERENCES bills(id) ON DELETE CASCADE,
    amount DECIMAL(10,2) NOT NULL,
    payment_method VARCHAR(50),
    payment_note TEXT,
    paid_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 支出表
CREATE TABLE expenses (
    id SERIAL PRIMARY KEY,
    property_id INTEGER REFERENCES properties(id) ON DELETE SET NULL,
    room_id INTEGER REFERENCES rooms(id) ON DELETE SET NULL,
    category VARCHAR(50) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    description TEXT,
    expense_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 维修工单表
CREATE TABLE repair_tickets (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    status repair_status DEFAULT 'submitted',
    repair_cost DECIMAL(10,2),
    charge_tenant BOOLEAN DEFAULT false,
    assigned_to VARCHAR(50),
    scheduled_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 维修照片
CREATE TABLE repair_photos (
    id SERIAL PRIMARY KEY,
    ticket_id INTEGER NOT NULL REFERENCES repair_tickets(id) ON DELETE CASCADE,
    photo_url TEXT NOT NULL,
    uploaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX idx_rooms_property_id ON rooms(property_id);
CREATE INDEX idx_rooms_status ON rooms(status);
CREATE INDEX idx_contracts_tenant_id ON contracts(tenant_id);
CREATE INDEX idx_contracts_room_id ON contracts(room_id);
CREATE INDEX idx_contracts_status ON contracts(status);
CREATE INDEX idx_contracts_end_date ON contracts(end_date);
CREATE INDEX idx_contracts_previous_id ON contracts(previous_contract_id);
CREATE INDEX idx_contract_reminders_contract_id ON contract_reminders(contract_id);
CREATE INDEX idx_contract_reminders_is_read ON contract_reminders(is_read);
CREATE INDEX idx_contract_reminders_reminder_date ON contract_reminders(reminder_date);
CREATE INDEX idx_settlement_records_contract_id ON settlement_records(contract_id);
CREATE INDEX idx_settlement_records_tenant_id ON settlement_records(tenant_id);
CREATE INDEX idx_bills_room_id ON bills(room_id);
CREATE INDEX idx_bills_tenant_id ON bills(tenant_id);
CREATE INDEX idx_bills_status ON bills(status);
CREATE INDEX idx_bills_due_date ON bills(due_date);
CREATE INDEX idx_bills_billing_period ON bills(billing_period_start, billing_period_end);
CREATE INDEX idx_repair_tickets_status ON repair_tickets(status);
CREATE INDEX idx_repair_tickets_charge_tenant ON repair_tickets(charge_tenant);

-- 插入默认水电定价
INSERT INTO utility_pricing (type, tier, min_usage, max_usage, price_per_unit) VALUES
('water', 1, 0, 10, 3.50),
('water', 2, 10, 20, 4.50),
('water', 3, 20, NULL, 5.50),
('electricity', 1, 0, 200, 0.56),
('electricity', 2, 200, 400, 0.61),
('electricity', 3, 400, NULL, 0.86);

-- 创建更新时间戳的触发器函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为需要的表创建触发器
CREATE TRIGGER update_properties_updated_at BEFORE UPDATE ON properties
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_rooms_updated_at BEFORE UPDATE ON rooms
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_tenants_updated_at BEFORE UPDATE ON tenants
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_contracts_updated_at BEFORE UPDATE ON contracts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_bills_updated_at BEFORE UPDATE ON bills
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_repair_tickets_updated_at BEFORE UPDATE ON repair_tickets
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
