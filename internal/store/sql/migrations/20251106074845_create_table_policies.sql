-- +goose Up
-- +goose StatementBegin
CREATE TABLE registry_policies
(
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    registry_id UUID                                   NOT NULL,
    title       VARCHAR(200)                           NOT NULL,
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE registry_policies;
-- +goose StatementEnd
