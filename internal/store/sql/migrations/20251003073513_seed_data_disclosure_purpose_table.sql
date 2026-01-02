-- +goose Up
-- +goose StatementBegin
INSERT INTO data_disclosure_purpose (name) VALUES
                                               ('For tax purposes'),
                                               ('For company registration'),
                                               ('For payment of staff salaries'),
                                               ('For compliance with Government annual audits'),
                                               ('Provident fund for staff'),
                                               ('For provision of medical insurance benefits for staff'),
                                               ('For payment of local service tax'),
                                               ('For verification of academic documents'),
                                               ('For Provision of airtime and data benefits'),
                                               ('For investigation purposes'),
                                               ('For funding and accountability purposes');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_disclosure_purpose
WHERE name IN (
               'For tax purposes',
               'For company registration',
               'For payment of staff salaries',
               'For compliance with Government annual audits',
               'Provident fund for staff',
               'For provision of medical insurance benefits for staff',
               'For payment of local service tax',
               'For verification of academic documents',
               'For Provision of airtime and data benefits',
               'For investigation purposes',
               'For funding and accountability purposes'
    );
-- +goose StatementEnd