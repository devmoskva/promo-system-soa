CREATE TABLE IF NOT EXISTS promos (
    id               UUID PRIMARY KEY,
    owner_id         UUID NOT NULL,
    code             TEXT NOT NULL UNIQUE,
    description      TEXT NOT NULL DEFAULT '',
    discount_percent INT  NOT NULL CHECK (discount_percent BETWEEN 0 AND 100),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_promos_owner ON promos (owner_id);
