-- +goose Up
-- +goose StatementBegin
DROP TABLE registration_declaration;
CREATE TABLE compliance_declaration
(
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id         UUID                     NOT NULL,
    declarant_name          VARCHAR(255)             NOT NULL,
    person_submitting_name  VARCHAR(255)             NOT NULL,
    person_submitting_title VARCHAR(255)             NOT NULL,
    date_submitted          TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at              TIMESTAMP        DEFAULT CURRENT_TIMESTAMP,
    updated_at              TIMESTAMP        DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_compliance_declaration FOREIGN KEY (compliance_id) REFERENCES complaince (id) on UPDATE cascade on delete cascade,
    CONSTRAINT uk_compliance_declaration_reg_id UNIQUE (compliance_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE compliance_declaration;
-- +goose StatementEnd
