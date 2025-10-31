-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_declaration
(
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    registration_id         UUID                     NOT NULL,
    declarant_name          VARCHAR(255)             NOT NULL,
    person_submitting_name  VARCHAR(255)             NOT NULL,
    person_submitting_title VARCHAR(255)             NOT NULL,
    date_submitted          TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at              TIMESTAMP        DEFAULT CURRENT_TIMESTAMP,
    updated_at              TIMESTAMP        DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_registration_declaration FOREIGN KEY (registration_id) REFERENCES registrations (id) on UPDATE cascade on delete cascade,
    CONSTRAINT uk_registration_declaration_reg_id UNIQUE (registration_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE registration_declaration;
-- +goose StatementEnd