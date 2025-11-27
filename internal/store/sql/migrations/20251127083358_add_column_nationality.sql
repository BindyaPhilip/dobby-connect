-- +goose Up
-- +goose StatementBegin
ALTER TABLE registrations ADD COLUMN nationality_id UUID references admin_units(id);
ALTER TABLE registry ADD COLUMN nationality_id UUID references admin_units(id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE registry DROP COLUMN nationality_id;
ALTER TABLE registrations DROP COLUMN nationality_id;
-- +goose StatementEnd
