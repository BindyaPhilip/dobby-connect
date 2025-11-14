-- +goose Up
-- +goose StatementBegin
CREATE TABLE complaints_attachments (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    complaint_id   UUID NOT NULL REFERENCES complaints(id) ON DELETE CASCADE ON UPDATE CASCADE,
    key            TEXT NOT NULL,
    file_name      TEXT NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- ensure each complaint cannot reuse the same key
    CONSTRAINT unique_key_per_complaint UNIQUE (complaint_id, key)
);

CREATE INDEX idx_complaints_attachments_complaint_id ON complaints_attachments (complaint_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS complaints_attachments;
-- +goose StatementEnd