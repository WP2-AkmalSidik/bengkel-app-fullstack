-- Create service_records table
CREATE TABLE IF NOT EXISTS service_records (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id      UUID NOT NULL REFERENCES vehicles(id) ON DELETE RESTRICT,
    mechanic_id     UUID NOT NULL REFERENCES mechanics(id) ON DELETE RESTRICT,
    dealer_id       UUID NOT NULL REFERENCES dealers(id) ON DELETE RESTRICT,
    odometer        INT NOT NULL,
    service_type    VARCHAR(50) NOT NULL,
    description     TEXT,
    parts_used      JSONB,
    cost            DECIMAL(15,2) NOT NULL DEFAULT 0,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    service_date    DATE NOT NULL,
    completed_at    TIMESTAMPTZ,
    notes           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

-- Constraints
ALTER TABLE service_records ADD CONSTRAINT chk_odometer_positive CHECK (odometer >= 0);
ALTER TABLE service_records ADD CONSTRAINT chk_cost_positive CHECK (cost >= 0);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_service_records_vehicle_id ON service_records(vehicle_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_service_records_mechanic_id ON service_records(mechanic_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_service_records_dealer_id ON service_records(dealer_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_service_records_service_date ON service_records(service_date) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_service_records_status ON service_records(status) WHERE deleted_at IS NULL;
