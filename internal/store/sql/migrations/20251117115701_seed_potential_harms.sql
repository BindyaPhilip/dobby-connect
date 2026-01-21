-- +goose Up
-- +goose StatementBegin
INSERT INTO potential_harms (name, description, scale) VALUES
                                                           ('Loss of time', 'Loss of time in repeating formalities or waiting for them to be fulfilled.', 1),
                                                           ('Unsolicited mail', 'Receipt of unsolicited mail (e.g. spam).', 1),
                                                           ('Targeted advertising reuse', 'Reuse of data published on websites for targeted advertising (e.g. social networks).', 1),
                                                           ('Mere annoyance', 'Mere annoyance caused by information received or requested.', 1),
                                                           ('Privacy discomfort', 'Feeling of invasion of privacy without real or objective harm.', 1),
                                                           ('Commercial intrusion', 'Feeling of invasion of privacy due to commercial intrusion.', 1),
                                                           ('Unexpected costs', 'Unanticipated payments or additional costs such as erroneous fines or bank charges.', 2),
                                                           ('Service denial', 'Denial of access to administrative or commercial services.', 2),
                                                           ('Reputational mailings', 'Receipt of unsolicited targeted mailings damaging reputation.', 2),
                                                           ('Minor psychological harm', 'Minor but objective psychological ailments such as defamation.', 2),
                                                           ('Reversible privacy harm', 'Feeling of invasion of privacy without irreversible damage.', 2),
                                                           ('Online intimidation', 'Intimidation or harassment on social networks.', 2),
                                                           ('Sensitive targeted ads', 'Targeted advertising related to private aspects meant to remain confidential.', 2),
                                                           ('Financial fraud loss', 'Financial loss resulting from fraud such as phishing.', 3),
                                                           ('Loss of customer data', 'Loss of customer personal data.', 3),
                                                           ('Fundamental rights violation', 'Violation of fundamental rights such as discrimination or freedom of expression.', 3),
                                                           ('Irreversible privacy harm', 'Feeling of invasion of privacy with irreversible damage.', 3),
                                                           ('Lost opportunities', 'Targeted and non-recurring lost opportunities (e.g. employment, education).', 3),
                                                           ('Property damage', 'Damage to property.', 3),
                                                           ('Inability to work', 'Inability to work as a result of the breach.', 4),
                                                           ('Inability to relocate', 'Inability to relocate.', 4),
                                                           ('Loss of legal evidence', 'Loss of evidence in the context of litigation.', 4),
                                                           ('Loss of vital infrastructure', 'Loss of access to vital infrastructure such as water or electricity.', 4),
                                                           ('Severe financial risk', 'Severe or systemic financial risk.', 4),
                                                           ('Long-term psychological harm', 'Long-term or permanent psychological ailments.', 4),
                                                           ('Abduction risk', 'Risk or occurrence of abduction.', 4),
                                                           ('Loss of legal autonomy', 'Change of administrative status or loss of legal autonomy.', 4),
                                                           ('Mass data subject impact', 'A significant number of data subjects affected.', 4);


-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DELETE FROM potential_harms
WHERE name IN (
               'Loss of time in repeating formalities or waiting for them to be fulfilled.',
               'Receipt of unsolicited mail e.g. spams.',
               'Reuse of data published on websites for the purpose of targeted advertising information to social networks.',
               'Mere annoyance caused by information received or requested.',
               'Feeling of invasion of privacy without real or objective harm e.g. commercial intrusion.',
               'Unanticipated payments e.g. fines imposed erroneously, additional costs e.g. bank charges, defaults.',
               'Denial of access to administrative services or commercial services.',
               'Receipt of unsolicited targeted mailings likely to damage the reputation of data subjects.',
               'Minor but objective psychological ailments e.g. defamation, reputation.',
               'Feeling of invasion of privacy without irreversible damage.',
               'Intimidation on social networks.',
               'Targeted online advertising on a private aspect that the individual wanted to keep confidential e.g. pregnancy advertising, drug treatment.',
               'Financial loss as a result of a fraud e.g. after an attempted phishing.',
               'Loss of customer data.'
    );
-- +goose StatementEnd

