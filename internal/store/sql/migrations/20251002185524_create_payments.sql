-- +goose Up
-- +goose StatementBegin
CREATE TABLE payments
(
    id                 UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    application_id     UUID                                   NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    tracking_number VARCHAR(100) NOT NULL,
    msisdn             VARCHAR(20)                            NOT NULL,
    prn                VARCHAR(20)                            NOT NULL,
    amount             NUMERIC                                NOT NULL,
    payment_method     VARCHAR(50)                            NOT NULL,
    reason             TEXT,
    transaction_id     VARCHAR(50)                            NOT NULL,
    mno_transaction_id VARCHAR(50)                            NULL,
    status             VARCHAR(20)                            NOT NULL,
    created_at         TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at         TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE payments;
-- +goose StatementEnd
