-- +goose Up
-- +goose StatementBegin
-- Drop unwanted constraints and columns
ALTER TABLE application_task_queue
    DROP CONSTRAINT IF EXISTS application_task_queue_application_task_token_key,
    DROP CONSTRAINT IF EXISTS application_task_queue_from_task_id_key,
    DROP CONSTRAINT IF EXISTS application_task_queue_from_task_id_fkey,
    DROP COLUMN IF EXISTS application_task_token,
    DROP COLUMN IF EXISTS user_id,
    DROP COLUMN IF EXISTS from_task_id;

-- Ensure the required columns exist and are of correct types
ALTER TABLE application_task_queue
    ALTER COLUMN id SET DATA TYPE UUID,
    ALTER COLUMN application_id SET DATA TYPE UUID,
    ALTER COLUMN type SET DATA TYPE application_task_queue_type,
    ALTER COLUMN status SET DATA TYPE application_task_queue_status;

-- Add missing columns if not already present
ALTER TABLE application_task_queue
    ADD COLUMN IF NOT EXISTS to_user_id UUID,
    ADD COLUMN IF NOT EXISTS from_user_id UUID,
    ADD COLUMN IF NOT EXISTS created_at timestamptz DEFAULT now() NOT NULL,
    ADD COLUMN IF NOT EXISTS updated_at timestamptz DEFAULT now() NOT NULL;

-- Recreate foreign key constraint to applications table
ALTER TABLE application_task_queue
    DROP CONSTRAINT IF EXISTS application_task_queue_application_id_fkey,
    ADD CONSTRAINT application_task_queue_application_id_fkey
        FOREIGN KEY (application_id) REFERENCES applications (id);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
-- Restore dropped columns and constraints
ALTER TABLE application_task_queue
    ADD COLUMN IF NOT EXISTS application_task_token UUID,
    ADD COLUMN IF NOT EXISTS user_id UUID,
    ADD COLUMN IF NOT EXISTS from_task_id UUID;

ALTER TABLE application_task_queue
    ADD CONSTRAINT application_task_queue_application_task_token_key UNIQUE (application_task_token),
    ADD CONSTRAINT application_task_queue_from_task_id_key UNIQUE (from_task_id),
    ADD CONSTRAINT application_task_queue_from_task_id_fkey FOREIGN KEY (from_task_id) REFERENCES application_task_queue (id);
-- +goose StatementEnd