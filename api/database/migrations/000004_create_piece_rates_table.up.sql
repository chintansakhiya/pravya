-- +migrate Up
CREATE TABLE IF NOT EXISTS piece_rates (
    id CHAR (20) PRIMARY KEY,
    stage VARCHAR (100) NOT NULL,
    name VARCHAR (100) NOT NULL,
    quality_grade VARCHAR (50) NOT NULL DEFAULT '',
    rate_unit VARCHAR (20) NOT NULL,
    rate_payable_paise BIGINT NOT NULL,
    created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_piece_rates UNIQUE (stage, name, quality_grade, rate_unit),
    CONSTRAINT chk_piece_rates_rate_payable CHECK (rate_payable_paise > 0)
);
