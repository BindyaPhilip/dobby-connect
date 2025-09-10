-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tour.bookings_transaction
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id              uuid           NOT NULL,
    reference               varchar    NOT NULL,
    description             varchar    NOT NULL,
    sub_total               numeric(10, 2)    NOT NULL,
    tax_total               numeric(10, 2)    NOT NULL,
    discount_total          numeric(10, 2)    NOT NULL,
    grand_total             numeric(10, 2)    NOT NULL,
    currency                varchar           NOT NULL,
    payment_method          varchar           NOT NULL,
    msisdn                  varchar           NOT NULL,
    status                  varchar           NOT NULL,
    remarks                 varchar           NOT NULL,
    updated_at              timestamp         NOT NULL DEFAULT current_timestamp,
    created_at              timestamp         NOT NULL DEFAULT current_timestamp
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tour.bookings_transaction;
-- +goose StatementEnd
