-- +goose Up
-- +goose StatementBegin
CREATE TABLE dpia_risk_mitigation_measures
(
    id          UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    dpia_id     UUID         NOT NULL
        REFERENCES data_protection_impact_assessment (id)
            ON DELETE CASCADE
            ON UPDATE CASCADE,
    risk_reference      VARCHAR(50) NOT NULL,
    mitigation_control TEXT NOT NULL,
    effect VARCHAR(20) NOT NULL CHECK (effect IN ('ELIMINATED','REDUCED','ACCEPTED')) DEFAULT 'ELIMINATED',
    residual_risk VARCHAR(20) NOT NULL CHECK (residual_risk IN ('HIGH','MEDIUM','LOW')) DEFAULT 'MEDIUM',
    status      VARCHAR(12)  NOT NULL
        CHECK (status IN ('APPROVED', 'PENDING', 'REJECTED')) DEFAULT 'APPROVED',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS dpia_risk_mitigation_measures;
-- +goose StatementEnd
