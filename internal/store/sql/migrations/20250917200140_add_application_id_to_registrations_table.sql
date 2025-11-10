-- +goose Up
-- +goose StatementBegin
ALTER TABLE registrations
    ADD COLUMN application_id UUID NOT NULL ;

-- Add foreign key constraint
ALTER TABLE registrations
    ADD CONSTRAINT fk_application
        FOREIGN KEY (application_id)
            REFERENCES applications(id);

-- Add unique constraint
ALTER TABLE registrations
    ADD CONSTRAINT uq_registrations_application_id
        UNIQUE (application_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE registrations DROP CONSTRAINT IF EXISTS uq_registrations_application_id;
ALTER TABLE registrations DROP CONSTRAINT IF EXISTS fk_application;
ALTER TABLE registrations DROP COLUMN IF EXISTS application_id;
-- +goose StatementEnd