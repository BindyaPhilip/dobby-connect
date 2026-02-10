-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS media_collections
(
    id         UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL,
    caption    TEXT NOT NULL,
    feature_image TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS media_files
(
    id            UUID PRIMARY KEY     DEFAULT gen_random_uuid(),

    collection_id UUID        NOT NULL
        REFERENCES media_collections (id)
            ON DELETE CASCADE,
    file_name TEXT NOT NULL,
    position      INT                  DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS media_files;
DROP TABLE IF EXISTS media_collections;

-- +goose StatementEnd