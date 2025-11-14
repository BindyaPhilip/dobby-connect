-- +goose Up
-- +goose StatementBegin
ALTER TABLE breach_potential_harms
ADD COLUMN submitted_by_first_name TEXT NOT NULL,
ADD COLUMN submitted_by_last_name TEXT NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE breach_potential_harms
DROP COLUMN submitted_by_first_name,
DROP COLUMN submitted_by_last_name;
-- +goose StatementEnd
