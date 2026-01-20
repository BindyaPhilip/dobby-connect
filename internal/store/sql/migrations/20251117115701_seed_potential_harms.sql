-- +goose Up
-- +goose StatementBegin
INSERT INTO potential_harms (name, description, scale)
VALUES
    ('Loss of time in repeating formalities or waiting for them to be fulfilled.',
     'The data subject experiences wasted time due to having to repeat procedures or wait for processes to be completed.', 1),

    ('Receipt of unsolicited mail e.g. spams.',
     'The data subject receives unsolicited emails or spam messages.', 1),

    ('Reuse of data published on websites for the purpose of targeted advertising information to social networks.',
     'Personal data posted online is reused for targeted advertising or profiling on social networks.', 1),

    ('Mere annoyance caused by information received or requested.',
     'The data subject feels annoyed or bothered by unwanted communications or information requests.', 1),

    ('Feeling of invasion of privacy without real or objective harm e.g. commercial intrusion.',
     'A perceived intrusion into privacy, even when no measurable damage has occurred.', 1),

    ('Unanticipated payments e.g. fines imposed erroneously, additional costs e.g. bank charges, defaults.',
     'Unexpected financial charges or fines due to incorrect or unauthorized data use.',1),

    ('Denial of access to administrative services or commercial services.',
     'The data subject is denied access to essential administrative or commercial services.', 1),

    ('Receipt of unsolicited targeted mailings likely to damage the reputation of data subjects.',
     'Personalized unsolicited messages are sent that could negatively affect the data subject’s reputation.', 1),

    ('Minor but objective psychological ailments e.g. defamation, reputation.',
     'Psychological distress caused by defamation or reputation damage.', 1),

    ('Feeling of invasion of privacy without irreversible damage.',
     'A sense of violated privacy that does not result in long-term harm.', 1),

    ('Intimidation on social networks.',
     'Harassment, intimidation, or threats directed at the data subject through social media.', 1),

    ('Targeted online advertising on a private aspect that the individual wanted to keep confidential e.g. pregnancy advertising, drug treatment.',
     'Sensitive or private information is inferred and used for targeted advertising.', 1),

    ('Financial loss as a result of a fraud e.g. after an attempted phishing.',
     'The data subject suffers monetary loss due to fraud or phishing schemes.', 1),

    ('Loss of customer data.',
     'Personal or business-related customer data is lost or becomes inaccessible.', 1)
    ON CONFLICT (name) DO NOTHING;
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

