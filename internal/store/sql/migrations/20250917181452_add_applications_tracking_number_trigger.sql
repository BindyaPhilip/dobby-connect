-- +goose Up
-- +goose StatementBegin

-- 1. Create sequence for tracking number counter
CREATE SEQUENCE IF NOT EXISTS applications_tracking_seq;

-- 2. Store the last reset month
CREATE TABLE IF NOT EXISTS applications_tracking_meta (
                                                          id INT PRIMARY KEY DEFAULT 1,
                                                          last_reset_month TEXT NOT NULL
);

-- Initialize metadata with current month if not exists
INSERT INTO applications_tracking_meta (id, last_reset_month)
VALUES (1, TO_CHAR(NOW(), 'YYMM'))
ON CONFLICT (id) DO NOTHING;

-- 3. Function to auto-reset monthly and generate tracking numbers
CREATE OR REPLACE FUNCTION generate_tracking_number(prefix TEXT)
    RETURNS TEXT AS $$
DECLARE
    seq_num INT;
    year_month TEXT;
    last_month TEXT;
BEGIN
    year_month := TO_CHAR(NOW(), 'YYMM');

    -- Get the last reset month
    SELECT last_reset_month INTO last_month
    FROM applications_tracking_meta
    WHERE id = 1;

    -- Reset sequence if a new month has started
    IF last_month IS DISTINCT FROM year_month THEN
        PERFORM setval('applications_tracking_seq', 1, false);
        UPDATE applications_tracking_meta
        SET last_reset_month = year_month
        WHERE id = 1;
    END IF;

    -- Increment sequence
    seq_num := nextval('applications_tracking_seq');

    -- Return in format PREFIXYYMM-001
    RETURN prefix || year_month || '-' || LPAD(seq_num::TEXT, 3, '0');
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS generate_tracking_number(prefix TEXT);
DROP TABLE IF EXISTS applications_tracking_meta;
DROP SEQUENCE IF EXISTS applications_tracking_seq;
-- +goose StatementEnd