-- Migration: Create salaries table
-- This migration creates the salaries table for storing monthly employee salary records

CREATE TABLE IF NOT EXISTS salaries (
  id SERIAL PRIMARY KEY,
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
  month DATE NOT NULL,
  base_salary DECIMAL(15,2) DEFAULT 0,
  client_payments DECIMAL(15,2) DEFAULT 0,
  bonus DECIMAL(15,2) DEFAULT 0,
  deductions DECIMAL(15,2) DEFAULT 0,
  total_salary DECIMAL(15,2) DEFAULT 0,
  status VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'paid')),
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (user_id, employee_id, month)
);

-- Create indexes for better query performance
CREATE INDEX idx_salaries_user_id ON salaries(user_id);
CREATE INDEX idx_salaries_employee_id ON salaries(employee_id);
CREATE INDEX idx_salaries_month ON salaries(month);
CREATE INDEX idx_salaries_status ON salaries(status);

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_salaries_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = CURRENT_TIMESTAMP;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_salaries_updated_at ON salaries;
CREATE TRIGGER trigger_salaries_updated_at
BEFORE UPDATE ON salaries
FOR EACH ROW
EXECUTE FUNCTION update_salaries_updated_at();
