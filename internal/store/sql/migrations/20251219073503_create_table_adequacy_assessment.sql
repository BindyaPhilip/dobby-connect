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
    destination_country_id UUID NOT NULL references admin_units (id) ON DELETE CASCADE,
    law_id UUID NOT NULL references laws_for_data_collection(id) ON DELETE CASCADE,
    foreign_law_name TEXT,
    reason TEXT,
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
    applicable_section_ugandan_law        TEXT        NOT NULL,
    applicable_section_target_country_law TEXT        NOT NULL,
    detailed_compliance_analysis          TEXT        NOT NULL,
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
personal data
2.2 Where ratification or accession has not
occurred, assess whether:
 The country''s constitution explicitly recognizes
the right to privacy and/or data protection.
 The country has adopted the Universal
Declaration of Human Rights, particularly
Article 12 on the right to privacy.', 2, 'ACTIVE'),
       ('Scope of the law
 Assess whether the law covers both
automated/electronic data and non-
automated (physical) records.
 Evaluate if the law applies to data collection
and processing activities conducted
domestically and extra-territorially, including
by entities without a physical presence in the
country.
 Assess whether the law applies to both the
private and public sectors.', 3, 'ACTIVE'),
       ('Evaluate how the law defines personal data and
the categories of data that are subject to
additional protections, commonly known as
special personal data.', 4, 'ACTIVE'),
       ('Data protection principles', 5, 'ACTIVE'),
       ('Data subjects’ rights', 6, 'ACTIVE'),
       ('Laws enabling public authorities to access
personal data held by private organizations', 7, 'ACTIVE'),
       ('Access to legal remedies in relation to data
protection and privacy', 8, 'ACTIVE'),
       ('Registration with the Data Protection Authority', 9, 'ACTIVE'),
       ('Data security requirements for data controllers
and processors', 10, 'ACTIVE'),
       ('Data breach reporting requirements/notification', 11, 'ACTIVE'),
       ('Cross-border transfers', 12, 'ACTIVE'),
       ('Independence of the Data Protection Authority', 13, 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE adequacy_assessment_sections;
DROP TABLE adequacy_assessment;
DROP TABLE adequacy_assessment_compliance_requirement;
DROP TABLE adequacy_assessment_due_diligence;
-- +goose StatementEnd


