-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_bodies_and_purpose_of_disclosure (
                                                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                       registration_id UUID NOT NULL,
                                                       disclosure_body_id UUID NOT NULL,
                                                       disclosure_purpose_id UUID NOT NULL,
                                                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                                       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

                                                       CONSTRAINT fk_registration FOREIGN KEY (registration_id) REFERENCES registrations(id) on UPDATE cascade on delete cascade,
                                                       CONSTRAINT fk_disclosure_body FOREIGN KEY (disclosure_body_id) REFERENCES data_disclosure_person_body(id) on UPDATE cascade on delete restrict,
                                                       CONSTRAINT fk_disclosure_purpose FOREIGN KEY (disclosure_purpose_id) REFERENCES data_disclosure_purpose(id) on UPDATE cascade on delete restrict
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS registration_bodies_and_purpose_of_disclosure;
-- +goose StatementEnd