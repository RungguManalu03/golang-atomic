CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS customers (
    id VARCHAR(36) PRIMARY KEY,
    nik VARCHAR(16) UNIQUE NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    legal_name VARCHAR(255) NOT NULL,
    birth_place VARCHAR(100) NOT NULL,
    birth_date DATE NOT NULL,
    salary DECIMAL(15, 2) NOT NULL CHECK (salary >= 0),
    ktp_photo TEXT NOT NULL,
    selfie_photo TEXT NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_customers_nik ON customers(nik);
CREATE INDEX idx_customers_email ON customers(email);
CREATE INDEX idx_customers_is_active ON customers(is_active);

CREATE TABLE IF NOT EXISTS credit_limits (
    id VARCHAR(36) PRIMARY KEY,
    customer_id VARCHAR(36) UNIQUE NOT NULL,
    tenor_1_month DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (tenor_1_month >= 0),
    tenor_2_month DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (tenor_2_month >= 0),
    tenor_3_month DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (tenor_3_month >= 0),
    tenor_6_month DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (tenor_6_month >= 0),
    available_tenor_1 DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (available_tenor_1 >= 0),
    available_tenor_2 DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (available_tenor_2 >= 0),
    available_tenor_3 DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (available_tenor_3 >= 0),
    available_tenor_6 DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (available_tenor_6 >= 0),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE
);

CREATE INDEX idx_credit_limits_customer_id ON credit_limits(customer_id);

CREATE TABLE IF NOT EXISTS transactions (
    id VARCHAR(36) PRIMARY KEY,
    customer_id VARCHAR(36) NOT NULL,
    contract_number VARCHAR(50) UNIQUE NOT NULL,
    asset_name VARCHAR(255) NOT NULL,
    otr DECIMAL(15, 2) NOT NULL CHECK (otr > 0),
    admin_fee DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (admin_fee >= 0),
    installment_amount DECIMAL(15, 2) NOT NULL CHECK (installment_amount > 0),
    interest_amount DECIMAL(15, 2) NOT NULL DEFAULT 0 CHECK (interest_amount >= 0),
    tenor INT NOT NULL CHECK (tenor IN (1, 2, 3, 6)),
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'COMPLETED')),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE
);

-- Indexes for transactions
CREATE INDEX idx_transactions_customer_id ON transactions(customer_id);
CREATE INDEX idx_transactions_contract_number ON transactions(contract_number);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);

-- Table: assets (optional, for asset catalog)
CREATE TABLE IF NOT EXISTS assets (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (category IN ('WHITE_GOODS', 'MOTOR', 'MOBIL')),
    brand VARCHAR(100),
    model VARCHAR(100),
    price DECIMAL(15, 2) NOT NULL CHECK (price >= 0),
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for assets
CREATE INDEX idx_assets_category ON assets(category);
CREATE INDEX idx_assets_is_active ON assets(is_active);

-- Insert sample data for testing
-- Sample Customers
INSERT INTO customers (id, nik, full_name, legal_name, birth_place, birth_date, salary, ktp_photo, selfie_photo, password_hash, email, phone_number, is_active, created_at, updated_at)
VALUES 
    ('550e8400-e29b-41d4-a716-446655440001', '3201234567890001', 'Budi Santoso', 'Budi Santoso', 'Jakarta', '1990-05-15', 5000000, 'https://example.com/ktp1.jpg', 'https://example.com/selfie1.jpg', '$2a$10$rHgPKJzWZjsV3qzJ5nHJZuN5TZPQxLKJ7YlQXm4vP6gKXXOZxGJRq', 'budi@example.com', '081234567890', TRUE, NOW(), NOW()),
    ('550e8400-e29b-41d4-a716-446655440002', '3201234567890002', 'Annisa Rahma', 'Annisa Rahma', 'Bandung', '1992-08-20', 8000000, 'https://example.com/ktp2.jpg', 'https://example.com/selfie2.jpg', '$2a$10$rHgPKJzWZjsV3qzJ5nHJZuN5TZPQxLKJ7YlQXm4vP6gKXXOZxGJRq', 'annisa@example.com', '081234567891', TRUE, NOW(), NOW())
ON CONFLICT (nik) DO NOTHING;

-- Sample Credit Limits
INSERT INTO credit_limits (id, customer_id, tenor_1_month, tenor_2_month, tenor_3_month, tenor_6_month, available_tenor_1, available_tenor_2, available_tenor_3, available_tenor_6, created_at, updated_at)
VALUES 
    ('660e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 100000, 200000, 500000, 700000, 100000, 200000, 500000, 700000, NOW(), NOW()),
    ('660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440002', 1000000, 1200000, 1500000, 2000000, 1000000, 1200000, 1500000, 2000000, NOW(), NOW())
ON CONFLICT (customer_id) DO NOTHING;

-- Sample Assets
INSERT INTO assets (id, name, category, brand, model, price, description, is_active, created_at, updated_at)
VALUES 
    ('770e8400-e29b-41d4-a716-446655440001', 'Samsung Refrigerator', 'WHITE_GOODS', 'Samsung', 'RT38K5032S8', 4500000, 'Two Door Refrigerator 384L', TRUE, NOW(), NOW()),
    ('770e8400-e29b-41d4-a716-446655440002', 'Honda Beat', 'MOTOR', 'Honda', 'Beat Street 2024', 18000000, 'Matic Scooter 110cc', TRUE, NOW(), NOW()),
    ('770e8400-e29b-41d4-a716-446655440003', 'Toyota Avanza', 'MOBIL', 'Toyota', 'Avanza 1.3 G MT', 230000000, 'MPV 7 Seater', TRUE, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for updated_at
CREATE TRIGGER update_customers_updated_at BEFORE UPDATE ON customers
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_credit_limits_updated_at BEFORE UPDATE ON credit_limits
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_transactions_updated_at BEFORE UPDATE ON transactions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_assets_updated_at BEFORE UPDATE ON assets
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE customers IS 'Customer personal information and authentication data';
COMMENT ON TABLE credit_limits IS 'Customer credit limits per tenor with available balance tracking';
COMMENT ON TABLE transactions IS 'All customer financing transactions';
COMMENT ON TABLE assets IS 'Product catalog for financing';

COMMENT ON COLUMN customers.nik IS 'Indonesian National ID (NIK - 16 digits)';
COMMENT ON COLUMN credit_limits.available_tenor_1 IS 'Available limit for 1 month tenor';
COMMENT ON COLUMN credit_limits.available_tenor_2 IS 'Available limit for 2 month tenor';
COMMENT ON COLUMN credit_limits.available_tenor_3 IS 'Available limit for 3 month tenor';
COMMENT ON COLUMN credit_limits.available_tenor_6 IS 'Available limit for 6 month tenor';
COMMENT ON COLUMN transactions.otr IS 'On The Road price';
COMMENT ON COLUMN transactions.contract_number IS 'Unique contract number (TRX-YYYYMMDD-XXXXX)';