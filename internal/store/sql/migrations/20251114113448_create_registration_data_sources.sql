-- +goose Up
-- +goose StatementBegin
ALTER TABLE registrations ADD COLUMN data_sources jsonb;
ALTER TABLE registrations ADD COLUMN other_description VARCHAR(200);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE registrations DROP COLUMN data_sources;
ALTER TABLE registrations DROP COLUMN other_description;
-- +goose StatementEnd
