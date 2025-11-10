-- +goose Up
-- +goose StatementBegin
CREATE TABLE dpo_detail_memberships (
                                        dpo_detail_id UUID NOT NULL REFERENCES dpo_details(id) ON DELETE CASCADE ON UPDATE CASCADE,
                                        professional_membership_id UUID NOT NULL REFERENCES professional_memberships(id) ON DELETE RESTRICT ON UPDATE CASCADE,
                                        assigned_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
                                        PRIMARY KEY (dpo_detail_id, professional_membership_id)
);

-- Indexes for performance (optional, helps JOINs)
CREATE INDEX idx_ddm_dpo_detail_id ON dpo_detail_memberships(dpo_detail_id);
CREATE INDEX idx_ddm_professional_membership_id ON dpo_detail_memberships(professional_membership_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS dpo_detail_memberships;
-- +goose StatementEnd