-- +goose Up
-- +goose StatementBegin
CREATE TABLE containment_recovery (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    breach_id UUID NOT NULL UNIQUE REFERENCES breaches(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    measures_before_breach TEXT NOT NULL,

    preventive_measures JSONB NOT NULL DEFAULT '[]',

    remedial_actions TEXT NOT NULL,
    minimized_effect_taken BOOLEAN NOT NULL DEFAULT FALSE,
    minimized_effect_details TEXT,

    data_recovered BOOLEAN NOT NULL DEFAULT FALSE,
    data_recovery_details TEXT,

    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

CREATE INDEX idx_containment_recovery_breach_id ON containment_recovery(breach_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS containment_recovery;
-- +goose StatementEnd

