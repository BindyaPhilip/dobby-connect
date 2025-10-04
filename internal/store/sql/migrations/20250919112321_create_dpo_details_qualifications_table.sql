-- +goose Up
-- +goose StatementBegin
CREATE TABLE dpo_detail_qualifications (
                                           dpo_detail_id UUID NOT NULL REFERENCES dpo_details(id) ON DELETE CASCADE ON UPDATE CASCADE,
                                           professional_qualification_id UUID NOT NULL REFERENCES professional_qualifications(id) ON DELETE RESTRICT ON UPDATE CASCADE,
                                           assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                                           PRIMARY KEY (dpo_detail_id, professional_qualification_id)
);

-- Indexes for performance
CREATE INDEX idx_ddq_dpo_detail_id ON dpo_detail_qualifications(dpo_detail_id);
CREATE INDEX idx_ddq_professional_qualification_id ON dpo_detail_qualifications(professional_qualification_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS dpo_detail_qualifications;
-- +goose StatementEnd