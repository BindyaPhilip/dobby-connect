-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_application_handlers(app_id UUID)
    RETURNS JSONB AS $$
SELECT COALESCE(
               JSONB_AGG(
                       JSONB_BUILD_OBJECT(
                               'name', ac.name,
                               'status', atq.status,
                               'approvalLevel', atq.approval_level,
                               'type', atq.type,
                               'createdAt', atq.created_at
                       ) ORDER BY atq.created_at DESC
               ),
               '[]'::jsonb
       )
FROM application_task_queue atq
         JOIN auth.user_profiles ac ON ac.user_id = atq.to_user_id
WHERE atq.application_id = app_id;
$$ LANGUAGE sql STABLE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS get_application_handlers(UUID);
-- +goose StatementEnd
