-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tour.bookings_refund
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    reference               varchar           NOT NULL,
    booking_id              uuid              NOT NULL,
    tourist_id              uuid              NOT NULL,
    invoice_id              uuid              NOT NULL,
    transaction_id          uuid              NOT NULL,
    prn                     varchar           NOT NULL,
    amount                  numeric(10, 2)    NOT NULL,
    currency_id             uuid              NOT NULL,
    reason                  varchar           NOT NULL,
    remarks                 varchar           NOT NULL,
    status                  varchar           NOT NULL DEFAULT 'PENDING_MANAGER_APPROVAL',
    approved_by             uuid              NULL,
    approved_at             timestamp         NULL,
    rejected_at             timestamp         NULL,
    updated_at              timestamp         NOT NULL DEFAULT current_timestamp,
    created_at              timestamp         NOT NULL DEFAULT current_timestamp
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tour.bookings_refund;
-- +goose StatementEnd
