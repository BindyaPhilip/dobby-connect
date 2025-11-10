-- +goose Up
-- +goose StatementBegin
INSERT INTO professional_memberships (name, description, status) VALUES
                                                                     ('IAPP', 'International Association of Privacy Professionals', 'ACTIVE'),
                                                                     ('Uganda Law Society', 'Professional association of lawyers in Uganda', 'ACTIVE'),
                                                                     ('ACCA', 'Association of Chartered Certified Accountants', 'ACTIVE'),
                                                                     ('IEEE', 'Institute of Electrical and Electronics Engineers', 'ACTIVE'),
                                                                     ('ISACA', 'Information Systems Audit and Control Association', 'ACTIVE'),
                                                                     ('Chartered Institute of Marketing (CIM)', 'Professional marketing association', 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM professional_memberships
WHERE name IN (
               'IAPP',
               'Uganda Law Society',
               'ACCA',
               'IEEE',
               'ISACA',
               'Chartered Institute of Marketing (CIM)'
    );
-- +goose StatementEnd