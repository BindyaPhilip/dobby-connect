-- +goose Up
-- +goose StatementBegin
CREATE TABLE application_pricing (
                                     id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                     application_type application_type UNIQUE NOT NULL,
                                     price            NUMERIC(12, 2)       NOT NULL CHECK (price >= 0),
                                     created_at       TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
                                     updated_at       TIMESTAMPTZ          NOT NULL DEFAULT NOW()
);

INSERT INTO application_pricing (application_type, price)
VALUES
    ('REGISTRATION',           100000.00),
    ('RENEWAL',                100000.00),
    ('CHANGE_OF_PARTICULARS',  100000.00),
    ('DOCUMENT_CERTIFICATION',  25000.00)
ON CONFLICT (application_type) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS application_pricing;
-- +goose StatementEnd