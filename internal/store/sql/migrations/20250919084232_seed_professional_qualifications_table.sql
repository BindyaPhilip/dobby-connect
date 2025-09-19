-- +goose Up
-- +goose StatementBegin
INSERT INTO professional_qualifications (id, name, description, status)
VALUES
    (gen_random_uuid(), 'Certified Public Accountant (CPA)', 'Professional accounting certification', 'ACTIVE'),
    (gen_random_uuid(), 'Chartered Financial Analyst (CFA)', 'Credential for investment and finance professionals', 'ACTIVE'),
    (gen_random_uuid(), 'Project Management Professional (PMP)', 'Certification for project managers', 'ACTIVE'),
    (gen_random_uuid(), 'Certified Information Systems Auditor (CISA)', 'Certification for IT auditors', 'ACTIVE'),
    (gen_random_uuid(), 'Certified Information Security Manager (CISM)', 'Credential for information security managers', 'ACTIVE'),
    (gen_random_uuid(), 'Doctor of Philosophy (PhD)', 'Doctoral-level academic degree', 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM professional_qualifications
WHERE name IN (
               'Certified Public Accountant (CPA)',
               'Chartered Financial Analyst (CFA)',
               'Project Management Professional (PMP)',
               'Certified Information Systems Auditor (CISA)',
               'Certified Information Security Manager (CISM)',
               'Doctor of Philosophy (PhD)'
    );
-- +goose StatementEnd