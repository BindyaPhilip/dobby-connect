-- +goose Up
-- +goose StatementBegin
CREATE TABLE disclosure_bodies
(
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name        VARCHAR(255)                           NOT NULL,
    status      VARCHAR(16)                            NOT NULL DEFAULT 'ACTIVE',
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);
CREATE INDEX idx_disclosure_person_body_status ON disclosure_bodies (status);

CREATE TABLE disclosure_purposes
(
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name        VARCHAR(255)                           NOT NULL,
    status      VARCHAR(16)                            NOT NULL DEFAULT 'ACTIVE',
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

CREATE INDEX idx_disclosure_purpose_status ON disclosure_purposes (status);

CREATE TABLE disclosure_body_purposes
(
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    body_id UUID NOT NULL references disclosure_bodies(id),
    purpose_id UUID NOT NULL REFERENCES disclosure_purposes(id),
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT uk_disclosure_body_purpose UNIQUE (body_id, purpose_id)
);

INSERT INTO disclosure_bodies (id, name)
VALUES ('584d8287-ccc3-4373-b18a-c3ec6224c66d','Uganda Revenue Authority'),
       ('8d6f3a4e-57c6-46c8-9ce8-966c4186cd66','Uganda Registration Services Bureau'),
       ('3e8806a1-fe50-4f40-b082-6dac0994d62c','Ministry of Finance Planning and Economic
Development'),
       ('09dee4d2-b987-41d5-b653-8ad2447401ad','Commercial Banks'),
       ('1869c76b-a125-42d9-9931-e205921c9988','Office of the Auditor General'),
       ('6544981c-512c-4f9f-823e-a090cc9a03d2','National Social Security Fund'),
       ('c64ca578-0ea1-4bf5-855d-6c47aaac1d82','Medical Insurance Providers'),
       ('dc5b6a43-ec39-4931-8427-84c14afd691e','City and Urban Authorities'),
       ('59e8f292-8950-4c80-bf05-0b87c63219ee','Education Institutions'),
       ('9cefbd05-ef5b-49c7-9307-63bb0ad35d2d','Telecom Companies'),
       ('afee9096-0a4e-4a34-b412-50f92ae8d37a','Uganda Police Force'),
       ('dd0b13c9-8538-4d6a-9486-a1cd9f57cf8d','Donors'),
       ('09f7ff14-2c9e-4851-88e3-a41dfc22b19d','Other');

INSERT INTO disclosure_purposes (id, name) VALUES
                                               ('6418b1ac-c001-4685-93e0-52d3cf83b595','For tax purposes'),
                                               ('8a6df36a-7dba-4d9d-9071-e88775586d07','For company registration'),
                                               ('2bed7cf6-47b1-43a2-a8ca-bf52a59d7321','For payment of staff salaries'),
                                               ('74f85092-e65d-45ba-98fe-967146e63e73','For compliance with Government annual audits'),
                                               ('154b2b62-728c-4fb3-bb08-142adc2e5b2f','Provident fund for staff'),
                                               ('aa9c7cf5-201d-40a2-b760-f744f8a4088c','For provision of medical insurance benefits for staff'),
                                               ('3c5b1432-7f35-4413-98df-4519c96c8c4d','For payment of local service tax'),
                                               ('bc9f8feb-89e0-41ed-8988-e0f4552d1025','For verification of academic documents'),
                                               ('8f2c66a8-8661-4f96-80c3-dbedd7f415af','For Provision of airtime and data benefits'),
                                               ('05e1e7ea-9b02-42bd-b8dc-6c0bb7e94fc2','For investigation purposes'),
                                               ('ae2d3360-7428-4706-87d3-33d3e6a87026','For funding and accountability purposes'),
                                               ('8ccbd914-4976-478c-a14d-4d18e3b3844f','Other');

INSERT INTO disclosure_body_purposes(body_id, purpose_id) VALUES
                                                              ('584d8287-ccc3-4373-b18a-c3ec6224c66d','6418b1ac-c001-4685-93e0-52d3cf83b595'),
                                                              ('8d6f3a4e-57c6-46c8-9ce8-966c4186cd66','8a6df36a-7dba-4d9d-9071-e88775586d07'),
                                                              ('3e8806a1-fe50-4f40-b082-6dac0994d62c','2bed7cf6-47b1-43a2-a8ca-bf52a59d7321'),
                                                              ('09dee4d2-b987-41d5-b653-8ad2447401ad','2bed7cf6-47b1-43a2-a8ca-bf52a59d7321'),
                                                              ('1869c76b-a125-42d9-9931-e205921c9988','74f85092-e65d-45ba-98fe-967146e63e73'),
                                                              ('6544981c-512c-4f9f-823e-a090cc9a03d2','154b2b62-728c-4fb3-bb08-142adc2e5b2f'),
                                                              ('c64ca578-0ea1-4bf5-855d-6c47aaac1d82','aa9c7cf5-201d-40a2-b760-f744f8a4088c'),
                                                              ('dc5b6a43-ec39-4931-8427-84c14afd691e','3c5b1432-7f35-4413-98df-4519c96c8c4d'),
                                                              ('59e8f292-8950-4c80-bf05-0b87c63219ee','bc9f8feb-89e0-41ed-8988-e0f4552d1025'),
                                                              ('9cefbd05-ef5b-49c7-9307-63bb0ad35d2d','8f2c66a8-8661-4f96-80c3-dbedd7f415af'),
                                                              ('afee9096-0a4e-4a34-b412-50f92ae8d37a','05e1e7ea-9b02-42bd-b8dc-6c0bb7e94fc2'),
                                                              ('09f7ff14-2c9e-4851-88e3-a41dfc22b19d','8ccbd914-4976-478c-a14d-4d18e3b3844f');



-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS disclosure_bodies;
DROP TABLE IF EXISTS disclosure_purposes;
-- +goose StatementEnd
