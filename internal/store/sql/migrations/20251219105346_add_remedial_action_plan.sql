-- +goose Up
-- +goose StatementBegin

CREATE TABLE remedial_action_plan
(
    id             UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    application_id UUID                                   NOT NULL references applications(id),
    registry_id UUID                                   NOT NULL references registry(id),
    application_type application_type NOT NULL,
    description    TEXT                                   NOT NULL,
    file_name      VARCHAR(200)                           NOT NULL,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT uk_remedial_action_application_id UNIQUE (application_id)
);

CREATE TABLE compliance_remedial_action_plan
(
    id                      UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    remedial_action_plan_id UUID                                   NOT NULL references remedial_action_plan (id) ON DELETE CASCADE,
    compliance_id           UUID                                   NOT NULL references compliance (id) ON DELETE CASCADE,
    created_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT ut_compliance_remedial_action UNIQUE (remedial_action_plan_id, compliance_id)
);

CREATE TABLE dpia_remedial_action_plan
(
    id                      UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    remedial_action_plan_id UUID                                   NOT NULL references remedial_action_plan (id) ON DELETE CASCADE,
    dpia_id                 UUID                                   NOT NULL references data_protection_impact_assessment (id) ON DELETE CASCADE,
    created_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT ut_dpia_remedial_action UNIQUE (remedial_action_plan_id, dpia_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS remedial_action_plan;
DROP TABLE IF EXISTS compliance_remedial_action_plan;
DROP TABLE IF EXISTS dpia_remedial_action_plan;
-- +goose StatementEnd


