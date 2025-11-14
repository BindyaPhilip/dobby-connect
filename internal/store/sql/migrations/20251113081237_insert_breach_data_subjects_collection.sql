-- +goose Up
-- +goose StatementBegin
INSERT INTO data_collections (id, name, description, options, status, selection_type, scope)
VALUES (
           gen_random_uuid(),
           UPPER('Breach Data Subjects'),
           'Categories of individuals whose personal data was affected by the breach',
           '["Customers", "Employees", "Minors", "Vulnerable individuals", "Other"]',
           'ACTIVE',
           'multiple',
           'BREACHES'
       );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_collections
WHERE UPPER(name) = UPPER('Breach Data Subjects')
  AND scope = 'BREACHES';
-- +goose StatementEnd
