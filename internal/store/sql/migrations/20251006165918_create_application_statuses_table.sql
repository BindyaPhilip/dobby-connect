-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS application_statuses (
                                                    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
                                                    application_id UUID NOT NULL,
                                                    status VARCHAR(100) NOT NULL,
                                                    user_id UUID NOT NULL,
                                                    type VARCHAR(100) NOT NULL,
                                                    data JSONB,
                                                    description VARCHAR(750),
                                                    created_at timestamptz DEFAULT now() NOT NULL,
                                                    CONSTRAINT application_statuses_application_id_fkey
                                                        FOREIGN KEY (application_id) REFERENCES applications (id)
);

-- Optional indexes for performance
CREATE INDEX IF NOT EXISTS idx_application_statuses_application_id ON application_statuses (application_id);
CREATE INDEX IF NOT EXISTS idx_application_statuses_status ON application_statuses (status);
CREATE INDEX IF NOT EXISTS idx_application_statuses_user_id ON application_statuses (user_id);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS application_statuses;
-- +goose StatementEnd