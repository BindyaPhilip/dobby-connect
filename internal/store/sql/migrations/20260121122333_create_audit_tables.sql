-- +goose Up
-- +goose StatementBegin
-- Master sections (thematic areas)
CREATE TABLE audit_sections
(
    id          UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    description TEXT         NOT NULL,
    position    BIGINT       NOT NULL,
    scope       VARCHAR(200) NOT NULL DEFAULT 'Data Protection and Privacy Act, 2019 Compliance',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_sections_scope ON audit_sections (scope);

-- Individual requirements linked to section
CREATE TABLE audit_requirements
(
    id          UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    section_id  UUID NOT NULL REFERENCES audit_sections (id) ON DELETE CASCADE,
    description TEXT         NOT NULL,
    position    BIGINT       NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_requirements_section_id ON audit_requirements (section_id);

-- Main audit entity
CREATE TABLE audits
(
    id                UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    application_id    UUID         NOT NULL REFERENCES applications (id) ON DELETE CASCADE ON UPDATE CASCADE,
    registry_id       UUID         NOT NULL REFERENCES registry (id) ON DELETE CASCADE,
    date_time         TIMESTAMP    NOT NULL,
    purpose           TEXT         NOT NULL,
    officer_id        UUID         NOT NULL,
    title             VARCHAR(200) NOT NULL,
    scope_summary     TEXT         NOT NULL,
    intended_audience TEXT         NOT NULL,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_audit_app_id UNIQUE (application_id)
);

-- 1:1 child tables
CREATE TABLE audit_executive_summary
(
    id                        UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    audit_id                  UUID NOT NULL UNIQUE REFERENCES audits (id) ON DELETE CASCADE,
    summary_text              TEXT        NOT NULL,
    key_compliance_findings   TEXT        NOT NULL,
    overall_compliance_status TEXT        NOT NULL,
    next_audit_date           DATE        NOT NULL,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE audit_overview
(
    id                       UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    audit_id                 UUID NOT NULL UNIQUE REFERENCES audits (id) ON DELETE CASCADE,
    background               TEXT        NOT NULL,
    organization_description TEXT        NOT NULL,
    entry_meeting_date       DATE        NOT NULL,
    data_collection_methods  jsonb       NOT NULL,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE audit_review_and_scope
(
    id                            UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    audit_id                      UUID        NOT NULL UNIQUE REFERENCES audits (id) ON DELETE CASCADE,
    departments_audited           jsonb       NOT NULL,
    audit_location                TEXT        NOT NULL,
    expected_action_from_findings TEXT        NOT NULL,
    documentation_summary         TEXT        NOT NULL,
    interviews_summary            TEXT        NOT NULL,
    sampling_summary              TEXT        NOT NULL,
    rating_methodology_summary    TEXT        NOT NULL,
    thematic_areas_audited        jsonb       NOT NULL,
    created_at                    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Findings per section (one row per section audited)
CREATE TABLE audit_findings
(
    id               UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    audit_id         UUID         NOT NULL REFERENCES audits (id) ON DELETE CASCADE,
    section_id       UUID         NOT NULL REFERENCES audit_sections (id) ON DELETE RESTRICT,
    assurance_rating VARCHAR(200) NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_audit_findings_audit_section UNIQUE (audit_id, section_id)
);

CREATE INDEX idx_audit_findings_audit_id     ON audit_findings (audit_id);
CREATE INDEX idx_audit_findings_section_id   ON audit_findings (section_id);

-- Many-to-many: which requirements were evaluated / have issues in this finding
CREATE TABLE audit_finding_requirements
(
    id               UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    audit_finding_id UUID NOT NULL REFERENCES audit_findings (id) ON DELETE CASCADE,
    requirement_id   UUID NOT NULL REFERENCES audit_requirements (id) ON DELETE RESTRICT,
    findings TEXT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_audit_findings_requirements UNIQUE (audit_finding_id, requirement_id)
);

CREATE INDEX idx_audit_findings_req_finding_id   ON audit_findings_requirements (audit_finding_id);
CREATE INDEX idx_audit_findings_req_req_id       ON audit_findings_requirements (requirement_id);

-- Overall rating (1:1)
CREATE TABLE audit_overall_rating
(
    id                       UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    audit_id                 UUID        NOT NULL UNIQUE REFERENCES audits (id) ON DELETE CASCADE,
    overall_assurance_rating TEXT        NOT NULL,
    comments                 TEXT        NOT NULL,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Recommendations (1:1)
CREATE TABLE audit_recommendations
(
    id                         UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    audit_id                   UUID        NOT NULL UNIQUE REFERENCES audits (id) ON DELETE CASCADE,
    recommendations            JSONB       NOT NULL,
    additional_recommendations TEXT        NOT NULL,
    created_at                 TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                 TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


INSERT INTO audit_sections (id, description, scope, position)
VALUES ('faeb0f5d-22c5-4adf-878a-1da3258a9141', 'Appointment / Designation of Data Protection Officer',
        'OVERSIGHT_AND_LEADERSHIP', 1),
       ('5292dcf6-d73e-4447-8e5b-405b389c79e7', 'Training of Data Protection Officer', 'OVERSIGHT_AND_LEADERSHIP', 2),
       ('d7eb7cfb-9245-493f-a843-2da17067be5e', 'Operational roles of Data Protection Officer',
        'OVERSIGHT_AND_LEADERSHIP', 3),
       ('742efd2b-eb16-4bf6-9580-c1e4acda2af1', 'Scope', 'POLICIES_AND_PROCEDURES', 4),
       ('d41e331a-8e89-425d-a334-110982ccc426', 'Responsibilities of Employees/Contractors/Vendors',
        'POLICIES_AND_PROCEDURES', 5),
       ('44070b54-54ef-4504-af3c-4c4286f456f0', 'Compliance', 'POLICIES_AND_PROCEDURES', 6),
       ('29beeef3-2c55-4808-9ce8-ce3225672a53', 'Review and Approval', 'POLICIES_AND_PROCEDURES', 7),
       ('a72bb5de-6ac7-41a1-980c-ef5b8e4f6b36', 'All Staff Training', 'TRAINING_AND_AWARENESS', 8),
       ('ab7b80dc-a97c-4c4b-9f74-b49165a0c029', 'Induction Training', 'TRAINING_AND_AWARENESS', 9),
       ('4d7c8324-0b8d-493b-8682-d96ccaeeea97', 'Specialised Roles Training', 'TRAINING_AND_AWARENESS', 10),
       ('6a33b7e2-c7bd-418b-8e99-df893df06b91', 'Maintenance of Training Records and Evaluation',
        'TRAINING_AND_AWARENESS', 11),
       ('2815ba49-11eb-4265-b435-72ff1cb2facf', 'Individuals Rights', 'INDIVIDUALS_RIGHTS', 12),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'Privacy Notice Content', 'TRANSPARENCY', 13),
       ('c813e726-ed09-4d54-bb9b-0129b1ea2f42', 'Privacy Notice review', 'TRANSPARENCY', 14);


INSERT INTO audit_requirements (section_id, description, position)
VALUES ('faeb0f5d-22c5-4adf-878a-1da3258a9141', 'The organisation has formally appointed/designated a Data
Protection Officer.', 1),
       ('faeb0f5d-22c5-4adf-878a-1da3258a9141', 'Data Protection Officer''s job description clearly sets out
responsibilities and reporting line.', 2),
       ('faeb0f5d-22c5-4adf-878a-1da3258a9141', 'The Data Protection Officer is identified within the organisation''s
data protection and privacy documents, such as privacy notice, policies and
procedures.', 3),
       ('5292dcf6-d73e-4447-8e5b-405b389c79e7', 'The Data Protection Officer has undertaken data protection and
privacy training', 4),
       ('d7eb7cfb-9245-493f-a843-2da17067be5e', 'The DPO has regular communication with the Records Manager (or
equivalent), and input on Records Management decisions.', 5),
       ('d7eb7cfb-9245-493f-a843-2da17067be5e', 'The Data Protection Officer has regular communication with the
Information Security Manager (or equivalent), and has input on Information Security
decisions.', 6),
       ('d7eb7cfb-9245-493f-a843-2da17067be5e', 'The Data Protection Officer has oversight of all data sharing
agreements/arrangements.', 7),
       ('d7eb7cfb-9245-493f-a843-2da17067be5e', 'The DPO directly advises senior decision-makers and raises
concerns with the highest management level.', 8),
       ('742efd2b-eb16-4bf6-9580-c1e4acda2af1', 'Provide definitions to the various terms used in the policy to avoid
any misunderstandings among members of your organization.', 9),
       ('742efd2b-eb16-4bf6-9580-c1e4acda2af1', 'Who the policy applies to (employees, contractors, vendors).', 10),
       ('742efd2b-eb16-4bf6-9580-c1e4acda2af1', 'Policies cover data protection, records management and information
security', 11),
       ('d41e331a-8e89-425d-a334-110982ccc426', 'The policy should address the different areas for which
employees/contractors/vendors are directly responsible when processing personal
data.', 12),
       ('d41e331a-8e89-425d-a334-110982ccc426', 'Employees are expressly required to report immediately all incidents
that involve suspected or actual loss, theft, unauthorized disclosure or inappropriate
use of personal data.', 13),
       ('d41e331a-8e89-425d-a334-110982ccc426', 'Where a company’s third-party service provider (i.e., one who
processes or has access to company-related personal data) notifies the company of
an incident, the steps to be taken by employees are clarified in the policy', 14),
       ('44070b54-54ef-4504-af3c-4c4286f456f0', 'The policy provides for internal disciplinary sanctions for failing to
comply with the policy.', 15),
       ('44070b54-54ef-4504-af3c-4c4286f456f0', 'An appropriately senior staff member reviews and approves all new
and existing policies and procedures.', 16),
       ('29beeef3-2c55-4808-9ce8-ce3225672a53', 'All policies, procedures and guidelines show document control
information, including version number, owner, review date and change history.', 17),
       ('a72bb5de-6ac7-41a1-980c-ef5b8e4f6b36', 'The programme is comprehensive and includes training for all staff
on key areas of data protection such as handling requests, data sharing, information
security, personal data breaches and records management.', 18),
       ('ab7b80dc-a97c-4c4b-9f74-b49165a0c029', 'Staff receive induction training prior to accessing personal data within
one month of their start date.', 19),
       ('4d7c8324-0b8d-493b-8682-d96ccaeeea97', 'There is provision of more specific data protection training for
particular functions e.g. records management teams, information security teams and
customer facing teams, etc.', 20),
       ('6a33b7e2-c7bd-418b-8e99-df893df06b91', 'The organisation keeps copies of the training material provided as
well as details of who received the training.', 21),
       ('6a33b7e2-c7bd-418b-8e99-df893df06b91', 'Staff are able to provide feedback on the training they receive.', 22),
       ('2815ba49-11eb-4265-b435-72ff1cb2facf', 'The organisation gives individuals clear and relevant information
about their rights and how to exercise them.', 23),
       ('2815ba49-11eb-4265-b435-72ff1cb2facf', 'The organisation has processes in place to ensure that it responds
to a request for correction/rectification of personal data within thirty days.', 24),
       ('2815ba49-11eb-4265-b435-72ff1cb2facf', 'The organisation has processes in place to ensure that it responds
to a request for erasure within thirty days of receipt of the request.', 25),
       ('2815ba49-11eb-4265-b435-72ff1cb2facf', 'The organisation has processes in place to ensure that it responds
to a data subject access request promptly and in any event within thirty days from the
date of receipt.', 26),
       ('2815ba49-11eb-4265-b435-72ff1cb2facf', 'The organisation has procedures to handle data protection
complaints raised by individuals and it reports on their resolution.', 27),
       ('2815ba49-11eb-4265-b435-72ff1cb2facf', 'The organisation tells individuals about their right to make a
complaint to the regulator (Personal Data Protection Office) in its privacy notice.', 28),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'Privacy Notice includes all relevant contact information, e.g. the
    name of the organisation and the DPO''s contact details.', 29),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'Privacy Notice includes the purposes for the collection and
processing of personal data by the organisation.', 30),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'Privacy Notice includes the types of personal data collected', 31),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'Privacy Notice includes details of other organisations the
organisation may share personal data with and details of transfers to any countries or
international organisations outside Uganda.', 32),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'Privacy Notice includes retention periods for the personal data, or
if that is not possible, the criteria used to determine the period.', 33),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf',
        'Privacy Notice includes details about individuals'' rights including, ' ||
        'the right to make a complaint to the regulator (Personal Data Protection Office)', 34),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'The organisation provides individuals with privacy information about
the source of the processed personal data if they do not obtain it from the individual
concerned, e.g. if the data is from publicly accessible sources such as social media.', 35),
       ('38db467f-d10c-4df6-9724-0115dfcd5adf', 'The organisation provides assurance that the personal data they
collect and process is kept securely.', 36),
       ('c813e726-ed09-4d54-bb9b-0129b1ea2f42', 'You maintain a log of historical Privacy Notices, including the dates
you made any changes, in order to allow a review of what privacy information was
provided to individuals and when.', 37);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS audit_recommendations;
DROP TABLE IF EXISTS audit_overall_rating;
DROP TABLE IF EXISTS audit_finding_requirements;
DROP TABLE IF EXISTS audit_findings;
DROP TABLE IF EXISTS audit_review_and_scope;
DROP TABLE IF EXISTS audit_overview;
DROP TABLE IF EXISTS audit_executive_summary;
DROP TABLE IF EXISTS audits;
DROP TABLE IF EXISTS audit_requirements;
DROP TABLE IF EXISTS audit_sections;
-- +goose StatementEnd