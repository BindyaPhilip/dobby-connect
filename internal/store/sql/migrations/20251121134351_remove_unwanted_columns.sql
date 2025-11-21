-- +goose Up
-- +goose StatementBegin
ALTER TABLE breaches DROP COLUMN first_name;
ALTER TABLE breaches DROP COLUMN last_name;
ALTER TABLE breaches DROP COLUMN email_address;
ALTER TABLE breaches DROP COLUMN phone_number;
ALTER TABLE breaches DROP COLUMN organization_name;
ALTER TABLE breaches DROP COLUMN organization_email;
ALTER TABLE breaches DROP COLUMN organization_address;
ALTER TABLE breaches DROP COLUMN organization_phone;
ALTER TABLE breaches DROP COLUMN village_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
