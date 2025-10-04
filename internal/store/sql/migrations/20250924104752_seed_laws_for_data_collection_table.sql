-- +goose Up
-- +goose StatementBegin
INSERT INTO laws_for_data_collection (id, name, description, status)
VALUES
    (gen_random_uuid(), UPPER('Data Protection Act 2019'), NULL, 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM laws_for_data_collection
WHERE UPPER(name) IN (
                      UPPER('Data Protection Act 2019')
    );
-- +goose StatementEnd
