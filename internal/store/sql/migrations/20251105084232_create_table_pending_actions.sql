-- +goose Up
-- +goose StatementBegin
CREATE TABLE pending_actions
(
    id             UUID        DEFAULT gen_random_uuid() PRIMARY KEY,
    application_id UUID                      NOT NULL,
    approval_level BIGINT                    NOT NULL,
    user_type      VARCHAR(100)              NOT NULL,
    created_at     timestamptz DEFAULT now() NOT NULL,
    CONSTRAINT pending_actions_application_id_fkey
        FOREIGN KEY (application_id) REFERENCES applications (id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE pending_actions;
-- +goose StatementEnd
