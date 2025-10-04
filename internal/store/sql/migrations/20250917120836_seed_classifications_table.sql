-- +goose Up
-- +goose StatementBegin
-- Top-level classifications
INSERT INTO classifications (id, description, status, code, parent_id, created_at, updated_at)
VALUES
    (gen_random_uuid(), 'Finance', 'ACTIVE', 'FIN', NULL, NOW(), NOW()),
    (gen_random_uuid(), 'Human Resources', 'ACTIVE', 'HR', NULL, NOW(), NOW()),
    (gen_random_uuid(), 'IT', 'ACTIVE', 'IT', NULL, NOW(), NOW()),
    (gen_random_uuid(), 'Operations', 'ACTIVE', 'OPS', NULL, NOW(), NOW());
-- +goose StatementEnd

-- +goose StatementBegin
-- Sub-classifications with parent_id set
INSERT INTO classifications (id, description, status, code, parent_id, created_at, updated_at)
VALUES
    (gen_random_uuid(), 'Payroll', 'ACTIVE', 'FIN_PAY', (SELECT id FROM classifications WHERE code='FIN'), NOW(), NOW()),
    (gen_random_uuid(), 'Recruitment', 'ACTIVE', 'HR_REC', (SELECT id FROM classifications WHERE code='HR'), NOW(), NOW()),
    (gen_random_uuid(), 'Training', 'ACTIVE', 'HR_TRN', (SELECT id FROM classifications WHERE code='HR'), NOW(), NOW()),
    (gen_random_uuid(), 'Network', 'ACTIVE', 'IT_NET', (SELECT id FROM classifications WHERE code='IT'), NOW(), NOW()),
    (gen_random_uuid(), 'Support', 'ACTIVE', 'IT_SUP', (SELECT id FROM classifications WHERE code='IT'), NOW(), NOW()),
    (gen_random_uuid(), 'Logistics', 'ACTIVE', 'OPS_LOG', (SELECT id FROM classifications WHERE code='OPS'), NOW(), NOW());
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM classifications
WHERE code IN ('FIN','HR','IT','OPS','FIN_PAY','HR_REC','HR_TRN','IT_NET','IT_SUP','OPS_LOG');
-- +goose StatementEnd