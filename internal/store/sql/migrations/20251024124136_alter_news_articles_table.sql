-- +goose Up
-- +goose StatementBegin
ALTER TABLE news_articles DROP COLUMN author_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE news_articles ADD COLUMN author_id UUID NOT NULL;
-- +goose StatementEnd
