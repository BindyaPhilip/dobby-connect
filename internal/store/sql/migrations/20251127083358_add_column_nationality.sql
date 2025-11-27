-- +goose Up
-- +goose StatementBegin
ALTER TABLE registrations ADD COLUMN nationality_id UUID NOT NULL references admin_units(id) default gen_random_uuid() ;
ALTER TABLE registry ADD COLUMN nationality_id UUID NOT NULL references admin_units(id) default gen_random_uuid();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE registry DROP COLUMN nationality_id;
ALTER TABLE registrations DROP COLUMN nationality_id;
-- +goose StatementEnd
