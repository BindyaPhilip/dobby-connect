-- +goose Up
-- +goose StatementBegin
DROP TYPE breach_type_enum;
ALTER TABLE complaince_breach_details DROP COLUMN breach_type;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
