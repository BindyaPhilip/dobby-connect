-- +goose Up
-- +goose StatementBegin
DROP TABLE IF EXISTS tracking_numbers;
-- 1. Create sequence for tracking number counter
CREATE SEQUENCE IF NOT EXISTS license_tracking_seq;

-- 2. Store the last reset month
CREATE TABLE IF NOT EXISTS license_tracking_meta (
                                                          id INT PRIMARY KEY DEFAULT 1,
                                                          last_reset_month TEXT NOT NULL
);

-- Initialize metadata with current month if not exists
INSERT INTO license_tracking_meta (id, last_reset_month)
VALUES (1, TO_CHAR(NOW(), 'YYMM'))
ON CONFLICT (id) DO NOTHING;

-- 3. Function to auto-reset monthly and generate tracking numbers
CREATE OR REPLACE FUNCTION generate_license_number()
    RETURNS TEXT AS $$
DECLARE
    seq_num INT;
    year_month TEXT;
    last_month TEXT;
BEGIN
    year_month := TO_CHAR(NOW(), 'YYMM');

    -- Get the last reset month
    SELECT last_reset_month INTO last_month
    FROM license_tracking_meta
    WHERE id = 1;

    -- Reset sequence if a new month has started
    IF last_month IS DISTINCT FROM year_month THEN
        PERFORM setval('license_tracking_seq', 1, false);
        UPDATE license_tracking_meta
        SET last_reset_month = year_month
        WHERE id = 1;
    END IF;

    -- Increment sequence
    seq_num := nextval('license_tracking_seq');

    -- Return in format PREFIXYYMM-001
    RETURN 'PDPO-' || year_month || '-' || LPAD(seq_num::TEXT, 3, '0');
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS generate_license_number(prefix TEXT);
DROP TABLE IF EXISTS license_tracking_meta;
DROP SEQUENCE IF EXISTS license_tracking_seq;
-- +goose StatementEnd