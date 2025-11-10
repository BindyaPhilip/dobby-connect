-- +goose Up
-- +goose StatementBegin
ALTER TABLE payments ADD COLUMN reason text NULL;
ALTER TABLE payments ADD COLUMN payment_method VARCHAR(50) NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE payments DROP COLUMN reason;
ALTER TABLE payments DROP COLUMN payment_method;
-- +goose StatementEnd
