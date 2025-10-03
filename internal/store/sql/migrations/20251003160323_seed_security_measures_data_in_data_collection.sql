-- +goose Up
-- +goose StatementBegin
INSERT INTO data_collections (id, name, description, options, status, selection_type, scope)
VALUES
    (gen_random_uuid(), UPPER('Security Measures (Select all applicable) '), NULL, '["LOGICAL","PHYSICAL","BOTH"]', 'ACTIVE', 'multiple','SECURITY_MEASURES'),
    (gen_random_uuid(), UPPER('Physical Security Measures (Select all applicable) '), NULL, '["ACCESS_CONTROL_SYSTEMS","SURVEILLANCE_SYSTEMS","SECURITY_FACILITY_DESIGN","ENVIRONMENTAL_CONTROLS","MULTIPLE_PHYSICAL_MEASURES"]', 'ACTIVE', 'multiple','PHYSICAL_SECURITY_MEASURES');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_collections
WHERE scope IN ('SECURITY_MEASURES','PHYSICAL_SECURITY_MEASURES');
-- +goose StatementEnd
