-- +goose Up
-- +goose StatementBegin
-- Direct conversion (will fail if existing data isn't valid JSON)
ALTER TABLE registrations
    ALTER COLUMN category TYPE jsonb
        USING category::jsonb;

ALTER TABLE registry
    ALTER COLUMN category TYPE jsonb
        USING category::jsonb;

-- Set constraints
ALTER TABLE registrations
    ALTER COLUMN category SET NOT NULL,
    ALTER COLUMN category SET DEFAULT '{}'::jsonb;

ALTER TABLE registry
    ALTER COLUMN category SET NOT NULL,
    ALTER COLUMN category SET DEFAULT '{}'::jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Convert back to varchar
ALTER TABLE registrations
    ALTER COLUMN category TYPE varchar(50)
        USING category::text;

ALTER TABLE registry
    ALTER COLUMN category TYPE varchar(50)
        USING category::text;
-- +goose StatementEnd