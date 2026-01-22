-- +goose Up
-- +goose StatementBegin
CREATE TABLE licenses
(
    id             UUID        DEFAULT gen_random_uuid() NOT NULL
        CONSTRAINT license_pkey PRIMARY KEY,
    registry_id    UUID                                  NOT NULL,
    user_id UUID NOT NULL,
    application_id UUID                                  NOT NULL,
    issue_date     date                                  NOT NULL,
    expiry_date    date                                  NOT NULL,
    created_at     timestamptz DEFAULT now()             NOT NULL,
    updated_at     timestamptz DEFAULT now()             NOT NULL
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE licenses;
-- +goose StatementEnd