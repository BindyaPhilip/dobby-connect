-- +goose Up
-- +goose StatementBegin
CREATE TABLE adequacy_assessment_sections (
                                              id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                              description TEXT NOT NULL,
                                              position BIGINT NOT NULL,
                                              status      VARCHAR(8)   NOT NULL
                                                  CHECK (status IN ('ACTIVE', 'INACTIVE')),
                                              created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                              updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE adequacy_assessment (
                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                     application_id UUID NOT NULL
                                         REFERENCES applications(id) ON DELETE CASCADE ON UPDATE CASCADE,
                                     registry_id UUID NOT NULL
                                         REFERENCES registry(id) ON DELETE CASCADE,
                                     created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                     updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                     CONSTRAINT uq_adequacy_assessment_app_id UNIQUE (application_id)
);

CREATE TABLE adequacy_assessment_compliance_requirement (
                                                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                            adequacy_assessment_id UUID NOT NULL
                                                                REFERENCES adequacy_assessment(id) ON DELETE CASCADE,
                                                            section_id UUID NOT NULL
                                                                REFERENCES adequacy_assessment_sections(id),
                                                            applicable_section_ugandan_law TEXT NOT NULL,
                                                            applicable_section_target_country_law TEXT NOT NULL,
                                                            detailed_compliance_analysis TEXT NOT NULL,
                                                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE adequacy_assessment_due_diligence (
                                                   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                   adequacy_assessment_id UUID NOT NULL UNIQUE
                                                       REFERENCES adequacy_assessment(id) ON DELETE CASCADE,
                                                   is_registered BOOLEAN NOT NULL,
                                                   has_reviewed_document_policies BOOLEAN NOT NULL,
                                                   has_investigated_media_reports BOOLEAN NOT NULL,
                                                   has_certifications BOOLEAN NOT NULL,
                                                   created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                                   updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE adequacy_assessment_sections;
DROP TABLE adequacy_assessment;
DROP TABLE adequacy_assessment_compliance_requirement;
DROP TABLE adequacy_assessment_due_diligence;
-- +goose StatementEnd
