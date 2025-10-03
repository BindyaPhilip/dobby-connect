-- +goose Up
-- +goose StatementBegin
CREATE TABLE data_disclosure_person_body
(
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name        VARCHAR(255)                           NOT NULL,
    status      VARCHAR(16)                            NOT NULL DEFAULT 'ACTIVE',
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_data_disclosure_person_body_status ON data_disclosure_person_body (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS data_disclosure_person_body;
-- +goose StatementEnd
