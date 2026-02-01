-- +goose Up

CREATE TABLE regulators (
                            id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                            name       VARCHAR(255) NOT NULL,
                            status     VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE classification_regulators (
                                           id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                           classification_id UUID NOT NULL REFERENCES classifications(id) ON DELETE CASCADE,
                                           regulator_id     UUID NOT NULL REFERENCES regulators(id)     ON DELETE CASCADE,
                                           created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                           updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                           UNIQUE (classification_id, regulator_id)
);

CREATE INDEX idx_regulators_status ON regulators(status);
INSERT INTO regulators (name) VALUES
                                  ('Attorney General'),
                                  ('Bank of Uganda'),
                                  ('Capital Markets Authority'),
                                  ('Deposit Protection Fund'),
                                  ('Directorate of Citizenship and Immigration Control'),
                                  ('Electoral Commission'),
                                  ('Equal Opportunities Commission'),
                                  ('Financial Intelligence Authority'),
                                  ('Inspectorate of Government'),
                                  ('Insurance Regulatory Authority'),
                                  ('Kampala Capital City Authority'),
                                  ('Ministry of Agriculture, Animal Husbandry and Fisheries'),
                                  ('Ministry of Defense and Veteran Affairs'),
                                  ('Ministry of Disaster Preparedness and Refugees'),
                                  ('Ministry of East African Affairs'),
                                  ('Ministry of Education and Sports'),
                                  ('Ministry of Energy and Mineral Development'),
                                  ('Ministry of Finance, Planning and Economic Development'),
                                  ('Ministry of Foreign Affairs'),
                                  ('Ministry of Gender, Labour and Social Development'),
                                  ('Ministry of Health'),
                                  ('Ministry of Information and Communications Technology and National Guidance'),
                                  ('Ministry of Internal Affairs'),
                                  ('Ministry of Justice and Constitutional Affairs'),
                                  ('Ministry of Lands'),
                                  ('Ministry of Local Government'),
                                  ('Ministry of Science, Technology and Innovation'),
                                  ('Ministry of Public Service'),
                                  ('Ministry of Tourism, Wildlife and Antiquities'),
                                  ('Ministry of Trade, Industry and Cooperatives'),
                                  ('Ministry of Water and Environment'),
                                  ('Ministry of Works and Transport'),
                                  ('National Council for Higher Education'),
                                  ('National Environment Management Authority'),
                                  ('National Forestry Authority'),
                                  ('National Identification and Registration Authority'),
                                  ('National Information Technology Authority - Uganda'),
                                  ('National Lotteries and Gaming Board'),
                                  ('National Planning Authority'),
                                  ('National Social Security Fund'),
                                  ('Office of the Auditor General'),
                                  ('Office of the President'),
                                  ('Office of the Prime Minister'),
                                  ('Petroleum Authority of Uganda'),
                                  ('Public Procurement and Assets Disposal Authority'),
                                  ('Uganda Bureau of Statistics'),
                                  ('Uganda Civil Aviation Authority'),
                                  ('Uganda Communications Commission'),
                                  ('Uganda Electricity Distribution Company Limited'),
                                  ('Uganda Electricity Generation Company Limited'),
                                  ('Uganda Electricity Transmission Company Limited'),
                                  ('Uganda Export Promotion Board'),
                                  ('Uganda Human Rights Commission'),
                                  ('Uganda Investment Authority'),
                                  ('Uganda National Bureau of Standards'),
                                  ('Uganda Registration Services Bureau'),
                                  ('Uganda Retirement Benefits Regulatory Authority'),
                                  ('Uganda Revenue Authority'),
                                  ('Uganda Tourism Board'),
                                  ('Uganda Wildlife Authority');
-- +goose Down

DROP TABLE IF EXISTS classification_regulators;
DROP TABLE IF EXISTS regulators;