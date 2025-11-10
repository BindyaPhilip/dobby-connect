-- +goose Up
-- +goose StatementBegin
ALTER TABLE individual_basic_details
    ALTER COLUMN id_type SET NOT NULL,
    ALTER COLUMN first_name SET NOT NULL,
    ALTER COLUMN last_name SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE individual_basic_details
    ALTER COLUMN id_type DROP NOT NULL,
    ALTER COLUMN first_name DROP NOT NULL,
    ALTER COLUMN last_name DROP NOT NULL;
-- +goose StatementEnd