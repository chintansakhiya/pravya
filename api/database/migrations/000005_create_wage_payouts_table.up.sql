-- +migrate Up
-- One row per payment made to a labor. Amounts are the figures as paid.
-- daily_pay_paise is the total for all days in the period, not the per-day rate.
CREATE TABLE IF NOT EXISTS wage_payouts (
    id CHAR (20) PRIMARY KEY,
    labor_id CHAR (20) NOT NULL,
    period_from DATE NOT NULL,
    period_to DATE NOT NULL,
    total_days DECIMAL (6, 1) NOT NULL DEFAULT 0,
    daily_pay_paise BIGINT NOT NULL DEFAULT 0,
    piece_pay_paise BIGINT NOT NULL DEFAULT 0,
    gross_paise BIGINT NOT NULL,
    advance_deducted_paise BIGINT NOT NULL DEFAULT 0,
    net_paise BIGINT NOT NULL,
    paid_on DATE NOT NULL,
    created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_wage_payouts_labor FOREIGN KEY (labor_id) REFERENCES labors (id),
    CONSTRAINT chk_wage_payouts_period CHECK (period_from <= period_to),
    CONSTRAINT chk_wage_payouts_parts CHECK (total_days >= 0 AND daily_pay_paise >= 0 AND piece_pay_paise >= 0),
    CONSTRAINT chk_wage_payouts_gross CHECK (gross_paise = daily_pay_paise + piece_pay_paise),
    CONSTRAINT chk_wage_payouts_advance CHECK (advance_deducted_paise >= 0 AND advance_deducted_paise <= gross_paise),
    CONSTRAINT chk_wage_payouts_net CHECK (net_paise = gross_paise - advance_deducted_paise)
);

CREATE INDEX idx_wage_payouts_labor_paid_on ON wage_payouts (labor_id, paid_on);
