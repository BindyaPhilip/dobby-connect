-- +goose Up
-- +goose StatementBegin
INSERT INTO data_collections (id, name, description, options, status, selection_type)
VALUES
    (gen_random_uuid(), UPPER('Source of Data (Choose all that Apply)'), NULL, '["EMPLOYEES","CUSTOMERS","VENDORS","PARTNERS"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Personal Data to be Processed'), NULL, '["NAME","NATIONALITY","AGE","ADDRESS","PHONE NUMBER","EMAIL ADDRESS"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Individual''s Commercial Information'), NULL, '["RECORDS OF PERSONAL PROPERTY","PURCHASING HABITS","FINANCIAL INFORMATION","CREDIT HISTORY"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Sensory Data'), NULL, '["AUDIO","VIDEO","IMAGES"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Internet or Similar Network Activity'), NULL, '["BROWSING HISTORY","SEARCH HISTORY","INTERNET PROTOCOL","COOKIES AND TRACKING"]', 'ACTIVE', 'single'),
    (gen_random_uuid(), UPPER('Geolocation Data'), NULL, '["GEOLOCATION DATA"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Education Information'), NULL, '["EDUCATION QUALIFICATIONS"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Professional or Employment Related Information'), NULL, '["PROFESSIONAL ASSOCIATION MEMBERSHIP DETAILS"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Inferences Drawn from Other Personal Data to Create Individual Profiles'), NULL, '["CHARACTERISTICS"]', 'ACTIVE', 'multiple'),
    (gen_random_uuid(), UPPER('Special Personal Data'), NULL, '["POLITICAL OPINION","RACIAL OR ETHNIC ORIGIN"]', 'ACTIVE', 'single');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_collections
WHERE UPPER(name) IN (
                      UPPER('Source of Data (Choose all that Apply)'),
                      UPPER('Personal Data to be Processed'),
                      UPPER('Individual''s Commercial Information'),
                      UPPER('Sensory Data'),
                      UPPER('Internet or Similar Network Activity'),
                      UPPER('Geolocation Data'),
                      UPPER('Education Information'),
                      UPPER('Professional or Employment Related Information'),
                      UPPER('Inferences Drawn from Other Personal Data to Create Individual Profiles'),
                      UPPER('Special Personal Data')
    );
-- +goose StatementEnd
