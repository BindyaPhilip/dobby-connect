-- +goose Up
-- +goose StatementBegin
ALTER TABLE news_articles ADD column author_name VARCHAR(200);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE news_articles DROP column author_name;
-- +goose StatementEnd
