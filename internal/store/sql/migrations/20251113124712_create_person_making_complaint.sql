-- +goose Up
-- +goose StatementBegin
CREATE TABLE person_making_complaint (
                                         id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                                         complaint_id UUID NOT NULL REFERENCES complaints(id)
                                             ON DELETE CASCADE ON UPDATE CASCADE
                                             UNIQUE, 

                                         first_name VARCHAR(255) NOT NULL,
                                         last_name VARCHAR(255) NOT NULL,
                                         email_address VARCHAR(255) NOT NULL,
                                         phone_number VARCHAR(50) NOT NULL,
                                         age_bracket VARCHAR(50) NOT NULL,
                                         gender VARCHAR(20) NOT NULL,
                                         village_id UUID NOT NULL,
                                         street VARCHAR(255) NOT NULL,

                                         submission_type VARCHAR(50) NOT NULL CHECK (
                                             submission_type IN ('On my own behalf', 'As an attorney', 'As a guardian', 'As a representative')
                                             ),

                                         created_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
                                         updated_at TIMESTAMPTZ DEFAULT NOW() NOT NULL
);

CREATE INDEX idx_person_making_complaint_complaint_id ON person_making_complaint(complaint_id);

ALTER TABLE complaints
    ADD CONSTRAINT uq_complaints_application_id UNIQUE(application_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS person_making_complaint;

ALTER TABLE complaints
DROP CONSTRAINT IF EXISTS uq_complaints_application_id;
-- +goose StatementEnd
