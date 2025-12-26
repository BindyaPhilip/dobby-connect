-- +goose Up
-- +goose StatementBegin
CREATE TABLE classifications
(
    id         UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    description       VARCHAR(255)                           NOT NULL,
    code       VARCHAR(3)                           NOT NULL,
    status     VARCHAR(16)                            NOT NULL DEFAULT 'ACTIVE',
    parent_id  UUID                                   NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT fk_parent
        FOREIGN KEY (parent_id) REFERENCES classifications (id)
            ON DELETE SET NULL
);

INSERT INTO classifications(description, code, parent_id) VALUES ('Root', 'RT', null);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_classifications_status ON classifications (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS classifications;
-- +goose StatementEnd