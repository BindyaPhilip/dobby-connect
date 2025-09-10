-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tour.operator
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 uuid              NOT NULL,
    utb_license_number      varchar           NOT NULL,
    status                  varchar           NOT NULL DEFAULT 'ACTIVE',
    deactivated_at          timestamp,
    updated_at              timestamp         NOT NULL DEFAULT current_timestamp,
    created_at              timestamp         NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.operator_documents
(
    id             uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    operator_id    uuid      NOT NULL,
    country_id     uuid,
    name           varchar   NOT NULL,
    document_type  varchar   NOT NULL,
    document_no    varchar   NOT NULL,
    verified_at    timestamp,
    deactivated_at timestamp,
    created_at     timestamp NOT NULL      DEFAULT current_timestamp,
    updated_at     timestamp NOT NULL      DEFAULT current_timestamp
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tour.operator;
DROP TABLE IF EXISTS tour.operator_documents;
-- +goose StatementEnd
