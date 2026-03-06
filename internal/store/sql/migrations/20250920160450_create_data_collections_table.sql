-- +goose Up
-- +goose StatementBegin
CREATE TABLE data_collections
(
    id             UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    name           VARCHAR(255) NOT NULL UNIQUE,
    description    VARCHAR(500),
    position       BIGINT       NOT NULL default 0,
    scope          VARCHAR(50)  NOT NULL DEFAULT 'PERSONAL',
    options        JSONB        NOT NULL,
    status         VARCHAR(8)   NOT NULL CHECK (status IN ('ACTIVE', 'INACTIVE')),
    selection_type VARCHAR(8)   NOT NULL CHECK (selection_type IN ('single', 'multiple')),
    created_at     TIMESTAMP    NOT NULL DEFAULT now(),
    updated_at     TIMESTAMP    NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX idx_data_collections_status ON data_collections (status);
CREATE INDEX idx_data_collections_selection_type ON data_collections (selection_type);
CREATE INDEX idx_data_collections_scope ON data_collections (scope);
CREATE INDEX idx_data_collections_options ON data_collections USING gin (options jsonb_path_ops);

INSERT INTO data_collections (id, name, description, options, status, selection_type, position, scope)
VALUES (gen_random_uuid(), 'Identifiers', 'Information that directly identifies a person or can be used to distinguish them from others. This includes personal details, official identifiers, contact information, and numbers assigned to an individual by government or financial institutions.', '[
  "First Name",
  "Last Name",
  "Nationality",
  "Marital Status",
  "Email Address",
  "Bank Account Name",
  "National Identification Number",
  "Social Security Number",
  "Driver’s License Number",
  "Date of Birth",
  "Other"
]', 'ACTIVE', 'multiple', 2, 'PERSONAL'),
       (gen_random_uuid(), 'Individual''s Commercial Information', 'Information related to an individual’s ownership of property, financial transactions, and purchasing behavior, including records that show what a person owns, buys, or sells.', '[
         "Purchasing habits",
         "Records of personal property",
         "Other"
       ]', 'ACTIVE', 'multiple', 3, 'PERSONAL'),
       (gen_random_uuid(), 'Sensory Data', 'Information captured through sound or visual recordings, such as images, video footage, or audio recordings that represent a person’s voice, appearance, or actions.', '[
         "Visual data",
         "Audio data",
         "Other"
       ]', 'ACTIVE', 'multiple', 4, 'PERSONAL'),
       (gen_random_uuid(), 'Internet or Similar Network Activity', 'Information generated when a person uses websites, applications, or digital services, including records of online activity, device identifiers, and interaction history.', '[
         "Browsing history",
         "Search history",
         "Internet Protocol (IP) address",
         "Interactions with websites, applications, or advertisements",
         "Other"
       ]', 'ACTIVE', 'multiple', 5, 'PERSONAL'),
       (gen_random_uuid(), 'Geolocation Data', 'Information that reveals the physical location of a device or individual at a specific time, including coordinates or location signals collected from digital systems.', '[
         "GPS data or other geographical data collected from devices or online activity",
         "Other"
       ]', 'ACTIVE', 'multiple', 6, 'PERSONAL'),
       (gen_random_uuid(), 'Education Information','Information relating to an individual’s academic background, qualifications, certifications, and educational achievements.', '[
         "Educational qualifications",
         "Curriculum vitae (CV)",
         "Other"
       ]', 'ACTIVE', 'multiple', 7, 'PERSONAL'),
       (gen_random_uuid(), 'Professional or Employment Related Information', 'Information connected to a person’s work history, professional status, performance records, and participation in professional organizations.', '[
         "Professional association membership",
         "Performance evaluations",
         "Disciplinary actions",
         "Other"
       ]', 'ACTIVE', 'multiple', 8, 'PERSONAL'),
       (gen_random_uuid(), 'Inferences Drawn from Other Personal Data to Create Individual Profiles', 'Information derived from analyzing personal data to describe a person’s behavior, tendencies, characteristics, or patterns.', '[
         "Preferences",
         "Behavior",
         "Aptitude",
         "Characteristics",
         "Attitudes",
         "Psychological trends",
         "Intelligence",
         "Predisposition",
         "Abilities",
         "Other"
       ]', 'ACTIVE', 'multiple', 9, 'PERSONAL'),
       (gen_random_uuid(), 'Special Personal Data', 'Highly sensitive personal information that reveals private aspects of an individual’s identity, beliefs, health, biology, finances, or personal life.', '[
         "Racial or ethnic origin",
         "Genetic data",
         "Health status or medical records",
         "Political opinion",
         "Biometric data",
         "Sexual life details",
         "Religious or philosophical beliefs",
         "Financial information",
         "Trade union membership",
         "Other"
       ]', 'ACTIVE', 'multiple', 10, 'PERSONAL'),
       (gen_random_uuid(), 'Technical measures', 'Technology-based protections that secure data within systems, networks, and storage by preventing unauthorized access, loss, or alteration during processing, transmission, and storage.', '[
         "Network Security & Firewalls",
         "Data Security Systems",
         "Data Loss Prevention Solutions",
         "Data Recovery Systems",
         "Data Encryption",
         "Audit Trail and Logging",
         "Data Access Authorization & Authentication",
         "Data Minimization",
         "Access controls",
         "Other"
       ]', 'ACTIVE', 'multiple', 1, 'SECURITY_MEASURES'),
       (gen_random_uuid(), 'Organizational Measures', 'Administrative controls and internal procedures that govern how data is handled, ensuring consistent, responsible, and secure management across the organization.', '[
         "Data Retention Policies",
         "Data Protection Policies",
         "Remediation and Incidence Response Systems",
         "Specialized Trainings",
         "Publicity of Data Subject Rights",
         "Active Grievance Redress Mechanism",
         "Cookie Consent",
         "DPO Designation",
         "Regular Security Audits",
         "Vendor and Third-Party Management",
         "Data Privacy Impact Assessments (DPIAs)",
         "Other"
       ]', 'ACTIVE', 'multiple', 2, 'SECURITY_MEASURES'),
       (gen_random_uuid(), 'Logical Security Measures', 'Digital access controls that regulate user authentication, permissions, and monitoring to ensure only authorized interactions with data occur.', '[
         "Data encryption (at rest and in transit)",
         "Multi-factor authentication",
         "Regular security updates",
         "Access logging and monitoring",
         "Other"
       ]', 'ACTIVE', 'multiple', 3, 'SECURITY_MEASURES'),
       (gen_random_uuid(), 'Reason/Purpose for collecting the Data', NULL, '[
         "Consent",
         "Public Task",
         "Legitimate Interest",
         "Contract Performance",
         "Education Services",
         "Healthcare Services",
         "Parental Consent",
         "Necessary to comply with the law",
         "Other"
       ]', 'ACTIVE', 'multiple', 1  , 'CHILDREN');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_data_collections_options;
DROP INDEX IF EXISTS idx_data_collections_selection_type;
DROP INDEX IF EXISTS idx_data_collections_status;
DROP TABLE IF EXISTS data_collections;
-- +goose StatementEnd