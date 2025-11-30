-- +goose Up
-- +goose StatementBegin
CREATE TABLE compliance_recommendations
(
    id          uuid default gen_random_uuid() not null primary key,
    compliance_id UUID references complaince(id) not null,
    Section        VARCHAR(100) NOT NULL,
	Recommendation TEXT not null,
	Position       BIGINT not null,
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- Unique constraint for the upsert
    UNIQUE (compliance_id, section)
);

CREATE INDEX idx_compliance_recommendations_compliance_section
    ON compliance_recommendations(compliance_id, section);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE compliance_recommendations;
-- +goose StatementEnd
