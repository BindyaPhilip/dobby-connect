-- +goose Up
-- +goose StatementBegin

CREATE TABLE breach_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    breach_id UUID NOT NULL UNIQUE REFERENCES breaches(id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    breach_date TIMESTAMPTZ NOT NULL,
    details TEXT NOT NULL,
    likely_causes TEXT,
    affected_data_subjects_count INTEGER NOT NULL CHECK (affected_data_subjects_count >= 0),
    individuals_aware BOOLEAN NOT NULL DEFAULT FALSE,
    awareness_method VARCHAR(50) CHECK (
        awareness_method IN (
                             'we_informed_them_directly',
                             'they_discovered_it_themselves',
                             'media_reports',
                             'social_media',
                             'other'
            )
        ),

    awareness_details TEXT,
    individuals_complained BOOLEAN NOT NULL DEFAULT FALSE,
    complaint_details TEXT,
    reported_to_authorities BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

CREATE INDEX idx_breach_details_breach_id ON breach_details(breach_id);
CREATE INDEX idx_breach_details_breach_date ON breach_details(breach_date);


CREATE TABLE breach_data_subjects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    breach_id UUID NOT NULL REFERENCES breaches(id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    data_collection_id UUID NOT NULL REFERENCES data_collections(id)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    name VARCHAR(255) NOT NULL,
    options JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    UNIQUE (breach_id, data_collection_id)
);

CREATE INDEX idx_bds_breach_id ON breach_data_subjects(breach_id);
CREATE INDEX idx_bds_data_collection_id ON breach_data_subjects(data_collection_id);
CREATE INDEX idx_bds_name ON breach_data_subjects(name);


CREATE TABLE breach_data_collections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    breach_id UUID NOT NULL REFERENCES breaches(id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    data_collection_id UUID NOT NULL REFERENCES data_collections(id)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    name VARCHAR(255) NOT NULL,
    options JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    UNIQUE (breach_id, data_collection_id)
);

CREATE INDEX idx_bdc_breach_id ON breach_data_collections(breach_id);
CREATE INDEX idx_bdc_data_collection_id ON breach_data_collections(data_collection_id);
CREATE INDEX idx_bdc_name ON breach_data_collections(name);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS breach_data_collections;
DROP TABLE IF EXISTS breach_data_subjects;
DROP TABLE IF EXISTS breach_details;
-- +goose StatementEnd

