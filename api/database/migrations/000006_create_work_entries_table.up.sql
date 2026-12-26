-- +migrate Up
-- One row per piece of daily work.
-- Payment status: unpaid while wage_payout_id is NULL, paid once it is set.
-- Rate details are copied from piece_rates when the entry is saved, so changing
-- or deleting a rate never alters old work.
-- time_in and time_out are 'HH:MM' text, which reads the same on every database.
CREATE TABLE IF NOT EXISTS work_entries (
    id CHAR (20) PRIMARY KEY,
    labor_id CHAR (20) NOT NULL,
    work_date DATE NOT NULL,
    time_in VARCHAR (5),
    time_out VARCHAR (5),
    stage VARCHAR (100) NOT NULL,
    work_status VARCHAR (20) NOT NULL DEFAULT 'pending',
    pay_type VARCHAR (10) NOT NULL,
    days DECIMAL (2, 1),
    piece_rate_id CHAR (20),
    piece_name VARCHAR (100),
    quality_grade VARCHAR (50),
    rate_unit VARCHAR (20),
    quantity DECIMAL (12, 3),
    rate_paise BIGINT NOT NULL,
    amount_paise BIGINT NOT NULL,
    wage_payout_id CHAR (20),
    created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_work_entries_labor FOREIGN KEY (labor_id) REFERENCES labors (id),
    CONSTRAINT fk_work_entries_piece_rate FOREIGN KEY (piece_rate_id) REFERENCES piece_rates (id) ON DELETE SET NULL,
    CONSTRAINT fk_work_entries_wage_payout FOREIGN KEY (wage_payout_id) REFERENCES wage_payouts (id),
    CONSTRAINT chk_work_entries_time CHECK (time_in LIKE '__:__' AND time_out LIKE '__:__'),
    CONSTRAINT chk_work_entries_status CHECK (work_status IN ('pending', 'in_progress', 'done')),
    CONSTRAINT chk_work_entries_amounts CHECK (rate_paise >= 0 AND amount_paise >= 0),
    CONSTRAINT chk_work_entries_pay_type CHECK (
        (pay_type = 'daily' AND days IS NOT NULL AND days IN (0.5, 1) AND quantity IS NULL)
        OR (pay_type = 'piece' AND days IS NULL AND quantity IS NOT NULL AND quantity > 0
            AND piece_name IS NOT NULL AND rate_unit IS NOT NULL)
    ),
    CONSTRAINT chk_work_entries_paid_when_done CHECK (wage_payout_id IS NULL OR work_status = 'done')
);

CREATE INDEX idx_work_entries_labor_date ON work_entries (labor_id, work_date);
CREATE INDEX idx_work_entries_date ON work_entries (work_date);
CREATE INDEX idx_work_entries_payout ON work_entries (wage_payout_id);
