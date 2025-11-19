-- +goose Up
-- +goose StatementBegin
CREATE TABLE remedial_action_plan(
                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                             compliance_id UUID NOT NULL references complaince(id) ON DELETE CASCADE,
                             application_id UUID NOT NULL,
                             description VARCHAR(200) NOT NULL,
                             file_name VARCHAR(200) NOT NULL,
                             created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
                             updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
                             CONSTRAINT uk_remedial_action_application_id UNIQUE (application_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS remedial_action_plan;
-- +goose StatementEnd


