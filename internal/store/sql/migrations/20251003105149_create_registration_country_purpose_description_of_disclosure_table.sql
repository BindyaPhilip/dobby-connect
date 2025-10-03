-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_countries_and_purpose_of_disclosure
(
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    registration_id UUID         NOT NULL,
    country_id      UUID         NOT NULL REFERENCES admin_units (id) ON DELETE CASCADE ON UPDATE CASCADE,
    purpose         VARCHAR(200) NOT NULL,
    description     TEXT,
    created_at      TIMESTAMP        DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP        DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_registration FOREIGN KEY (registration_id) REFERENCES registrations (id) on UPDATE cascade on delete cascade,
    CONSTRAINT fk_countries_purpose FOREIGN KEY (country_id) REFERENCES admin_units (id) on UPDATE cascade on delete restrict
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS registration_bodies_and_purpose_of_disclosure;
-- +goose StatementEnd