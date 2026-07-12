-- +goose Up
CREATE TABLE IF NOT EXISTS wallets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    asset_symbol TEXT NOT NULL,
    balance NUMERIC(36, 18) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_wallets_user_id ON wallets(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_wallets_user_id_asset_symbol ON wallets(user_id, asset_symbol);
-- +goose Down
DROP TABLE IF EXISTS wallets;
