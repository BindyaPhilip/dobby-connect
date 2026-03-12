-- +goose Up
ALTER TABLE professional_certifications ADD COLUMN IF NOT EXISTS position BIGINT default 0;

UPDATE professional_certifications SET position = CASE name
  WHEN 'Certified Information Privacy Professional/Europe' THEN 1
  WHEN 'Certified Information Privacy Manager' THEN 2
  WHEN 'Certified Information Privacy Technologist' THEN 3
  WHEN 'Certified Public Accountant (CPA)' THEN 4
  WHEN 'Chartered Financial Analyst (CFA)' THEN 5
  WHEN 'Project Management Professional (PMP)' THEN 6
  WHEN 'Certified Information Systems Auditor' THEN 7
  WHEN 'Certified Information Security Manager' THEN 8
  WHEN 'AWS Certified Solutions Architect' THEN 9
  WHEN 'Cisco Certified Network Professional (CCNP)' THEN 10
  WHEN 'Certified Ethical Hacker (CEH)' THEN 11
  ELSE 0
END;

-- +goose Down
ALTER TABLE professional_certifications DROP COLUMN IF EXISTS position;