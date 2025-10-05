-- +goose Up
-- +goose StatementBegin
CREATE TYPE registration_type AS ENUM (
    'ENTITY',
    'INDIVIDUAL'
    );

ALTER TABLE registrations ADD COLUMN type registration_type NOT NULL default 'ENTITY'::registration_type;
ALTER TABLE registry ADD COLUMN type registration_type NOT NULL default 'ENTITY'::registration_type;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE registrations DROP COLUMN IF EXISTS type;
ALTER TABLE registry DROP COLUMN IF EXISTS type;
-- +goose StatementEnd