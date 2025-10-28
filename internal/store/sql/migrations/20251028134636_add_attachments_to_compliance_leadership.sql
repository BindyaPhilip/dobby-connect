-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaince_leadership_and_oversight ADD COLUMN performance_appraisal_filename VARCHAR(200);
ALTER TABLE complaince_leadership_and_oversight ADD COLUMN job_description_filename VARCHAR(200);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince_leadership_and_oversight DROP COLUMN performance_appraisal_filename;
ALTER TABLE complaince_leadership_and_oversight DROP COLUMN job_description_filename;
-- +goose StatementEnd
