-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_renewals
(
    id             UUID        DEFAULT gen_random_uuid() NOT NULL
        CONSTRAINT registration_renewal_pkey PRIMARY KEY,
    registry_id    UUID                                  NOT NULL,
    application_id UUID                                  NOT NULL,
    created_at     timestamptz DEFAULT now()             NOT NULL,
    updated_at     timestamptz DEFAULT now()             NOT NULL
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE registration_renewals;
-- +goose StatementEnd