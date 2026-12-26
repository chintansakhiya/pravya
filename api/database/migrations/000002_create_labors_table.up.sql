-- +migrate Up
-- Money is stored in paise (850 = Rs 8.50) in every table.
-- Unpaid salary, advance balance and total are calculated from work_entries,
-- advances and wage_payouts, so they are not columns here.
CREATE TABLE IF NOT EXISTS labors (
    id CHAR (20) PRIMARY KEY,
    name VARCHAR (100) NOT NULL,
    phone VARCHAR (15),
    daily_rate_paise BIGINT NOT NULL DEFAULT 0,
    created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_labors_daily_rate CHECK (daily_rate_paise >= 0)
);
