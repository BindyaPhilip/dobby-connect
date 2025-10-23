-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaince_leadership_and_oversight ADD COLUMN has_performance_appraisal BOOLEAN DEFAULT true NOT NULL;
ALTER TABLE complaince_leadership_and_oversight ADD COLUMN has_job_description BOOLEAN DEFAULT true NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince_leadership_and_oversight DROP COLUMN has_performance_appraisal;
ALTER TABLE complaince_leadership_and_oversight DROP COLUMN has_job_description;
-- +goose StatementEnd