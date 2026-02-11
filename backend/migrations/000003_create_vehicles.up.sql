-- Create vehicles table
CREATE TABLE IF NOT EXISTS vehicles (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    dealer_id       UUID NOT NULL REFERENCES dealers(id) ON DELETE RESTRICT,
    plate_number    VARCHAR(20) NOT NULL UNIQUE,
    brand           VARCHAR(100) NOT NULL,
    model           VARCHAR(100) NOT NULL,
    year            INT NOT NULL,
    color           VARCHAR(50),
    vin             VARCHAR(50) UNIQUE,
    last_odometer   INT NOT NULL DEFAULT 0,
    health_status   VARCHAR(20) NOT NULL DEFAULT 'healthy',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_vehicles_dealer_id ON vehicles(dealer_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_vehicles_plate ON vehicles(plate_number) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_vehicles_health_status ON vehicles(health_status) WHERE deleted_at IS NULL;
