-- +goose Up
-- +goose StatementBegin

-- 1️⃣ Create custom types instead of inline ENUMs
CREATE TYPE senior_management_meeting_frequency_type AS ENUM (
    'Weekly',
    'Monthly',
    'Quarterly',
    'Semi-Annually',
    'Annually',
    'Ad-hoc',
    'As needed'
    );

CREATE TYPE breach_type_enum AS ENUM (
    'unauthorized-access',
    'data-loss',
    'system-intrusion',
    'malware',
    'phishing',
    'insider-threat',
    'physical-theft',
    'other'
    );

CREATE TYPE audit_category_type_enum AS ENUM (
    '1st_party',
    '2nd_party',
    '3rd_party'
    );

-- 2️⃣ Main compliance table
CREATE TABLE compliance
(
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id  UUID                           NOT NULL,
    registry_id     UUID                           NOT NULL REFERENCES registry (id) ON DELETE CASCADE,
    report_month    BIGINT                         NOT NULL,
    report_year     VARCHAR(10)                         NOT NULL,
    overview        TEXT                           NOT NULL,
    conclusion_text TEXT,
    created_at      timestamptz      DEFAULT now() NOT NULL,
    updated_at      timestamptz      DEFAULT now() NOT NULL,

    CONSTRAINT uk_compliance_application_id UNIQUE (application_id)
);

-- 3️⃣ PDPO Registration
CREATE TABLE compliance_pdpo_registration
(
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id UUID NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    start_date    DATE NOT NULL,
    expiry_date   DATE NOT NULL,
    changes_made  jsonb,
    CONSTRAINT uk_pdpo_registration_comp_id UNIQUE (compliance_id)
);


CREATE TABLE compliance_leadership_and_oversight
(
    id                                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id                       UUID                                     NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    reporting_line                      VARCHAR(500)                             NOT NULL,
    has_senior_management_access        BOOLEAN                                  NOT NULL,
    senior_management_meeting_frequency senior_management_meeting_frequency_type NOT NULL,
    has_performance_appraisal           BOOLEAN          DEFAULT true            NOT NULL,
    performance_appraisal_filename VARCHAR(255),
    has_job_description                 BOOLEAN          DEFAULT true            NOT NULL,
    job_description_filename VARCHAR(255),
    allocated_resources                 TEXT,
    CONSTRAINT uk_compliance_leadership_and_oversight_comp_id UNIQUE (compliance_id)
);

CREATE TABLE compliance_leadership_and_oversight_team_members
(
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_lao_id UUID         NOT NULL REFERENCES compliance_leadership_and_oversight (id) ON DELETE CASCADE,
    name              VARCHAR(255) NOT NULL,
    position          VARCHAR(255) NOT NULL
);

-- 5️⃣ Policies
CREATE TABLE compliance_policies
(
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id               UUID    NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    policies_available_to_staff BOOLEAN NOT NULL,
    policy_communication_method TEXT,
    CONSTRAINT uk_compliance_policies_comp_id UNIQUE (compliance_id)
);

CREATE TABLE compliance_policy_details
(
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_policy_id UUID                           NOT NULL REFERENCES compliance_policies (id) ON DELETE CASCADE,
    policy_title         VARCHAR(255)                   NOT NULL,
    is_selected          BOOLEAN          DEFAULT FALSE NOT NULL,
    approval_date        DATE                           NOT NULL,
    review_date          DATE                           NOT NULL,
    trainings_conducted  BIGINT                         NOT NULL,
    filename             VARCHAR(255)
);

-- 6️⃣ Training & Awareness
CREATE TABLE compliance_training_awareness
(
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id               UUID         NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    privacy_day_report          TEXT         NOT NULL,
    privacy_day_report_filename VARCHAR(255) NOT NULL,
    CONSTRAINT uk_compliance_training_awareness_comp_id UNIQUE (compliance_id)
);

CREATE TABLE dpo_trainings_attended
(
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    training_awareness_id UUID         NOT NULL REFERENCES compliance_training_awareness (id) ON DELETE CASCADE,
    training_title        VARCHAR(255) NOT NULL,
    conducted_by          VARCHAR(255) NOT NULL,
    training_date         DATE         NOT NULL,
    evidence_path         VARCHAR(255)
);

CREATE TABLE staff_trainings_conducted
(
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    training_awareness_id    UUID         NOT NULL REFERENCES compliance_training_awareness (id) ON DELETE CASCADE,
    department               VARCHAR(255) NOT NULL,
    total_staff_to_train     BIGINT       NOT NULL,
    staff_completed_training BIGINT       NOT NULL,
    evidence_path            VARCHAR(255)
);

CREATE TABLE third_party_trainings
(
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    training_awareness_id UUID         NOT NULL REFERENCES compliance_training_awareness (id) ON DELETE CASCADE,
    third_party_name      VARCHAR(255) NOT NULL,
    total_to_train        BIGINT       NOT NULL,
    completed_training    BIGINT       NOT NULL,
    evidence_path         VARCHAR(255)
);

-- 7️⃣ Complaints
CREATE TABLE compliance_complaints
(
    id                           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id                UUID    NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    received_complaints          BOOLEAN NOT NULL,
    common_complaint_description TEXT,
    preventive_measures          TEXT,
    CONSTRAINT uk_compliance_complaints_comp_id UNIQUE (compliance_id)
);

CREATE TABLE compliance_complaint_details
(
    complaints_id       UUID             NOT NULL REFERENCES compliance_complaints (id) ON DELETE CASCADE,
    nature_of_complaint VARCHAR(255)     NOT NULL,
    total_complaints    BIGINT DEFAULT 0 NOT NULL,
    resolved_count      BIGINT DEFAULT 0 NOT NULL,
    pending_count       BIGINT DEFAULT 0 NOT NULL
);

-- 8️⃣ Data Security Breaches
CREATE TABLE compliance_breaches
(
    id                              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id                   UUID    NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    suffered_breaches               BOOLEAN NOT NULL,
    frequent_cause_description      TEXT,
    preventive_measures_implemented TEXT,
    CONSTRAINT uk_compliance_security_breaches_comp_id UNIQUE (compliance_id)
);

CREATE TABLE compliance_breach_details
(
    breaches_id        UUID             NOT NULL REFERENCES compliance_breaches (id) ON DELETE CASCADE,
    breach_type        breach_type_enum NOT NULL,
    breach_type_other  VARCHAR(255),
    number_of_breaches BIGINT DEFAULT 0 NOT NULL,
    breach_year        BIGINT           NOT NULL,
    resolved_count     BIGINT DEFAULT 0 NOT NULL,
    pending_count      BIGINT DEFAULT 0 NOT NULL

);

-- 9️⃣ Data Impact Assessments
CREATE TABLE compliance_impact_assessments
(
    id                           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id                UUID    NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    conducted_assessments        BOOLEAN NOT NULL,
    key_findings_recommendations TEXT,
    implemented_measures         TEXT,
    CONSTRAINT uk_compliance_impact_assessment_comp_id UNIQUE (compliance_id)
);

CREATE TABLE compliance_impact_assessment_details
(
    id                         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id              UUID         NOT NULL REFERENCES compliance_impact_assessments (id) ON DELETE CASCADE,
    data_activity              VARCHAR(500) NOT NULL,
    assessment_conclusion_date DATE         NOT NULL,
    assessment_document_path   VARCHAR(255) NOT NULL
);

-- 🔟 Audits
CREATE TABLE compliance_audits
(
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    compliance_id        UUID    NOT NULL REFERENCES compliance (id) ON DELETE CASCADE,
    conducted_audits     BOOLEAN NOT NULL,
    key_findings_summary TEXT,
    implemented_measures TEXT,
    CONSTRAINT uk_compliance_audit_comp_id UNIQUE (compliance_id)
);

CREATE TABLE compliance_audit_categories
(
    audits_id                 UUID                     NOT NULL REFERENCES compliance_audits (id) ON DELETE CASCADE,
    category_type             audit_category_type_enum NOT NULL,
    category_name             VARCHAR(100)             NOT NULL,
    number_of_audits          BIGINT DEFAULT 0         NOT NULL,
    implementation_percentage BIGINT DEFAULT 0         NOT NULL,
    audit_document_path       VARCHAR(255)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS compliance_report_conclusion;
DROP TABLE IF EXISTS compliance_audit_categories;
DROP TABLE IF EXISTS compliance_audits;
DROP TABLE IF EXISTS compliance_impact_assessment_details;
DROP TABLE IF EXISTS compliance_impact_assessments;
DROP TABLE IF EXISTS compliance_breach_details;
DROP TABLE IF EXISTS compliance_breaches;
DROP TABLE IF EXISTS compliance_complaint_details;
DROP TABLE IF EXISTS compliance_complaints;
DROP TABLE IF EXISTS third_party_trainings;
DROP TABLE IF EXISTS staff_trainings_conducted;
DROP TABLE IF EXISTS dpo_trainings_attended;
DROP TABLE IF EXISTS training_awareness;
DROP TABLE IF EXISTS compliance_policy_details;
DROP TABLE IF EXISTS compliance_policies;
DROP TABLE IF EXISTS compliance_dpo_team_members;
DROP TABLE IF EXISTS compliance_dpo;
DROP TABLE IF EXISTS compliance_pdpo_registration;
DROP TABLE IF EXISTS compliance;

DROP TYPE IF EXISTS audit_category_type_enum;
DROP TYPE IF EXISTS breach_type_enum;
DROP TYPE IF EXISTS senior_management_meeting_frequency_type;
-- +goose StatementEnd