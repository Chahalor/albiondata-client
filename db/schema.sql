-- Schema for persisting Albion Data client ingest payloads locally.

CREATE TABLE IF NOT EXISTS cities (
    id          INTEGER PRIMARY KEY,
    name        TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS items (
    type_id        TEXT PRIMARY KEY,
    albion_id      INTEGER UNIQUE,
    group_type_id  TEXT,
    last_seen_at   TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS market_orders (
    order_id          BIGINT PRIMARY KEY,
    item_type_id      TEXT    NOT NULL REFERENCES items(type_id),
    location_id       INTEGER NOT NULL REFERENCES cities(id),
    quality_level     SMALLINT NOT NULL,
    enchantment_level SMALLINT NOT NULL,
    unit_price_silver BIGINT   NOT NULL,
    amount_remaining  INTEGER  NOT NULL,
    auction_type      TEXT     NOT NULL CHECK (auction_type IN ('offer', 'request')),
    expires_at        TIMESTAMPTZ,
    captured_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_market_orders_item_location
    ON market_orders (item_type_id, location_id);

CREATE INDEX IF NOT EXISTS idx_market_orders_expiration
    ON market_orders (expires_at);

CREATE TABLE IF NOT EXISTS market_history_batches (
    batch_id        BIGSERIAL PRIMARY KEY,
    albion_id       INTEGER,
    item_type_id    TEXT REFERENCES items(type_id),
    location_id     INTEGER NOT NULL REFERENCES cities(id),
    quality_level   SMALLINT NOT NULL,
    timescale       SMALLINT NOT NULL CHECK (timescale BETWEEN 0 AND 2),
    captured_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (albion_id, item_type_id, location_id, quality_level, timescale, captured_at)
);

CREATE INDEX IF NOT EXISTS idx_market_history_batches_lookup
    ON market_history_batches (item_type_id, location_id, quality_level, timescale);

CREATE TABLE IF NOT EXISTS market_history_points (
    point_id      BIGSERIAL PRIMARY KEY,
    batch_id      BIGINT NOT NULL REFERENCES market_history_batches(batch_id) ON DELETE CASCADE,
    item_amount   BIGINT NOT NULL,
    silver_amount BIGINT NOT NULL,
    -- Raw timestamp value from the ingest payload (ticks since 0001-01-01 UTC).
    tick_timestamp BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_market_history_points_batch
    ON market_history_points (batch_id);

CREATE TABLE IF NOT EXISTS market_notifications (
    mail_id           BIGINT PRIMARY KEY,
    notification_type TEXT    NOT NULL CHECK (notification_type IN ('SalesNotification', 'ExpiryNotification')),
    item_type_id      TEXT REFERENCES items(type_id),
    location_id       INTEGER REFERENCES cities(id),
    amount            INTEGER NOT NULL,
    unit_price_silver BIGINT,
    total_after_taxes NUMERIC(20, 2),
    sold_amount       INTEGER,
    expires_at        TIMESTAMPTZ,
    captured_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_market_notifications_item
    ON market_notifications (item_type_id, location_id);
