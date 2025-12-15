-- +goose Up
-- +goose StatementBegin
CREATE TABLE data_protection_impact_assessment
(
    id                               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id                   UUID                           NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    processing_activity_description  TEXT                           NOT NULL,
    processing_activity_purpose      TEXT                           NOT NULL,
    processing_activity_legal_basis  TEXT                           NOT NULL,
    data_collected_secondary_purpose TEXT                           NOT NULL,
    secondary_processing_legal_basis TEXT                           NOT NULL,
    function_creep_prevention        TEXT                           NOT NULL,
    individual_processing_benefits   TEXT                           NOT NULL,
    company_processing_benefits      TEXT                           NOT NULL,
    created_at                       TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    updated_at                       TIMESTAMPTZ      DEFAULT NOW() NOT NULL,

    CONSTRAINT uq_dpia_application_id UNIQUE (application_id)
);

CREATE TABLE dpia_privacy_questions
(
    id                 UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id            UUID         NOT NULL UNIQUE REFERENCES data_protection_impact_assessment (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    data_collection_id UUID         NOT NULL REFERENCES data_collections (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    name               VARCHAR(255) NOT NULL,
    options            JSONB        NOT NULL,
    dpia_place TEXT,
    created_at         TIMESTAMP    NOT NULL DEFAULT now(),
    updated_at         TIMESTAMP    NOT NULL DEFAULT now(),
    UNIQUE (dpia_id, data_collection_id)
);

CREATE TABLE dpia_processing_scope
(
    id                 UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id            UUID         NOT NULL UNIQUE REFERENCES data_protection_impact_assessment (id)
        ON DELETE CASCADE ON UPDATE CASCADE,


    created_at         TIMESTAMP    NOT NULL DEFAULT now(),
    updated_at         TIMESTAMP    NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX idx_rcd_dpia_id ON dpia_privacy_questions (dpia_id);
CREATE INDEX idx_rcd_data_collection_id ON dpia_privacy_questions (data_collection_id);
CREATE INDEX idx_rcd_name ON dpia_privacy_questions (name);

CREATE TABLE dpia_privacy_assessment
(
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    dpia_id    UUID NOT NULL UNIQUE REFERENCES data_protection_impact_assessment (id) ON DELETE CASCADE ON UPDATE CASCADE,

    created_at TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    updated_at TIMESTAMPTZ      DEFAULT NOW() NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
