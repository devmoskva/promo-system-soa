CREATE TABLE IF NOT EXISTS user_stats (
    user_id        UUID PRIMARY KEY,
    promo_count    INT NOT NULL DEFAULT 0,
    registered_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS promo_stats (
    promo_id   UUID PRIMARY KEY,
    owner_id   UUID NOT NULL,
    views      INT NOT NULL DEFAULT 0,
    uses       INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_promo_stats_owner ON promo_stats (owner_id);
