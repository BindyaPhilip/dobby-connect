-- +goose Up
-- +goose StatementBegin
CREATE TABLE laws_for_data_collection (
                                  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                  name VARCHAR(255) NOT NULL UNIQUE,
                                  description VARCHAR(500),
                                  status VARCHAR(8) NOT NULL CHECK (status IN ('ACTIVE', 'INACTIVE')),
                                  created_at TIMESTAMP NOT NULL DEFAULT now(),
                                  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX idx_laws_for_data_collection_status ON laws_for_data_collection(status);
CREATE INDEX idx_laws_for_data_collection_name ON laws_for_data_collection(name);

INSERT INTO laws_for_data_collection (name, description, status) VALUES
                                                                     ('Administration of the Judiciary Act, Cap. 4', NULL, 'ACTIVE'),
                                                                     ('Advocates Act, Cap. 295', NULL, 'ACTIVE'),
                                                                     ('Anti-Money Laundering Act, Cap. 118', NULL, 'ACTIVE'),
                                                                     ('Anti-Corruption Act, Cap. 116', NULL, 'ACTIVE'),
                                                                     ('Bank of Uganda Act, Cap. 54', NULL, 'ACTIVE'),
                                                                     ('Bills of Exchange Act, Cap. 281', NULL, 'ACTIVE'),
                                                                     ('Capital Markets Authority Act, Cap. 64', NULL, 'ACTIVE'),
                                                                     ('Children Act, Cap. 62', NULL, 'ACTIVE'),
                                                                     ('Collective Investment Schemes Act, Cap. 65', NULL, 'ACTIVE'),
                                                                     ('Commissioners for Oaths (Advocates) Act, Cap. 6', NULL, 'ACTIVE'),
                                                                     ('Companies Act, Cap. 106', NULL, 'ACTIVE'),
                                                                     ('Computer Misuse Act, Cap. 96', NULL, 'ACTIVE'),
                                                                     ('Contracts Act, Cap. 284', NULL, 'ACTIVE'),
                                                                     ('Data Protection and Privacy Act, Cap. 97', NULL, 'ACTIVE'),
                                                                     ('Education (Pre-primary, Primary and Post-Primary) Act, Cap. 247', NULL, 'ACTIVE'),
                                                                     ('Electoral Commission Act, Cap. 176', NULL, 'ACTIVE'),
                                                                     ('Electricity Act, Cap. 157', NULL, 'ACTIVE'),
                                                                     ('Electronic Signatures Act, Cap. 98', NULL, 'ACTIVE'),
                                                                     ('Electronic Transactions Act, Cap. 99', NULL, 'ACTIVE'),
                                                                     ('Employment Act, Cap. 226', NULL, 'ACTIVE'),
                                                                     ('Equal Opportunities Commission Act, Cap. 7', NULL, 'ACTIVE'),
                                                                     ('Evidence Act, Cap. 8', NULL, 'ACTIVE'),
                                                                     ('Financial Institutions Act, Cap. 57', NULL, 'ACTIVE'),
                                                                     ('Inspectorate of Government Act, Cap. 32', NULL, 'ACTIVE'),
                                                                     ('Insurance Act, Cap. 191', NULL, 'ACTIVE'),
                                                                     ('Judicature Act', NULL, 'ACTIVE'),  -- Cap number missing in original
                                                                     ('Kampala Capital City Act, Cap. 195', NULL, 'ACTIVE'),
                                                                     ('Law Development Centre Act, Cap. 251', NULL, 'ACTIVE'),
                                                                     ('Local Governments Act, Cap. 138', NULL, 'ACTIVE'),
                                                                     ('Lotteries and Gaming Act, Cap. 334', NULL, 'ACTIVE'),
                                                                     ('Marriage Act, Cap. 146', NULL, 'ACTIVE'),
                                                                     ('Microfinance Deposit-Taking Institutions Act, Cap. 58', NULL, 'ACTIVE'),
                                                                     ('National Drug Policy and Authority Act, Cap. 198', NULL, 'ACTIVE'),
                                                                     ('National Information Technology Authority, Uganda Act, Cap. 200', NULL, 'ACTIVE'),
                                                                     ('National Medical Stores Act, Cap. 201', NULL, 'ACTIVE'),
                                                                     ('National Payments Systems Act, Cap. 59', NULL, 'ACTIVE'),
                                                                     ('National Planning Authority Act, Cap. 202', NULL, 'ACTIVE'),
                                                                     ('National Water and Sewerage Corporation Act, Cap. 204', NULL, 'ACTIVE'),
                                                                     ('Other', NULL, 'ACTIVE'),
                                                                     ('Political Parties and Organisations Act, Cap. 178', NULL, 'ACTIVE'),
                                                                     ('Press and Journalist Act, Cap. 100', NULL, 'ACTIVE'),
                                                                     ('Public Procurement and Disposal of Public Assets Act, Cap. 205', NULL, 'ACTIVE'),
                                                                     ('Securities Central Depositories Act, Cap. 60', NULL, 'ACTIVE'),
                                                                     ('Tier-4 Microfinance Institutions and Money Lenders Act, Cap. 61', NULL, 'ACTIVE'),
                                                                     ('Uganda AIDS Commission Act, Cap. 206', NULL, 'ACTIVE'),
                                                                     ('Uganda Citizenship and Immigration Control Act, Cap. 313', NULL, 'ACTIVE'),
                                                                     ('Uganda Civil Aviation Authority Act, Cap. 348', NULL, 'ACTIVE'),
                                                                     ('Uganda Communications Act, Cap. 103', NULL, 'ACTIVE'),
                                                                     ('Uganda Export Promotion Board Act, Cap. 81', NULL, 'ACTIVE'),
                                                                     ('Uganda Human Rights Commission Act, Cap. 26', NULL, 'ACTIVE'),
                                                                     ('Uganda Industrial Research Institute Act, Cap. 209', NULL, 'ACTIVE'),
                                                                     ('Uganda Law Society Act, Cap. 305', NULL, 'ACTIVE'),
                                                                     ('Uganda National Bureau of Standards Act, Cap. 210', NULL, 'ACTIVE'),
                                                                     ('Uganda Printing and Publishing Corporation Act, Cap. 215', NULL, 'ACTIVE'),
                                                                     ('Uganda Registration Services Bureau Act, Cap. 217', NULL, 'ACTIVE'),
                                                                     ('Uganda Revenue Authority Act, Cap. 218', NULL, 'ACTIVE'),
                                                                     ('Uganda Tourism Act, Cap. 82', NULL, 'ACTIVE'),
                                                                     ('Uganda Wildlife Act, Cap. 315', NULL, 'ACTIVE'),
                                                                     ('University and Other Tertiary Institutions Act, Cap. 262', NULL, 'ACTIVE');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_laws_for_data_collection_name;
DROP INDEX IF EXISTS idx_laws_for_data_collection_status;
DROP TABLE IF EXISTS laws_for_data_collection;
-- +goose StatementEnd