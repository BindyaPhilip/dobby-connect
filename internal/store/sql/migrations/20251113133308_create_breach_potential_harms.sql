-- +goose Up
-- +goose StatementBegin
-- Table: potential_harms (master list)
CREATE TABLE potential_harms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

-- Table: breach_potential_harms (selected harms for each breach)
CREATE TABLE breach_potential_harms (
     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
     breach_id UUID NOT NULL REFERENCES breaches(id)
         ON DELETE CASCADE ON UPDATE CASCADE,
     harm_id UUID NOT NULL REFERENCES potential_harms(id)
         ON DELETE RESTRICT ON UPDATE CASCADE,
     created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
     UNIQUE (breach_id, harm_id)
);

CREATE INDEX idx_breach_potential_harms_breach_id
    ON breach_potential_harms(breach_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS breach_potential_harms;
DROP TABLE IF EXISTS potential_harms;
-- +goose StatementEnd
