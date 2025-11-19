-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaince_breach_details ADD COLUMN breach_type_id UUID REFERENCES breach_types(id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince_breach_details DROP COLUMN breach_type_id;
-- +goose StatementEnd
