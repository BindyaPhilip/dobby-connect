-- +goose Up
-- +goose StatementBegin
DELETE FROM complaint_types
WHERE code NOT IN ('OTHER');

-- Insert updated complaint types
INSERT INTO complaint_types (code, label, is_editable) VALUES
    ('REG_41_COMPLAINT_INFRINGEMENT', 'Regulation 41 – Complaints concerning infringement or violation of the Data Protection and Privacy Act', TRUE),
    ('REG_39_3_INACCURATE_DATA', 'Regulation 39(3) – Complaints concerning inaccurate personal data in possession of the data controller', TRUE),
    ('REG_32_3_INADEQUATE_SECURITY', 'Regulation 32(3) – Complaints concerning the processing of personal data without adequate security measures', TRUE)
    ON CONFLICT (code) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM complaint_types
WHERE code IN (
   'REG_41_COMPLAINT_INFRINGEMENT',
   'REG_39_3_INACCURATE_DATA',
   'REG_32_3_INADEQUATE_SECURITY'
    );
-- +goose StatementEnd
