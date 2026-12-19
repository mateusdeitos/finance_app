-- +goose Up
-- Account kind. Named account_type (not "type") because transaction queries
-- JOIN accounts and filter on an unqualified transactions.type column.
ALTER TABLE accounts
    ADD COLUMN account_type VARCHAR(20) NOT NULL DEFAULT 'checking';

-- Assets (ativos) held by an investment account. initial_balance and
-- initial_quantity are the position informed when the asset was registered;
-- the current position is derived from them plus the asset's movements.
-- initial_invested is the part of initial_balance that is invested principal
-- (cost) rather than return; the asset's result is position − invested. It
-- starts equal to initial_balance and diverges when transfers made before the
-- registration are linked as contributions.
CREATE TABLE investment_assets (
    id               SERIAL PRIMARY KEY,
    user_id          INT            NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id       INT            NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    name             VARCHAR(100)   NOT NULL,
    asset_type       VARCHAR(30)    NOT NULL,
    broker           VARCHAR(100),
    initial_balance  BIGINT         NOT NULL DEFAULT 0,
    initial_invested BIGINT         NOT NULL DEFAULT 0,
    initial_quantity NUMERIC(24, 8) NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_investment_assets_user_id ON investment_assets(user_id);
CREATE INDEX idx_investment_assets_account_id ON investment_assets(account_id);
CREATE UNIQUE INDEX idx_investment_assets_account_name_ci
    ON investment_assets (account_id, LOWER(name));

-- Links a regular transaction (the one returned by the transaction service on
-- create — for transfers, the source-side leg) to an asset and classifies it.
CREATE TABLE investment_movements (
    id             SERIAL PRIMARY KEY,
    asset_id       INT            NOT NULL REFERENCES investment_assets(id) ON DELETE CASCADE,
    transaction_id INT            NOT NULL UNIQUE REFERENCES transactions(id) ON DELETE CASCADE,
    kind           VARCHAR(20)    NOT NULL,
    quantity       NUMERIC(24, 8),
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_investment_movements_asset_id ON investment_movements(asset_id);

-- +goose Down
DROP TABLE IF EXISTS investment_movements;
DROP TABLE IF EXISTS investment_assets;
ALTER TABLE accounts DROP COLUMN IF EXISTS account_type;
