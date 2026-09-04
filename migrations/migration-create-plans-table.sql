-- Migration: Create plans table for budget planning

CREATE TABLE IF NOT EXISTS plans (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    month DATE NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense')),
    category VARCHAR(255) NOT NULL,
    planned_amount DECIMAL(12, 2) NOT NULL,
    actual_amount DECIMAL(12, 2) NOT NULL DEFAULT 0,
    comments TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for common queries
CREATE INDEX idx_plans_user_id ON plans(user_id);
CREATE INDEX idx_plans_month ON plans(month);
CREATE INDEX idx_plans_type ON plans(type);
CREATE INDEX idx_plans_category ON plans(category);
CREATE INDEX idx_plans_user_month ON plans(user_id, month);

-- Create trigger to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_plans_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER plans_timestamp_trigger
BEFORE UPDATE ON plans
FOR EACH ROW
EXECUTE FUNCTION update_plans_timestamp();