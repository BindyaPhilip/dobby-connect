-- +goose Up
-- +goose StatementBegin
INSERT INTO breach_consequence_types (name, description)
VALUES
    ('Has a paper file or equipment lost or stolen',
     'A paper file or equipment containing personal data was lost or stolen.'),

    ('Has a paper or equipment left accessible in an unsecured location',
     'A physical file or equipment containing personal data was left exposed in an unsecured location.'),

    ('Was mail lost or opened before being returned to sender',
     'Postal mail containing personal data was lost or opened before being returned to sender.'),

    ('Was hacking, malware, ransomware and or phishing involved',
     'A security incident involving hacking, malware, ransomware, or phishing occurred.'),

    ('Was equipment containing personal data disposed without secure erasure',
     'Equipment containing personal data was disposed of without secure data wiping.'),

    ('Was data from the wrong person displayed on the customer portal',
     'Data belonging to the wrong individual was displayed on the customer portal.'),

    ('Has an email with personal data been wrongly sent to a number of known recipients',
     'An email containing personal data was sent to unintended known recipients.'),

    ('Has some customers been able to access other customers accounts in an online service',
     'Customers were able to access the accounts or data of other customers in an online platform.'),

    ('Has data been published on a social media page',
     'Personal data was published on a social media page.')
    ON CONFLICT (name) DO NOTHING;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DELETE FROM breach_consequence_types
WHERE name IN (
               'Has a paper file or equipment lost or stolen',
               'Has a paper or equipment left accessible in an unsecured location',
               'Was mail lost or opened before being returned to sender',
               'Was hacking, malware, ransomware and or phishing involved',
               'Was equipment containing personal data disposed without secure erasure',
               'Was data from the wrong person displayed on the customer portal',
               'Has an email with personal data been wrongly sent to a number of known recipients',
               'Has some customers been able to access other customers accounts in an online service',
               'Has data been published on a social media page'
    );
-- +goose StatementEnd

