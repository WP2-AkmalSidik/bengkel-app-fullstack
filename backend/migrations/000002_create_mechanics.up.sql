-- Create mechanics table
CREATE TABLE IF NOT EXISTS mechanics (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    dealer_id       UUID NOT NULL REFERENCES dealers(id) ON DELETE RESTRICT,
    name            VARCHAR(255) NOT NULL,
    phone           VARCHAR(20),
    specialization  VARCHAR(100),
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_mechanics_dealer_id ON mechanics(dealer_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mechanics_name ON mechanics(name) WHERE deleted_at IS NULL;
