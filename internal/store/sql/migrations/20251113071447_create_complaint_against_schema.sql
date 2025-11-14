-- +goose Up
-- +goose StatementBegin
CREATE TABLE complaint_types (
     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
     code VARCHAR(100) UNIQUE NOT NULL,
     label VARCHAR(255) NOT NULL,
     is_editable BOOLEAN DEFAULT FALSE NOT NULL,
     created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
     updated_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

CREATE TABLE complaints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    application_id UUID NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    complaint_type_id UUID NOT NULL REFERENCES complaint_types (id)
        ON DELETE RESTRICT ON UPDATE CASCADE,

    organization_id UUID NULL REFERENCES registry (id)
        ON DELETE SET NULL ON UPDATE CASCADE,

    organization_name VARCHAR(255) NOT NULL,
    organization_email VARCHAR(255),
    organization_address VARCHAR(255),
    organization_phone VARCHAR(50),

    is_customer BOOLEAN NOT NULL,
    complained_before BOOLEAN NOT NULL,

    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

CREATE INDEX idx_complaints_application_id ON complaints(application_id);
CREATE INDEX idx_complaints_complaint_type_id ON complaints(complaint_type_id);


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS complaints;
DROP TABLE IF EXISTS complaint_types;
-- +goose StatementEnd
