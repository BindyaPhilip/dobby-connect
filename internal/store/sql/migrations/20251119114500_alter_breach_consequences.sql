-- +goose Up
-- +goose StatementBegin
ALTER TABLE breach_consequences
    ALTER COLUMN scale_id DROP NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE breach_consequences
    ALTER COLUMN scale_id SET NOT NULL;
-- +goose StatementEnd
