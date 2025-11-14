-- +goose Up
-- +goose StatementBegin
ALTER TABLE compliance_declaration
    ALTER COLUMN date_submitted TYPE DATE USING date_submitted::DATE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
