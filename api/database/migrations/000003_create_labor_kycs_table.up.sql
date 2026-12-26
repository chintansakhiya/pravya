-- +migrate Up
-- Kept apart from labors so that normal labor queries never load Aadhaar data.
CREATE TABLE IF NOT EXISTS labor_kycs (
    id CHAR (20) PRIMARY KEY,
    labor_id CHAR (20) NOT NULL,
    aadhaar_name VARCHAR (100) NOT NULL,
    aadhaar_number VARCHAR (12) NOT NULL,
    aadhaar_file_path VARCHAR (255),
    created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_labor_kycs_labor UNIQUE (labor_id),
    CONSTRAINT uq_labor_kycs_aadhaar_number UNIQUE (aadhaar_number),
    CONSTRAINT fk_labor_kycs_labor FOREIGN KEY (labor_id) REFERENCES labors (id),
    CONSTRAINT chk_labor_kycs_aadhaar_number CHECK (LENGTH(aadhaar_number) = 12)
);
