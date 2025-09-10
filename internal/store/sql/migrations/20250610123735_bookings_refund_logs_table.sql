-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tour.bookings_refund_logs
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    refund_id               uuid              NOT NULL,
    remarks                 varchar           NOT NULL,
    status                  varchar           NOT NULL,
    action_by               uuid              NULL,
    created_at              timestamp         NOT NULL DEFAULT current_timestamp
);

ALTER TABLE tour.bookings_refund_logs ADD CONSTRAINT fk_booking_refund_ FOREIGN KEY (refund_id) REFERENCES tour.bookings_refund (id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tour.bookings_refund_logs;

-- +goose StatementEnd
