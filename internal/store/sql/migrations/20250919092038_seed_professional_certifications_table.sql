-- +goose Up
-- +goose StatementBegin
INSERT INTO professional_certifications (name, description, status,position)
VALUES ('Certified Information Privacy Professional/Europe',
        'Certified Information Privacy Professional/Europe – expertise in European privacy regulations', 'ACTIVE', 1),
       ('Certified Information Privacy Manager',
        'Certified Information Privacy Manager – expertise in managing privacy programs', 'ACTIVE',2),
       ('Certified Information Privacy Technologist',
        'Certified Information Privacy Technologist – expertise in implementing privacy in technology', 'ACTIVE',3),
       ('Certified Public Accountant (CPA)',
        'Certification for accountants demonstrating expertise in accounting and auditing', 'ACTIVE',4),
       ('Chartered Financial Analyst (CFA)', 'Global certification for investment and financial analysis professionals',
        'ACTIVE',5),
       ('Project Management Professional (PMP)', 'Industry-recognized certification for project managers', 'ACTIVE',6),
       ('Certified Information Systems Auditor',
        'Certification for professionals auditing, controlling, monitoring, and assessing IT systems', 'ACTIVE', 7),
       ('Certified Information Security Manager',
        'Certification for managing, designing, and overseeing an enterprise’s information security program', 'ACTIVE', 8),
       ('AWS Certified Solutions Architect',
        'Credential for expertise in designing distributed applications and systems on AWS', 'ACTIVE', 9),
       ('Cisco Certified Network Professional (CCNP)',
        'Certification for network engineers working with Cisco technologies', 'ACTIVE', 10),
       ('Certified Ethical Hacker (CEH)',
        'Certification demonstrating skills in ethical hacking and penetration testing', 'ACTIVE', 11);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
TRUNCATE TABLE professional_certifications;
-- +goose StatementEnd