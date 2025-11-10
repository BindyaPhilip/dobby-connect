-- +goose Up
-- +goose StatementBegin
-- migrations/002_convert_report_year_to_varchar.sql
ALTER TABLE complaince
    ALTER COLUMN report_year TYPE VARCHAR(10);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince
    ALTER COLUMN report_year TYPE BIGINT;
-- +goose StatementEnd
