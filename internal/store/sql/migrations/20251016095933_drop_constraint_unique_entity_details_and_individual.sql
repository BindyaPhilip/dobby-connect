-- +goose Up
-- +goose StatementBegin
ALTER TABLE entity_basic_details DROP CONSTRAINT IF EXISTS entity_basic_details_registration_number_key;
ALTER TABLE individual_basic_details DROP CONSTRAINT IF EXISTS individual_basic_details_id_number_key;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE entity_basic_details ADD CONSTRAINT entity_basic_details_registration_number_key UNIQUE (registration_number);
ALTER TABLE individual_basic_details ADD CONSTRAINT individual_basic_details_id_number_key UNIQUE (id_number);
-- +goose StatementEnd