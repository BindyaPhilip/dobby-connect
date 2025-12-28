-- +goose Up
-- +goose StatementBegin
CREATE TABLE if not exists accounts
(
    id             UUID PRIMARY KEY           DEFAULT gen_random_uuid(),
    user_id        UUID              NOT NULL,
    application_id UUID              NOT NULL references applications (id),
    type           registration_type NOT NULL default 'ENTITY'::registration_type,
    name           VARCHAR(100),
    first_name     VARCHAR(100),
    last_name      VARCHAR(100),
    is_ugandan     boolean           NOT NULL default true,
    email          VARCHAR(100)      NOT NULL UNIQUE,
    phone          VARCHAR(20)       NOT NULL,
    created_at     TIMESTAMP WITH TIME ZONE   DEFAULT NOW() NOT NULL,
    updated_at     TIMESTAMP WITH TIME ZONE   DEFAULT NOW() NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE accounts;
-- +goose StatementEnd