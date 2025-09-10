-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tour.bookings_invoice
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id              uuid              NOT NULL,
    invoice_no              varchar           NOT NULL,
    sub_total               numeric(10, 2)    NOT NULL,
    tax_total               numeric(10, 2)    NOT NULL,
    discount_total          numeric(10, 2)    NOT NULL,
    grand_total             numeric(10, 2)    NOT NULL,
    currency                varchar           NOT NULL,
    status                  varchar           NOT NULL,
    updated_at              timestamp         NOT NULL DEFAULT current_timestamp,
    created_at              timestamp         NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.bookings_invoice_item
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id              uuid              NOT NULL,
    booking_id              uuid              NOT NULL,
    booking_tourist_id      uuid              NOT NULL,
    amount                  numeric(10, 2)    NOT NULL,
    currency                varchar           NOT NULL,
    status                  varchar           NOT NULL,
    updated_at              timestamp         NOT NULL DEFAULT current_timestamp,
    created_at              timestamp         NOT NULL DEFAULT current_timestamp
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tour.bookings_invoice;

DROP TABLE IF EXISTS tour.bookings_invoice_item;
-- +goose StatementEnd
