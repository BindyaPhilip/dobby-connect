-- +goose Up
-- +goose StatementBegin
ALTER TABLE compliance_breach_details DROP COLUMN breach_type;
DROP TYPE breach_type_enum;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
