-- +goose Up
-- +goose StatementBegin
INSERT INTO breach_consequence_scales (value, name, description)
VALUES
    (1, 'NEGLIGIBLE', 'It seems almost impossible to identify people using data concerning them (e.g., identify someone in a population by knowing only their first name).'),
    (2, 'LIMITED', 'It seems difficult to identify people using data concerning them, although possible in certain cases (e.g., by knowing their name and first name).'),
    (3, 'SIGNIFICANT', 'It seems relatively easy to identify people using data concerning them (e.g., by knowing their name, first name, and date of birth).'),
    (4, 'MAXIMUM', 'It seems extremely easy to identify people using data concerning them (e.g., by knowing their name, first name, date of birth, and address) or it involves special categories of data such as religious beliefs, political opinions, sexual life, financial or health records.');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM breach_consequence_scales WHERE value BETWEEN 1 AND 4;
-- +goose StatementEnd
