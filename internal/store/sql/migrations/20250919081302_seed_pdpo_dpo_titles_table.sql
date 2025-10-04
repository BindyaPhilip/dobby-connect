-- +goose Up
-- +goose StatementBegin
INSERT INTO pdpo_dpo_titles (id, name, description, status)
VALUES
    (gen_random_uuid(), 'Chief Executive Officer (CEO)', 'Top executive responsible for overall operations and strategy', 'ACTIVE'),
    (gen_random_uuid(), 'Director', 'Member of the board responsible for governance and oversight', 'ACTIVE'),
    (gen_random_uuid(), 'Legal /Compliance Officer', 'Ensures the organization complies with laws and regulations', 'ACTIVE'),
    (gen_random_uuid(), 'Company Secretary', 'Responsible for company records, governance and board administration', 'ACTIVE'),
    (gen_random_uuid(), 'Administrator', 'Manages administrative tasks and office operations', 'ACTIVE'),
    (gen_random_uuid(), 'Executive Assistant', 'Supports executives with scheduling, communication and coordination', 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM pdpo_dpo_titles
WHERE name IN (
               'Chief Executive Officer (CEO)',
               'Director',
               'Legal /Compliance Officer',
               'Company Secretary',
               'Administrator',
               'Executive Assistant'
    );
-- +goose StatementEnd