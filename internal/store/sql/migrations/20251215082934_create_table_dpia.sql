-- +goose Up
-- +goose StatementBegin

CREATE TABLE data_protection_impact_assessment
(
    id                               UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    application_id                   UUID        NOT NULL
        REFERENCES applications (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    registry_id                      UUID        NOT NULL REFERENCES registry (id) ON DELETE CASCADE,
    processing_activity_description  TEXT        NOT NULL,
    processing_activity_purpose      TEXT        NOT NULL,
    processing_activity_legal_basis  TEXT        NOT NULL,
    data_collected_secondary_purpose TEXT        NOT NULL,
    secondary_processing_legal_basis TEXT        NOT NULL,
    function_creep_prevention        TEXT        NOT NULL,
    individual_processing_benefits   TEXT        NOT NULL,
    company_processing_benefits      TEXT        NOT NULL,
    created_at                       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_dpia_application_id UNIQUE (application_id)
);

CREATE INDEX idx_dpia_application_id
    ON data_protection_impact_assessment (application_id);

CREATE TABLE dpia_privacy_assessment
(
    id                 UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id            UUID         NOT NULL UNIQUE
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    data_collection_id UUID         NOT NULL
        REFERENCES data_collections (id)
            ON DELETE RESTRICT
            ON UPDATE CASCADE,
    name               VARCHAR(255) NOT NULL,
    options            JSONB        NOT NULL,
    dpia_place         TEXT,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (dpia_id, data_collection_id)
);

CREATE INDEX idx_dpia_privacy_assessment_dpia_id
    ON dpia_privacy_assessment (dpia_id);

CREATE INDEX idx_dpia_privacy_assessment_options
    ON dpia_privacy_assessment USING GIN (options);

CREATE TYPE dpia_data_collection_frequency AS ENUM (
    'once', 'daily', 'weekly', 'monthly', 'quarterly'
    );

CREATE TABLE dpia_data_collection_procedures
(
    id          UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL UNIQUE,
    description VARCHAR(500),
    status      VARCHAR(8)   NOT NULL
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_data_collection_procedures_status
    ON dpia_data_collection_procedures (status);

CREATE TABLE dpia_processing_scope
(
    id                                       UUID PRIMARY KEY                        DEFAULT gen_random_uuid(),
    dpia_id                                  UUID                           NOT NULL UNIQUE
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    data_processing_justification            TEXT                           NOT NULL,
    data_collection_frequency                dpia_data_collection_frequency NOT NULL,
    data_collection_procedure                UUID                           NOT NULL
        REFERENCES dpia_data_collection_procedures (id),
    retention_policy                         VARCHAR(100)                   NOT NULL,
    retention_justification                  TEXT                           NOT NULL,
    geographical_scope_and_regulatory_impact TEXT                           NOT NULL,
    storage_methods_and_security             TEXT                           NOT NULL,
    processing_intrusiveness_assessment      TEXT                           NOT NULL,
    created_at                               TIMESTAMPTZ                    NOT NULL DEFAULT NOW(),
    updated_at                               TIMESTAMPTZ                    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_processing_scope_dpia_id
    ON dpia_processing_scope (dpia_id);

CREATE TABLE dpia_processing_scope_person_data
(
    id                 UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id            UUID         NOT NULL
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    data_collection_id UUID         NOT NULL
        REFERENCES data_collections (id)
            ON DELETE RESTRICT
            ON UPDATE CASCADE,
    name               VARCHAR(255) NOT NULL,
    options            JSONB        NOT NULL,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (dpia_id, data_collection_id)
);

CREATE INDEX idx_dpia_processing_scope_person_data_dpia_id
    ON dpia_processing_scope_person_data (dpia_id);

CREATE INDEX idx_dpia_processing_scope_person_data_options
    ON dpia_processing_scope_person_data USING GIN (options);

CREATE TABLE dpia_data_processing_nature
(
    id                                  UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    dpia_id                             UUID        NOT NULL UNIQUE
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    data_deletion_protocol              TEXT        NOT NULL,
    data_sources                        JSONB,
    data_sources_other_description      VARCHAR(200),
    data_recipients                     TEXT,
    data_third_party_recipients         TEXT,
    data_automated_decisions_processing TEXT,
    created_at                          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_data_processing_nature_dpia_id
    ON dpia_data_processing_nature (dpia_id);

CREATE TABLE dpia_data_processing_context
(
    id                                   UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id                              UUID         NOT NULL UNIQUE
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    individual_relationship              VARCHAR(200) NOT NULL,
    other_individual_relationship        TEXT,
    individual_data_control              TEXT         NOT NULL,
    individuals_expect_data_usage        BOOLEAN      NOT NULL DEFAULT false,
    includes_children_or_vulnerable_data BOOLEAN      NOT NULL DEFAULT false,
    individuals_are_paid                 BOOLEAN      NOT NULL DEFAULT false,
    data_accuracy_measures               TEXT         NOT NULL,
    prior_risk_and_innovation_assessment TEXT         NOT NULL,
    is_novel_processing                  BOOLEAN      NOT NULL DEFAULT false,
    state_of_technology                  VARCHAR(200) NOT NULL,
    has_public_concern                   BOOLEAN      NOT NULL DEFAULT false,
    adheres_to_approved_code_of_conduct  BOOLEAN      NOT NULL DEFAULT false,
    created_at                           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at                           TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_data_processing_context_dpia_id
    ON dpia_data_processing_context (dpia_id);

CREATE TABLE dpia_consultation_and_rights
(
    id                                          UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    dpia_id                                     UUID        NOT NULL UNIQUE
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    individual_data_control                     TEXT        NOT NULL,
    has_sufficient_information_for_transparency BOOLEAN     NOT NULL DEFAULT false,
    stakeholder_consultation                    TEXT        NOT NULL,
    unplanned_consultation_justification        TEXT        NOT NULL,
    organization_involvement                    TEXT        NOT NULL,
    notification_mechanism                      TEXT        NOT NULL,
    requires_processor_assistance               BOOLEAN     NOT NULL DEFAULT false,
    requires_expert_assistance                  BOOLEAN     NOT NULL DEFAULT false,
    data_subject_rights                         TEXT        NOT NULL,
    relies_on_consent                           BOOLEAN     NOT NULL DEFAULT false,
    consent_mechanism                           TEXT,
    international_safeguard_mechanisms          TEXT,
    created_at                                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                                  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_consultation_and_rights_dpia_id
    ON dpia_consultation_and_rights (dpia_id);

CREATE TABLE dpia_risks
(
    id          UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL UNIQUE,
    position BIGINT NOT NULL,
    description VARCHAR(500),
    status      VARCHAR(8)   NOT NULL
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

INSERT INTO dpia_risks (name, position, description, status)
VALUES
    ('Covert Surveillance (including ad tech and online tracking)', 1, NULL, 'ACTIVE'),
    ('Individual Identification', 2, NULL, 'ACTIVE'),
    ('Illegal Processing', 3, NULL, 'ACTIVE'),
    ('Lack of Transparency in processing', 4, NULL, 'ACTIVE'),
    ('Incompatible purposes (secondary usages)', 5, NULL, 'ACTIVE'),
    ('Excessive Information capture', 6, NULL, 'ACTIVE'),
    ('Incomplete or inaccurate Information Capture (distortion)', 7, NULL, 'ACTIVE'),
    ('Irrelevant Information Capture', 8, NULL, 'ACTIVE'),
    ('Data held past purpose (retention)', 9, NULL, 'ACTIVE'),
    ('Insecure data', 10, 'Sub-risks: - Confidentiality (Disclosure) - Integrity (Damage) - Availability (Disruption)', 'ACTIVE'),
    ('Risks associated with third party hosting', 11, NULL, 'ACTIVE'),
    ('Risks associated with third party access', 12, 'Sub-risks: - Authorized Disclosures - Unauthorized Disclosures', 'ACTIVE'),
    ('Risks associated with Privacy rights in International/Cross Border Transfers', 13, 'Directions: - Uganda to Rest of World - Rest of World to Uganda - Uganda to EEA - EEA to Uganda - Other', 'ACTIVE'),
    ('Risks to facilitating individuals Rights', 14, 'Rights: - Transparency - Access - Erasure - Rectification - Purpose Objection - Consent withdrawal - Purpose Restriction - Automated Processing - Complaints', 'ACTIVE'),
    ('Privacy by Design risks', 15, NULL, 'ACTIVE'),
    ('Privacy by Default risks', 16, NULL, 'ACTIVE'),
    ('Business Risks (contractual failure, regulatory and courts of law fine)', 17, NULL, 'ACTIVE'),
    ('Unethical processing', 18, NULL, 'ACTIVE'),
    ('Discrimination or Exclusion', 19, NULL, 'ACTIVE'),
    ('Identity Theft (appropriation)', 20, NULL, 'ACTIVE'),
    ('Loss of individual reputation/defamation', 21, NULL, 'ACTIVE'),
    ('Loss of control of data', 22, NULL, 'ACTIVE'),
    ('Re-identification', 23, NULL, 'ACTIVE'),
    ('Social damages (relationship harms, embarrassment)', 24, NULL, 'ACTIVE'),
    ('Profiling and data aggregation risks', 25, NULL, 'ACTIVE'),
    ('Privacy disruption (interference with home life, such as Marketing interruptions)', 26, NULL, 'ACTIVE'),
    ('Decisional Interference', 27, NULL, 'ACTIVE'),
    ('False self-representation (included in incorrect categories because of research in religion, illness etc)', 28, NULL, 'ACTIVE');

CREATE TABLE dpia_risk_assessment_matrix
(
    id          UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    dpia_id     UUID        NOT NULL
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    risk_id     UUID        NOT NULL
        REFERENCES dpia_risks (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    likely_hood BIGINT      NOT NULL DEFAULT 1,
    severity    BIGINT      NOT NULL,
    overall     BIGINT      NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_risk_assessment_matrix_dpia_id
    ON dpia_risk_assessment_matrix (dpia_id);

CREATE INDEX idx_dpia_risk_assessment_matrix_risk_id
    ON dpia_risk_assessment_matrix (risk_id);

CREATE TABLE dpia_risk_assessment_consultations
(
    id              UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id         UUID         NOT NULL
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    type            TEXT NOT NULL,
    people_involved TEXT NOT NULL,
    advice_summary  TEXT NOT NULL,
    signoff_date    DATE         NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_risk_assessment_consultations_dpia_id
    ON dpia_risk_assessment_consultations (dpia_id);

CREATE TABLE dpia_risk_assessment_action_plan_and_progress
(
    id          UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id     UUID         NOT NULL
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    action      TEXT NOT NULL,
    date        DATE         NOT NULL,
    responsible TEXT NOT NULL,
    status      VARCHAR(12)  NOT NULL
        CHECK (status IN ('NOT_STARTED', 'IN_PROGRESS', 'COMPLETED','CANCELLED','ON_HOLD')) DEFAULT 'NOT_STARTED',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_risk_assessment_action_plan_dpia_id
    ON dpia_risk_assessment_action_plan_and_progress (dpia_id);

CREATE TABLE dpia_sign_off_and_record_outcomes
(
    id                            UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id                       UUID         NOT NULL UNIQUE
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    measures_approved_by          TEXT NOT NULL,
    measures_approved_at          DATE         NOT NULL,
    measures_approved_notes       TEXT,
    residual_risks_approved_by    TEXT NOT NULL,
    residual_risks_approved_at    DATE         NOT NULL,
    residual_risks_approved_notes TEXT,
    dpo_advice_provided_at        DATE         NOT NULL,
    dpo_advice_provided_notes     TEXT,
    dpo_advice_summary            TEXT,
    dpia_reviewed_by              TEXT NOT NULL,
    dpia_reviewed_at              DATE         NOT NULL,
    dpia_reviewed_notes           TEXT,
    created_at                    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at                    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dpia_sign_off_dpia_id
    ON dpia_sign_off_and_record_outcomes (dpia_id);

INSERT INTO data_collections (id, name, description, options, status, selection_type, scope)
VALUES
    (gen_random_uuid(), 'Select the processing activity(ies) that apply to your operation and are likely to result in high risk to the rights and freedoms of natural persons: *', NULL, '["INNOVATIVE_TECHNOLOGY","DENIAL_OF_SERVICE","LARGE_SCALE_PROFILING","BIOMETRIC DATA","GENETIC_DATA","DATA_MATCHING","INVISIBLE_PROCESSING","TRACKING"]', 'ACTIVE', 'multiple','DPIA_PROCESSING_ACTIVITIES');

INSERT INTO dpia_data_collection_procedures (name, description, status, created_at, updated_at)
VALUES
    ('Directly from data subjects','Directly from data subjects','ACTIVE',now(), now()),
    ('Indirectly through system access (e.g, Api)','Indirectly through system access (e.g, Api)','ACTIVE',now(), now()),
    ('From third party sources','From third party sources','ACTIVE',now(), now()),
    ('From publicly available sources','From publicly available sources','ACTIVE',now(), now());

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS dpia_sign_off_and_record_outcomes;
DROP TABLE IF EXISTS dpia_risk_assessment_action_plan_and_progress;
DROP TABLE IF EXISTS dpia_risk_assessment_consultations;
DROP TABLE IF EXISTS dpia_risk_assessment_matrix;
DROP TABLE IF EXISTS dpia_risks;
DROP TABLE IF EXISTS dpia_consultation_and_rights;
DROP TABLE IF EXISTS dpia_data_processing_context;
DROP TABLE IF EXISTS dpia_data_processing_nature;
DROP TABLE IF EXISTS dpia_processing_scope_person_data;
DROP TABLE IF EXISTS dpia_processing_scope;
DROP TABLE IF EXISTS dpia_data_collection_procedures;
DROP TABLE IF EXISTS dpia_privacy_assessment;
DROP TABLE IF EXISTS data_protection_impact_assessment;

DROP TYPE IF EXISTS dpia_data_collection_frequency;

-- +goose StatementEnd