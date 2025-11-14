-- +goose Up
-- +goose StatementBegin
CREATE TABLE breach_attachments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    breach_id    UUID NOT NULL REFERENCES breaches(id)
         ON DELETE CASCADE ON UPDATE CASCADE,
    key          TEXT NOT NULL,
    file_name    TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),


    CONSTRAINT unique_key_per_breach UNIQUE (breach_id, key)
);

CREATE INDEX idx_breach_attachments_breach_id
    ON breach_attachments (breach_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS breach_attachments;
-- +goose StatementEnd
