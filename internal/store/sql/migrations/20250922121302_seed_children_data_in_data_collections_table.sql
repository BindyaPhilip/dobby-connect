-- +goose Up
-- +goose StatementBegin
INSERT INTO data_collections (id, name, description, options, status, selection_type,position, scope)
VALUES
    (gen_random_uuid(), 'Reason/Purpose for collecting the Data', NULL, '["CONSENT","PUBLIC TASK","LEGITIMATE INTEREST","PUBLIC TASK","VITAL INTERESTS","CONTRACT PERFORMANCE","EDUCATION SERVICES","HEALTHCARE SERVICES","PARENTAL CONSENT","NECESSARY TO COMPLY WITH THE LAW"]', 'ACTIVE', 'multiple',1,'CHILDREN');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_collections
WHERE UPPER(name) IN (
                      UPPER('Reason/Purpose for collecting the Data')
    );
-- +goose StatementEnd
