-- +goose Up
-- +goose StatementBegin
INSERT INTO data_collections (id, name, description, options, status, selection_type,position, scope)
VALUES
    (gen_random_uuid(), 'Source of Data (Choose all that Apply)', NULL, '["EMPLOYEES","CUSTOMERS","VENDORS","PARTNERS"]', 'ACTIVE', 'multiple',1, 'PERSONAL'),
    (gen_random_uuid(), 'Personal Data to be Processed', NULL, '["NAME","NATIONALITY","AGE","ADDRESS","PHONE NUMBER","EMAIL ADDRESS"]', 'ACTIVE', 'multiple',2, 'PERSONAL'),
    (gen_random_uuid(), 'Individual''s Commercial Information', NULL, '["RECORDS OF PERSONAL PROPERTY","PURCHASING HABITS","FINANCIAL INFORMATION","CREDIT HISTORY"]', 'ACTIVE', 'multiple',3, 'PERSONAL'),
    (gen_random_uuid(), 'Sensory Data', NULL, '["AUDIO","VIDEO","IMAGES"]', 'ACTIVE', 'multiple', 4, 'PERSONAL'),
    (gen_random_uuid(), 'Internet or Similar Network Activity', NULL, '["BROWSING HISTORY","SEARCH HISTORY","INTERNET PROTOCOL","COOKIES AND TRACKING"]', 'ACTIVE', 'single',5, 'PERSONAL'),
    (gen_random_uuid(), 'Geolocation Data', NULL, '["GEOLOCATION DATA"]', 'ACTIVE', 'multiple', 6, 'PERSONAL'),
    (gen_random_uuid(), 'Education Information', NULL, '["EDUCATION QUALIFICATIONS"]', 'ACTIVE', 'multiple', 7, 'PERSONAL'),
    (gen_random_uuid(), 'Professional or Employment Related Information', NULL, '["PROFESSIONAL ASSOCIATION MEMBERSHIP DETAILS"]', 'ACTIVE', 'multiple', 8, 'PERSONAL'),
    (gen_random_uuid(), 'Inferences Drawn from Other Personal Data to Create Individual Profiles', NULL, '["CHARACTERISTICS"]', 'ACTIVE', 'multiple', 9, 'PERSONAL'),
    (gen_random_uuid(), 'Special Personal Data', NULL, '["POLITICAL OPINION","RACIAL OR ETHNIC ORIGIN"]', 'ACTIVE', 'single', 10, 'PERSONAL');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_collections
WHERE name IN (
                      'Source of Data (Choose all that Apply',
                      'Personal Data to be Processed',
                      'Individual''s Commercial Information',
                      'Sensory Data',
                      'Internet or Similar Network Activity',
                      'Geolocation Data',
                      'Education Information',
                      'Professional or Employment Related Information',
                      'Inferences Drawn from Other Personal Data to Create Individual Profiles',
                      'Special Personal Data'
    );
-- +goose StatementEnd
