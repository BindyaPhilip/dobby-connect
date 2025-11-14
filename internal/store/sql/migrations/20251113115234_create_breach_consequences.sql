-- +goose Up
-- +goose StatementBegin

-- Table: breach_consequence_scales
CREATE TABLE breach_consequence_scales (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    value INT UNIQUE NOT NULL CHECK (value BETWEEN 1 AND 4),
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

-- Table: breach_consequence_types
CREATE TABLE breach_consequence_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

-- Table: breach_consequences
CREATE TABLE breach_consequences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    breach_id UUID NOT NULL REFERENCES breaches(id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    consequence_type_id UUID NOT NULL REFERENCES breach_consequence_types(id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    scale_id UUID NOT NULL REFERENCES breach_consequence_scales(id)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    UNIQUE (breach_id, consequence_type_id)
);

CREATE INDEX idx_breach_consequences_breach_id
    ON breach_consequences(breach_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS breach_consequences;
DROP TABLE IF EXISTS breach_consequence_types;
DROP TABLE IF EXISTS breach_consequence_scales;
-- +goose StatementEnd
