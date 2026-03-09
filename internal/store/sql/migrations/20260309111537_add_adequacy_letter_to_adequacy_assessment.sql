-- +goose Up
-- +goose StatementBegin
ALTER TABLE adequacy_assessment
    ADD COLUMN letter JSONB,
    ADD COLUMN letter_filename TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE adequacy_assessment
    DROP COLUMN IF EXISTS letter_filename,
    DROP COLUMN IF EXISTS letter;
-- +goose StatementEnd
