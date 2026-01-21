-- +goose Up
-- +goose StatementBegin
INSERT INTO breach_consequence_types (description, type) VALUES
                                                             ('A paper file or equipment is lost or stolen.', 'Loss of Confidentiality'),
                                                             ('Paper or equipment left accessible in an unsecured location.', 'Loss of Confidentiality'),
                                                             ('Mail lost or opened before being returned to sender.', 'Loss of Confidentiality'),
                                                             ('Hacking, malware (e.g. ransomware) and/or phishing.', 'Loss of Confidentiality'),
                                                             ('Disposal of paper documents containing personal data without physical destruction.', 'Loss of Confidentiality'),
                                                             ('Disposal of equipment containing personal data without secure erasure.', 'Loss of Confidentiality'),
                                                             ('Non-voluntary publication of information.', 'Loss of Confidentiality'),
                                                             ('Data from the wrong person displayed on the customer portal.', 'Loss of Confidentiality'),
                                                             ('An e-mail with personal data has been wrongly sent to known recipients.', 'Loss of Confidentiality'),
                                                             ('Customers could access other customers’ accounts in an online service.', 'Loss of Confidentiality'),
                                                             ('Data is published on a social media page.', 'Loss of Confidentiality'),
                                                             ('An employee sells hardware containing customer data.', 'Loss of Confidentiality'),
                                                             ('A wrongly configured website exposes internal user data publicly.', 'Loss of Confidentiality'),
                                                             ('Personal data records were wrongly updated but the original data was recovered before use.', 'Loss of integrity'),
                                                             ('A record required for an online service was changed, forcing offline service provision.', 'Loss of integrity'),
                                                             ('A record important for accuracy in an online medical service was changed.', 'Loss of integrity'),
                                                             ('Personal data was altered and the original data cannot be recovered.', 'Loss of integrity'),
                                                             ('A copy of a file was lost but other copies are available.', 'Loss of availability'),
                                                             ('A database was corrupted but can be easily reconstructed from other databases.', 'Loss of availability'),
                                                             ('A database was corrupted and reconstruction requires additional processing.', 'Loss of availability'),
                                                             ('A file was lost but the information can be provided again by the individual.', 'Loss of availability'),
                                                             ('A file or database was lost with no backup and cannot be re-provided.', 'Loss of availability');
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
TRUNCATE TABLE breach_consequence_types;
-- +goose StatementEnd

