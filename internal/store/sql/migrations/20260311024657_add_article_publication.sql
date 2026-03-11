-- +goose Up
-- +goose StatementBegin
ALTER TABLE news_articles
    ADD COLUMN is_published BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN published_at TIMESTAMPTZ;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE news_articles DROP COLUMN published_at;
ALTER TABLE news_articles DROP COLUMN is_published;
-- +goose StatementEnd
