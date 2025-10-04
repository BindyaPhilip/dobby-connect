-- +goose Up
-- +goose StatementBegin
INSERT INTO professional_certifications (name, description, status) VALUES
                                                                        ('Certified Public Accountant (CPA)', 'Certification for accountants demonstrating expertise in accounting and auditing', 'ACTIVE'),
                                                                        ('Chartered Financial Analyst (CFA)', 'Global certification for investment and financial analysis professionals', 'ACTIVE'),
                                                                        ('Project Management Professional (PMP)', 'Industry-recognized certification for project managers', 'ACTIVE'),
                                                                        ('Certified Information Systems Auditor (CISA)', 'Certification for professionals auditing, controlling, monitoring, and assessing IT systems', 'ACTIVE'),
                                                                        ('Certified Information Security Manager (CISM)', 'Certification for managing, designing, and overseeing an enterprise’s information security program', 'ACTIVE'),
                                                                        ('AWS Certified Solutions Architect', 'Credential for expertise in designing distributed applications and systems on AWS', 'ACTIVE'),
                                                                        ('Cisco Certified Network Professional (CCNP)', 'Certification for network engineers working with Cisco technologies', 'ACTIVE'),
                                                                        ('Certified Ethical Hacker (CEH)', 'Certification demonstrating skills in ethical hacking and penetration testing', 'ACTIVE'),
                                                                        ('CIPP/E', 'Certified Information Privacy Professional/Europe – expertise in European privacy regulations', 'ACTIVE'),
                                                                        ('CIPM', 'Certified Information Privacy Manager – expertise in managing privacy programs', 'ACTIVE'),
                                                                        ('CIPT', 'Certified Information Privacy Technologist – expertise in implementing privacy in technology', 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM professional_certifications
WHERE name IN (
               'Certified Public Accountant (CPA)',
               'Chartered Financial Analyst (CFA)',
               'Project Management Professional (PMP)',
               'Certified Information Systems Auditor (CISA)',
               'Certified Information Security Manager (CISM)',
               'AWS Certified Solutions Architect',
               'Cisco Certified Network Professional (CCNP)',
               'Certified Ethical Hacker (CEH)',
               'CIPP/E',
               'CIPM',
               'CIPT'
    );
-- +goose StatementEnd