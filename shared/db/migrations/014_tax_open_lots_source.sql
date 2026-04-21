-- Tax service: track lot source (exchange/wallet/account).

ALTER TABLE IF EXISTS tax_open_lots
    ADD COLUMN IF NOT EXISTS lot_source TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_tax_open_lots_user_asset_source_time
    ON tax_open_lots(user_id, asset, lot_source, buy_occurred_at);

