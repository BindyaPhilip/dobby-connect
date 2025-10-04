-- +goose Up
-- +goose StatementBegin
INSERT INTO data_collections (id, name, description, options, status, selection_type, scope)
VALUES
    (gen_random_uuid(), UPPER('Reason/Purpose for collecting the Data'), NULL, '["HEALTHCARE SERVICES","PARENTAL CONSENT","EDUCATION SERVICE","PUBLIC TASK","VITAL INTERESTS"]', 'ACTIVE', 'single','CHILDREN');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_collections
WHERE UPPER(name) IN (
                      UPPER('Reason/Purpose for collecting the Data')
    );
-- +goose StatementEnd
