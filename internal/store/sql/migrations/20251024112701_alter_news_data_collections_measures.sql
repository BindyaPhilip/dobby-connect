-- +goose Up
-- +goose StatementBegin
UPDATE data_collections SET scope='SECURITY_MEASURES' where scope='PHYSICAL_SECURITY_MEASURES';
UPDATE data_collections SET scope='PERSONAL' where scope='ALL';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
