-- +goose Up
-- +goose StatementBegin
CREATE TABLE dpo_detail_certifications (
                                           dpo_detail_id UUID NOT NULL REFERENCES dpo_details(id) ON DELETE CASCADE ON UPDATE CASCADE,
                                           professional_certification_id UUID NOT NULL REFERENCES professional_certifications(id) ON DELETE RESTRICT ON UPDATE CASCADE,
                                           assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                                           PRIMARY KEY (dpo_detail_id, professional_certification_id)
);

-- Indexes for performance
CREATE INDEX idx_ddc_dpo_detail_id ON dpo_detail_certifications(dpo_detail_id);
CREATE INDEX idx_ddc_professional_certification_id ON dpo_detail_certifications(professional_certification_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS dpo_detail_certifications;
-- +goose StatementEnd
