-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tour.bookings_otp
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id              uuid           NOT NULL,
    otp                     int            NOT NULL,
    email                   varchar        NOT NULL,
    token                   varchar        NOT NULL,
    expires_at              timestamp      NOT NULL,
    created_at              timestamp      NOT NULL DEFAULT current_timestamp
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tour.bookings_otp;
-- +goose StatementEnd
