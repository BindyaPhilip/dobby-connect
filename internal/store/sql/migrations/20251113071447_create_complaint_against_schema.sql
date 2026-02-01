-- +goose Up
-- +goose StatementBegin
CREATE TABLE complaint_types
(
    id         UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL UNIQUE,
    position   BIGINT       NOT NULL default 0,
    created_at TIMESTAMP    NOT NULL DEFAULT now(),
    updated_at TIMESTAMP    NOT NULL DEFAULT now()
);

CREATE TABLE nature_of_complaints
(
    id                UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    complaint_type_id UUID         NOT NULL REFERENCES complaint_types (id),
    name              VARCHAR(255) NOT NULL,
    created_at        TIMESTAMP    NOT NULL DEFAULT now(),
    updated_at        TIMESTAMP    NOT NULL DEFAULT now()
);

CREATE TABLE complaints
(
    id                           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    complaint_type_id            UUID                           NOT NULL REFERENCES complaint_types (id),
    application_id               UUID                           NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    organization_id              UUID REFERENCES registry (id)
        ON DELETE SET NULL ON UPDATE CASCADE,
    organization_name            VARCHAR(255)                   NOT NULL,
    organization_email           VARCHAR(255),
    organization_address         VARCHAR(255),
    organization_phone           VARCHAR(50),
    is_customer                  BOOLEAN                        NOT NULL,
    complained_before            BOOLEAN                        NOT NULL,
    previous_tracking_number     VARCHAR(100),
    previous_communication_model VARCHAR(50),
    previous_contact_first_name  VARCHAR(255),
    previous_contact_last_name   VARCHAR(255),
    previous_contact_email       VARCHAR(255),
    previous_contact_phone       VARCHAR(50),
    file_name                    TEXT,
    decision_filename            TEXT,
    decision                     JSONB,
    created_at                   TIMESTAMPTZ      DEFAULT now() NOT NULL,
    updated_at                   TIMESTAMPTZ      DEFAULT now() NOT NULL
);

CREATE TABLE complaint_natures
(
    id           UUID PRIMARY KEY      DEFAULT gen_random_uuid(),

    complaint_id UUID         NOT NULL REFERENCES complaints (id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    nature_id    UUID         NOT NULL REFERENCES nature_of_complaints (id)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    other_nature_description TEXT,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),

    UNIQUE (complaint_id, nature_id)
);

CREATE INDEX idx_complaints_application_id ON complaints (application_id);
CREATE INDEX idx_complaints_complaint_type_id ON complaints (complaint_type_id);
ALTER TABLE complaints
    ADD CONSTRAINT uq_complaints_application_id UNIQUE (application_id);



CREATE TABLE complaint_personal_data_affected (
                                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                                            complaint_id UUID NOT NULL REFERENCES complaints(id)
                                                ON DELETE CASCADE ON UPDATE CASCADE,

                                            data_collection_id UUID NOT NULL REFERENCES data_collections(id)
                                                ON DELETE RESTRICT ON UPDATE CASCADE,

                                            name VARCHAR(255) NOT NULL,
                                            options JSONB NOT NULL,
    other_data_category TEXT,

                                            created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                                            updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

                                            UNIQUE (complaint_id, data_collection_id)
);


INSERT INTO complaint_types(id, name)
VALUES ('3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3', 'Violation or Infringement of the Act (Form 11)'),
       ('add5c7e8-512e-42fc-887f-7fa77fa3667f', 'Inaccurate personal data in possession of a data controller (Form 9)'),
       ('58cdddc5-1db3-4f58-8cf4-72490aaafa3f',
        'Processing personal data without appropriate security measures (Form 6)');


INSERT INTO nature_of_complaints (id,complaint_type_id, name)
VALUES
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Unlawful obtaining and disclosing of personal data'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Unlawful destruction, deletion or alteration of personal data'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Sale of personal data'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Processing of personal data without consent'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Processing of personal data for direct marketing'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Collection of excessive or irrelevant personal data'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Collection of personal data without a lawful basis'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Processing personal data for purposes other than those originally specified'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Failure to honour a request for deletion of personal data'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Failure to honour a request for access of personal data'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Failure to register with PDPO Processing of children’s personal data without consent of the parent/guardian'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Processing of information as a result of automated decision without human involvement'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Processing personal data in a country without adequate measures for its protection'),
    (gen_random_uuid(), '3aeb9b48-4e4b-4f39-95ff-be5db97bd5b3','Other'),
    (gen_random_uuid(), 'add5c7e8-512e-42fc-887f-7fa77fa3667f','Failure to rectify inaccurate personal data'),
    (gen_random_uuid(), 'add5c7e8-512e-42fc-887f-7fa77fa3667f','Disclosure of inaccurate personal data to a third party'),
    (gen_random_uuid(), 'add5c7e8-512e-42fc-887f-7fa77fa3667f','Failure to verify personal data'),
    (gen_random_uuid(), 'add5c7e8-512e-42fc-887f-7fa77fa3667f','Failure to notify third parties of rectification'),
    (gen_random_uuid(), 'add5c7e8-512e-42fc-887f-7fa77fa3667f','Other'),
    (gen_random_uuid(), '58cdddc5-1db3-4f58-8cf4-72490aaafa3f','Failure to implement adequate technical and organisational security measures'),
    (gen_random_uuid(), '58cdddc5-1db3-4f58-8cf4-72490aaafa3f','Failure to restrict access to personal data'),
    (gen_random_uuid(), '58cdddc5-1db3-4f58-8cf4-72490aaafa3f','Failure to protect personal data during transmission'),
    (gen_random_uuid(), '58cdddc5-1db3-4f58-8cf4-72490aaafa3f','Failure to safeguard personal data against loss or damage'),
    (gen_random_uuid(), '58cdddc5-1db3-4f58-8cf4-72490aaafa3f','Other');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TYPE complaint_types;
DROP TYPE nature_of_complaints;
DROP TABLE IF EXISTS complaints;
DROP TABLE IF EXISTS complaint_natures;
-- +goose StatementEnd
