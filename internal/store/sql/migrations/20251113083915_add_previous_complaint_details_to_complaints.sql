-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaints
    ADD COLUMN previous_tracking_number VARCHAR(100),
ADD COLUMN previous_communication_model VARCHAR(50),
ADD COLUMN previous_contact_first_name VARCHAR(255),
ADD COLUMN previous_contact_last_name VARCHAR(255),
ADD COLUMN previous_contact_email VARCHAR(255),
ADD COLUMN previous_contact_phone VARCHAR(50);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaints
DROP COLUMN previous_tracking_number,
DROP COLUMN previous_communication_model,
DROP COLUMN previous_contact_first_name,
DROP COLUMN previous_contact_last_name,
DROP COLUMN previous_contact_email,
DROP COLUMN previous_contact_phone;
-- +goose StatementEnd
