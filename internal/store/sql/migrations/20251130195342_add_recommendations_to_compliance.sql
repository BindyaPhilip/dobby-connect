-- +goose Up
-- +goose StatementBegin
CREATE TABLE recommendations
(
    id          uuid default gen_random_uuid() not null primary key,
    application_id UUID references applications(id) not null,
    Section        VARCHAR(100) NOT NULL,
	Recommendation TEXT not null,
	Position       BIGINT not null,
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- Unique constraint for the upsert
    UNIQUE (application_id, section)
);

CREATE INDEX idx_application_recommendations_compliance_section
    ON recommendations(application_id, section);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE recommendations;
-- +goose StatementEnd
