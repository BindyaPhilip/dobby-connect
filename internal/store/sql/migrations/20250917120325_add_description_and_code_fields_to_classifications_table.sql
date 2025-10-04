-- +goose Up
-- +goose StatementBegin
ALTER TABLE classifications
    RENAME COLUMN name TO description;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE classifications
    ALTER COLUMN description TYPE VARCHAR(500);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE classifications
    ADD COLUMN code VARCHAR(16) UNIQUE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE classifications
    DROP COLUMN code;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE classifications
    ALTER COLUMN description TYPE VARCHAR(100);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE classifications
    RENAME COLUMN description TO name;
-- +goose StatementEnd