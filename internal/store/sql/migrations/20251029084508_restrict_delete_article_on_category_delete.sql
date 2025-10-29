-- +goose Up
-- +goose StatementBegin
ALTER TABLE news_articles
    DROP CONSTRAINT fk_news_articles_category;

ALTER TABLE news_articles
    ADD CONSTRAINT fk_news_articles_category
        FOREIGN KEY (category_id)
            REFERENCES news_categories (id)
            ON DELETE RESTRICT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE news_articles
    DROP CONSTRAINT fk_news_articles_category;

ALTER TABLE news_articles
    ADD CONSTRAINT fk_news_articles_category
        FOREIGN KEY (category_id)
            REFERENCES news_categories (id)
            ON DELETE CASCADE;
-- +goose StatementEnd
