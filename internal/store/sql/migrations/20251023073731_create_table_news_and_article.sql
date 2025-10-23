-- +goose Up
-- +goose StatementBegin

CREATE TABLE news_categories
(
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(200)                   NOT NULL,
    created_at timestamptz      DEFAULT now() NOT NULL,
    updated_at timestamptz      DEFAULT now() NOT NULL
);

CREATE TABLE news_articles
(
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id       UUID                           NOT NULL,
    author_id         UUID                           NOT NULL,
    featured_image    VARCHAR(200) NOT NULL,
    title             VARCHAR(200)                   NOT NULL,
    short_description TEXT                           NOT NULL,
    body              TEXT                           NOT NULL,

    created_at        timestamptz      DEFAULT now() NOT NULL,
    updated_at        timestamptz      DEFAULT now() NOT NULL,
    CONSTRAINT fk_news_articles_category
        FOREIGN KEY (category_id)
            REFERENCES news_categories (id)
            ON DELETE CASCADE
);

-- Create indexes for better performance
CREATE INDEX idx_news_articles_category_id
    ON news_articles (category_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE news_articles;
DROP TABLE news_categories;
-- +goose StatementEnd