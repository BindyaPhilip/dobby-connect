-- +goose Up
-- +goose StatementBegin
TRUNCATE TABLE remedial_action_plan CASCADE;
ALTER TABLE remedial_action_plan ADD COLUMN registry_id UUID references registry(id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE remedial_action_plan DROP COLUMN registry_id;
-- +goose StatementEnd
