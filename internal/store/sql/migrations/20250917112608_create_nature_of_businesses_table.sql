-- +goose Up
-- +goose StatementBegin
CREATE TABLE nature_of_businesses
(
    id                UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    classification_id UUID                                   NOT NULL REFERENCES classifications (id),
    name              VARCHAR(100)                           NOT NULL,
    status            VARCHAR(16)                            NOT NULL DEFAULT 'ACTIVE',
    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

CREATE INDEX idx_nature_of_businesses_status ON nature_of_businesses (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS nature_of_businesses;
-- +goose StatementEnd
