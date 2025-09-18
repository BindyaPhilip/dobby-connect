-- +goose Up
-- +goose StatementBegin
ALTER TABLE entity_basic_details
    ADD CONSTRAINT entity_basic_details_registration_id_key UNIQUE (registration_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE entity_basic_details
    DROP CONSTRAINT entity_basic_details_registration_id_key;
-- +goose StatementEnd