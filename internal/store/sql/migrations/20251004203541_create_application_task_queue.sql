-- +goose Up
-- +goose StatementBegin
CREATE TYPE application_task_queue_status AS ENUM (
    'PENDING',
    'ASSIGNED',
    'QUERIED',
    'APPROVED',
    'REJECTED',
    'ESCALATED',
    'CANCELED',
    'REASSIGNED',
    'RECEIVED',
    'REVIEWED',
    'RECEIVED_FOR_APPROVAL'
    );

CREATE TYPE application_task_queue_type AS ENUM (
    'NA',
    'LEGAL',
    'TECHNICAL',
    'DIRECTOR'
    );

CREATE TABLE application_task_queue
(
    id                     UUID                          DEFAULT gen_random_uuid()                        NOT NULL,
    application_id         UUID                                                                           NOT NULL,
    application_task_token UUID                                                                           NULL,
    user_id                UUID                                                                           NOT NULL,
    from_user_id           UUID                                                                           NULL,
    from_task_id           UUID                                                                           NULL,
    type                   application_task_queue_type   DEFAULT 'NA'::application_task_queue_type        NOT NULL,
    status                 application_task_queue_status DEFAULT 'PENDING'::application_task_queue_status NOT NULL,
    created_at             timestamptz                   DEFAULT now()                                    NOT NULL,
    updated_at             timestamptz                   DEFAULT now()                                    NOT NULL,
    CONSTRAINT application_task_queue_application_task_token_key UNIQUE (application_task_token),
    CONSTRAINT application_task_queue_from_task_id_key UNIQUE (from_task_id),
    CONSTRAINT application_task_queue_pkey PRIMARY KEY (id),
    CONSTRAINT application_task_queue_application_id_fkey FOREIGN KEY (application_id) REFERENCES applications (id),
    CONSTRAINT application_task_queue_from_task_id_fkey FOREIGN KEY (from_task_id) REFERENCES application_task_queue (id)
);

-- Create indexes for better performance
CREATE INDEX idx_application_task_queue_application_id ON application_task_queue (application_id);
CREATE INDEX idx_application_task_queue_user_id ON application_task_queue (user_id);
CREATE INDEX idx_application_task_queue_status ON application_task_queue (status);
CREATE INDEX idx_application_task_queue_type ON application_task_queue (type);
CREATE INDEX idx_application_task_queue_created_at ON application_task_queue (created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS application_task_queue;
DROP TYPE IF EXISTS application_task_queue_status;
DROP TYPE IF EXISTS application_task_queue_type;
-- +goose StatementEnd