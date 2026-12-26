-- +migrate Up
-- Advance balance = advances given - wage_payouts.advance_deducted_paise.
CREATE TABLE IF NOT EXISTS advances (
    id CHAR (20) PRIMARY KEY,
    labor_id CHAR (20) NOT NULL,
    given_on DATE NOT NULL,
    amount_paise BIGINT NOT NULL,
    note VARCHAR (255),
    created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_advances_labor FOREIGN KEY (labor_id) REFERENCES labors (id),
    CONSTRAINT chk_advances_amount CHECK (amount_paise > 0)
);

CREATE INDEX idx_advances_labor_given_on ON advances (labor_id, given_on);
