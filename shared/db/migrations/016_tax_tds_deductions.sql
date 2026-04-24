-- Store actual deducted TDS per sell reference id for reconciliation.

CREATE TABLE IF NOT EXISTS tax_tds_deductions (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    sell_entry_id TEXT NOT NULL,
    tds_paise BIGINT NOT NULL,
    deducted_at TIMESTAMPTZ,
    source TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, sell_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_tax_tds_deductions_user_sell
    ON tax_tds_deductions(user_id, sell_entry_id);

