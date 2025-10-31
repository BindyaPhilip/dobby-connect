-- +goose Up
-- +goose StatementBegin
-- Add temporary JSONB column
ALTER TABLE registrations ADD COLUMN category_temp JSONB;

-- Convert string arrays to JSONB arrays
-- Assuming your varchar data looks like: "tech,programming,database" or '["tech","programming"]'
UPDATE registrations
SET category_temp =
        CASE
            WHEN category IS NULL OR category = '' OR category = '[]' THEN '[]'::jsonb
            WHEN category LIKE '["%' THEN category::jsonb  -- Already JSON format
            ELSE to_jsonb(string_to_array(category, ','))  -- Convert comma-separated to JSON array
            END;

-- Drop old column and rename
ALTER TABLE registrations DROP COLUMN category;
ALTER TABLE registrations RENAME COLUMN category_temp TO category;

-- Set constraints
ALTER TABLE registrations
    ALTER COLUMN category SET NOT NULL,
    ALTER COLUMN category SET DEFAULT '[]'::jsonb;  -- Default to empty array instead of object
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Convert back to varchar (will store as JSON string)
ALTER TABLE registrations
    ADD COLUMN category_temp varchar(50);

UPDATE registrations
SET category_temp = category::text;

ALTER TABLE registrations DROP COLUMN category;
ALTER TABLE registrations RENAME COLUMN category_temp TO category;
-- +goose StatementEnd


-- +goose Up
-- +goose StatementBegin
-- Add temporary JSONB column
ALTER TABLE registry ADD COLUMN category_temp jsonb;

-- Convert string arrays to JSONB arrays
-- Assuming your varchar data looks like: "tech,programming,database" or '["tech","programming"]'
UPDATE registry
SET category_temp =
        CASE
            WHEN category IS NULL OR category = '' OR category = '[]' THEN '[]'::jsonb
            WHEN category LIKE '["%' THEN category::jsonb  -- Already JSON format
            ELSE to_jsonb(string_to_array(category, ','))  -- Convert comma-separated to JSON array
            END;

-- Drop old column and rename
ALTER TABLE registry DROP COLUMN category;
ALTER TABLE registry RENAME COLUMN category_temp TO category;

-- Set constraints
ALTER TABLE registry
    ALTER COLUMN category SET NOT NULL,
    ALTER COLUMN category SET DEFAULT '[]'::jsonb;  -- Default to empty array instead of object
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Convert back to varchar (will store as JSON string)
ALTER TABLE registry
    ADD COLUMN category_temp varchar(50);

UPDATE registry
SET category_temp = category::text;

ALTER TABLE registry DROP COLUMN category;
ALTER TABLE registry RENAME COLUMN category_temp TO category;
-- +goose StatementEnd