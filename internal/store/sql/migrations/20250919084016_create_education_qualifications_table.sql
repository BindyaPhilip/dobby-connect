-- +goose Up
-- +goose StatementBegin
CREATE TABLE education_qualifications
(
    id             UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name           VARCHAR(100)                           NOT NULL UNIQUE,
    description    TEXT,
    provide_course bool                                   NOT NULL default false,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);
INSERT INTO education_qualifications (id, name, description, provide_course)
VALUES (gen_random_uuid(), 'Primary', 'Primary', false),
       (gen_random_uuid(), 'Secondary', 'Secondary', false),
       (gen_random_uuid(), 'Tertiary', 'Tertiary', false),
       (gen_random_uuid(), 'Undergraduate', 'Undergraduate', true),
       (gen_random_uuid(), 'Master’s Degree', 'Master’s Degree', true),
       (gen_random_uuid(), 'Doctor of Philosophy (PhD)', 'Doctor of Philosophy (PhD)', true);


-- Add indexes
CREATE INDEX idx_education_qualifications_name ON education_qualifications (name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS education_qualifications;
-- +goose StatementEnd