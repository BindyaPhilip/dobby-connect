-- +goose Up

CREATE TABLE regulators (
                            id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                            name       VARCHAR(255) NOT NULL,
                            status     VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE classification_regulators (
                                           id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                           classification_id UUID NOT NULL REFERENCES classifications(id) ON DELETE CASCADE,
                                           regulator_id     UUID NOT NULL REFERENCES regulators(id)     ON DELETE CASCADE,
                                           created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                           updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                           UNIQUE (classification_id, regulator_id)
);

CREATE INDEX idx_regulators_status ON regulators(status);

-- +goose Down

DROP TABLE IF EXISTS classification_regulators;
DROP TABLE IF EXISTS regulators;