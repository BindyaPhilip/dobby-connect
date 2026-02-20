-- +goose Up
-- +goose StatementBegin
CREATE TABLE adequacy_assessment_sections
(
    id          UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    description TEXT        NOT NULL,
    position    BIGINT      NOT NULL,
    status      VARCHAR(8)  NOT NULL
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE adequacy_assessment
(
    id             UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    application_id UUID        NOT NULL
        REFERENCES applications (id) ON DELETE CASCADE ON UPDATE CASCADE,
    registry_id    UUID        NOT NULL
        REFERENCES registry (id) ON DELETE CASCADE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_adequacy_assessment_app_id UNIQUE (application_id)
);


CREATE TABLE adequacy_assessment_compliance_requirement
(
    id                                    UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    adequacy_assessment_id                UUID        NOT NULL
        REFERENCES adequacy_assessment (id) ON DELETE CASCADE,
    section_id                            UUID        NOT NULL
        REFERENCES adequacy_assessment_sections (id),
    destination_country_id                UUID        NOT NULL
        REFERENCES admin_units (id),
    foreign_country_law_name              TEXT        NOT NULL,
    reason_for_data_transfer              TEXT        NOT NULL,
    applicable_section_ugandan_law        TEXT        NOT NULL,
    applicable_section_target_country_law TEXT        NOT NULL,
    analysis                              TEXT        NOT NULL,
    created_at                            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE adequacy_assessment_due_diligence
(
    id                             UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    adequacy_assessment_id         UUID        NOT NULL UNIQUE
        REFERENCES adequacy_assessment (id) ON DELETE CASCADE,
    is_registered                  BOOLEAN     NOT NULL,
    has_reviewed_document_policies BOOLEAN     NOT NULL,
    has_investigated_media_reports BOOLEAN     NOT NULL,
    has_certifications             BOOLEAN     NOT NULL,
    created_at                     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO adequacy_assessment_sections (description, position, status)
VALUES ('Identify the type of legal system applicable
(common law, civil law, or hybrid) and the
primary legislation establishing its operation, for
example, Uganda’s Judicature Act, Cap. 16.', 1, 'ACTIVE'),
       ('2.1 Evaluate ratification or accession to key
international data protection and privacy
conventions, including:
 African Union Convention on Cyber Security
and Personal Data Protection
Convention 108+ on the protection of
individuals with regard to processing of
personal data', 2, 'ACTIVE'),
       ('2.2 Where ratification or accession has not
occurred, assess whether:
 The country''s constitution explicitly recognizes
the right to privacy and/or data protection.
 The country has adopted the Universal
Declaration of Human Rights, particularly
Article 12 on the right to privacy.', 2, 'ACTIVE'),
       (' Assess whether the law covers both
automated/electronic data and non-
automated (physical) records.', 3, 'ACTIVE'),
       (' Evaluate if the law applies to data collection
and processing activities conducted
domestically and extra-territorially, including
by entities without a physical presence in the
country.', 4, 'ACTIVE'),
       (' Assess whether the law applies to both the
private and public sectors.', 5, 'ACTIVE'),
       ('Evaluate how the law defines personal data and
the categories of data that are subject to
additional protections, commonly known as
special personal data.', 6, 'ACTIVE'),
       ('Data protection principles', 7, 'ACTIVE'),
       ('Data subjects’ rights', 8, 'ACTIVE'),
       ('Laws enabling public authorities to access
personal data held by private organizations', 9, 'ACTIVE'),
       ('Access to legal remedies in relation to data
protection and privacy', 10, 'ACTIVE'),
       ('Registration with the Data Protection Authority', 11, 'ACTIVE'),
       ('Data security requirements for data controllers
and processors', 12, 'ACTIVE'),
       ('Data breach reporting requirements/notification', 13, 'ACTIVE'),
       ('Cross-border transfers', 14, 'ACTIVE'),
       ('Independence of the Data Protection Authority', 15, 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE adequacy_assessment_sections;
DROP TABLE adequacy_assessment;
DROP TABLE adequacy_assessment_compliance_requirement;
DROP TABLE adequacy_assessment_due_diligence;
-- +goose StatementEnd


