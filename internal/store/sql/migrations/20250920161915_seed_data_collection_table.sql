-- +goose Up
-- +goose StatementBegin
INSERT INTO data_collections (id, name, description, options, status, selection_type, position, scope)
VALUES (gen_random_uuid(), 'Source of Data (Choose all that Apply)', NULL, '[
  "EMPLOYEES",
  "CUSTOMERS",
  "VENDORS",
  "PARTNERS"
]', 'ACTIVE', 'multiple', 1, 'PERSONAL'),
       (gen_random_uuid(), 'Personal Data to be Processed', NULL, '[
         "FIRST NAME",
         "LAST NAME",
         "NATIONALITY",
         "MARITAL STATUS",
         "DATE OF BIRTH",
         "ADDRESS",
         "PHONE NUMBER",
         "EMAIL ADDRESS"
       ]', 'ACTIVE', 'multiple', 2, 'PERSONAL'),
       (gen_random_uuid(), 'Individual''s Commercial Information', NULL, '[
         "RECORDS OF PERSONAL PROPERTY",
         "PURCHASING HABITS",
         "FINANCIAL INFORMATION",
         "CREDIT HISTORY"
       ]', 'ACTIVE', 'multiple', 3, 'PERSONAL'),
       (gen_random_uuid(), 'Sensory Data', NULL, '[
         "AUDIO",
         "VIDEO",
         "IMAGES"
       ]', 'ACTIVE', 'multiple', 4, 'PERSONAL'),
       (gen_random_uuid(), 'Internet or Similar Network Activity', NULL, '[
         "BROWSING HISTORY",
         "SEARCH HISTORY",
         "INTERNET PROTOCOL",
         "COOKIES AND TRACKING"
       ]', 'ACTIVE', 'single', 5, 'PERSONAL'),
       (gen_random_uuid(), 'Geolocation Data', NULL, '[
         "GEOLOCATION DATA"
       ]', 'ACTIVE', 'multiple', 6, 'PERSONAL'),
       (gen_random_uuid(), 'Education Information', NULL, '[
         "EDUCATION QUALIFICATIONS"
       ]', 'ACTIVE', 'multiple', 7, 'PERSONAL'),
       (gen_random_uuid(), 'Professional or Employment Related Information', NULL, '[
         "PROFESSIONAL ASSOCIATION MEMBERSHIP DETAILS"
       ]', 'ACTIVE', 'multiple', 8, 'PERSONAL'),
       (gen_random_uuid(), 'Inferences Drawn from Other Personal Data to Create Individual Profiles', NULL, '[
         "CHARACTERISTICS"
       ]', 'ACTIVE', 'multiple', 9, 'PERSONAL'),
       (gen_random_uuid(), 'Special Personal Data', NULL, '[
         "POLITICAL OPINION",
         "RACIAL OR ETHNIC ORIGIN"
       ]', 'ACTIVE', 'single', 10, 'PERSONAL'),
       (gen_random_uuid(), 'Security Measures (Select all applicable) ', NULL, '[
         "LOGICAL",
         "PHYSICAL",
         "BOTH"
       ]', 'ACTIVE', 'multiple', 1, 'SECURITY_MEASURES'),
       (gen_random_uuid(), 'Physical Security Measures (Select all applicable) ', NULL, '[
         "ACCESS_CONTROL_SYSTEMS",
         "SURVEILLANCE_SYSTEMS",
         "SECURITY_FACILITY_DESIGN",
         "ENVIRONMENTAL_CONTROLS",
         "MULTIPLE_PHYSICAL_MEASURES"
       ]', 'ACTIVE', 'multiple', 2, 'SECURITY_MEASURES'),
       (gen_random_uuid(), 'Logical Security Measures', NULL, '[
         "DATA_ENCRYPTION",
         "MULTI_FACTOR_AUTHENTICATION",
         "REGULAR_SECURITY_UPDATES",
         "ACCESS_LOGGING_AND_MONITORING"
       ]', 'ACTIVE', 'multiple', 3, 'SECURITY_MEASURES'),
       (gen_random_uuid(), 'Reason/Purpose for collecting the Data', NULL, '[
         "CONSENT",
         "PUBLIC TASK",
         "LEGITIMATE INTEREST",
         "CONTRACT PERFORMANCE",
         "EDUCATION SERVICES",
         "HEALTHCARE SERVICES",
         "PARENTAL CONSENT",
         "NECESSARY TO COMPLY WITH THE LAW"
       ]', 'ACTIVE', 'multiple', 1, 'CHILDREN'),
       (gen_random_uuid(), 'The Organisation will not', NULL, '[
         "Rectify/correct information it has about me.",
         "Update information it has about me.",
         "Erase/delete inaccurate/incomplete/excessive/irrelevant information it has about me.",
         "Other"
       ]', 'ACTIVE', 'multiple', 1, 'INACCURATE_PERSONAL_DATA'),
    (gen_random_uuid(), 'The Organisation', NULL, '[
  "Is not in the data protection register.",
  "Has no complaint handling system.",
  "Is not transparent about what data it collects and uses.",
  "Keeps contacting me for marketing purposes.",
  "Has lost my personal data.",
  "Has used my personal data without my consent where consent was required.",
  "Has used my personal data in a way I did not expect.",
  "Will not give me details on information it has about me.",
  "Has shared my personal data without my consent.",
  "Has kept my personal data for a longer period than is required.",
  "Has not given me a reason for collecting and using my personal data.",
  "Collects or uses children''s personal data without prior consent of the parent or guardian.",
  "Keeps making automated decisions or profiling me.",
  "Other."
]', 'ACTIVE', 'multiple', 1, 'INFRINGEMENT');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE
FROM data_collections
WHERE scope IN ('PERSONAL', 'CHILDREN', 'SECURITY_MEASURES','INACCURATE_PERSONAL_DATA','INFRINGEMENT');
-- +goose StatementEnd



