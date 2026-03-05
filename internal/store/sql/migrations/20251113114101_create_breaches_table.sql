-- +goose Up
-- +goose StatementBegin

CREATE TABLE breaches
(
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id    UUID                           NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    data_sources      jsonb,

    other_description VARCHAR(200),
    identifiers_scale BIGINT NOT NULL DEFAULT 0,
    harms_scale BIGINT NOT NULL DEFAULT 0,
    registry_id       UUID                           NOT NULL REFERENCES registry (id),
    created_at        TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    updated_at        TIMESTAMPTZ      DEFAULT NOW() NOT NULL,

    CONSTRAINT uq_breaches_application_id UNIQUE (application_id)
);


CREATE INDEX idx_breaches_registry_id ON breaches (registry_id);
CREATE INDEX idx_breaches_application_id ON breaches (application_id);

-- Table: breach_consequence_types
CREATE TABLE breach_consequence_types
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    description TEXT NOT NULL,
    type       VARCHAR(200) NOT NULL,
    created_at  TIMESTAMPTZ      DEFAULT now() NOT NULL,
    updated_at        TIMESTAMPTZ      DEFAULT NOW() NOT NULL
);

-- Table: breach_consequences
CREATE TABLE breach_consequences
(
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    breach_id           UUID                           NOT NULL REFERENCES breaches (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    consequence_type_id UUID                           NOT NULL REFERENCES breach_consequence_types (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    notes               TEXT,
    created_at          TIMESTAMPTZ      DEFAULT now() NOT NULL,
    updated_at          TIMESTAMPTZ      DEFAULT now() NOT NULL,
    UNIQUE (breach_id, consequence_type_id)
);

CREATE INDEX idx_breach_consequences_breach_id
    ON breach_consequences (breach_id);

CREATE TABLE potential_harms
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT                           NOT NULL UNIQUE,
    description TEXT,
    scale       BIGINT                         NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    updated_at  TIMESTAMPTZ      DEFAULT NOW() NOT NULL
);

-- Table: breach_potential_harms (selected harms for each breach)
CREATE TABLE breach_potential_harms
(
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    breach_id               UUID                           NOT NULL REFERENCES breaches (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    harm_id                 UUID                           NOT NULL REFERENCES potential_harms (id)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    scale BIGINT NOT NULL DEFAULT 0,
    submitted_by_first_name TEXT                           NOT NULL,
    submitted_by_last_name  TEXT                           NOT NULL,
    created_at              TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    updated_at              TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    UNIQUE (breach_id, harm_id)
);

CREATE INDEX idx_breach_potential_harms_breach_id
    ON breach_potential_harms (breach_id);


CREATE TABLE containment_recovery
(
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    breach_id                UUID    NOT NULL UNIQUE REFERENCES breaches (id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    measures_before_breach   TEXT    NOT NULL,

    preventive_measures      JSONB   NOT NULL DEFAULT '[]',

    remedial_actions         TEXT    NOT NULL,
    minimized_effect_taken   BOOLEAN NOT NULL DEFAULT FALSE,
    minimized_effect_details TEXT,

    data_recovered           BOOLEAN NOT NULL DEFAULT FALSE,
    data_recovery_details    TEXT,

    created_at               TIMESTAMPTZ      DEFAULT now() NOT NULL,
    updated_at               TIMESTAMPTZ      DEFAULT now() NOT NULL
);

CREATE INDEX idx_containment_recovery_breach_id ON containment_recovery (breach_id);


CREATE TABLE breach_details (
                                id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                breach_id UUID NOT NULL UNIQUE REFERENCES breaches(id)
                                    ON DELETE CASCADE ON UPDATE CASCADE,
                                breach_date TIMESTAMPTZ NOT NULL,
                                data_sources jsonb,
                                other_description VARCHAR(200),
                                details TEXT NOT NULL,
                                likely_causes TEXT,
                                affected_data_subjects_count INTEGER NOT NULL CHECK (affected_data_subjects_count >= 0),
                                individuals_aware BOOLEAN NOT NULL DEFAULT FALSE,
                                has_media_coverage BOOLEAN NOT NULL DEFAULT FALSE,
                                media_coverage_link TEXT,
                                awareness_method VARCHAR(50),
                                awareness_details TEXT,
                                individuals_complained BOOLEAN NOT NULL DEFAULT FALSE,
                                complaint_details TEXT,
                                reported_to_authorities BOOLEAN NOT NULL DEFAULT FALSE,
                                created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
                                updated_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

CREATE INDEX idx_breach_details_breach_id ON breach_details(breach_id);
CREATE INDEX idx_breach_details_breach_date ON breach_details(breach_date);


CREATE TABLE breach_data_collections (
                                         id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                         breach_id UUID NOT NULL REFERENCES breaches(id)
                                             ON DELETE CASCADE ON UPDATE CASCADE,
                                         data_collection_id UUID NOT NULL REFERENCES data_collections(id)
                                             ON DELETE RESTRICT ON UPDATE CASCADE,
                                         name VARCHAR(255) NOT NULL,
                                         options JSONB NOT NULL,
                                         other_data_category TEXT,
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
DROP TABLE IF EXISTS breaches;
DROP TABLE IF EXISTS breach_consequences;
DROP TABLE IF EXISTS breach_consequence_types;
DROP TABLE IF EXISTS breach_potential_harms;
DROP TABLE IF EXISTS potential_harms;
DROP TABLE IF EXISTS containment_recovery;
DROP TABLE IF EXISTS breach_data_collections;
DROP TABLE IF EXISTS breach_data_subjects;
DROP TABLE IF EXISTS breach_details;
-- +goose StatementEnd
