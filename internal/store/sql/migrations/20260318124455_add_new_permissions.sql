-- +goose Up
-- +goose StatementBegin
INSERT INTO auth.permissions (id, name) VALUES
    ('80e7f49c-b89b-4eaa-ab37-113c3d2be962', 'admin.task-management.view'),
    ('214fcbec-dd2a-4431-b557-0f367be05cef', 'admin.dashboard.kpis.view'),
    ('18de806b-fcbd-4756-a8f6-171d1ad560de', 'admin.dashboard.revenue.view'),
    ('cf88ec6f-a830-43eb-8ec6-1d33810f1c9e','admin.dashboard.performance.view'),
    ('3cd81570-2e9d-481a-a608-4c8b5c063b88','admin.dashboard.service-analytics.view'),
    ('e232dd81-0eb7-4a6d-aebb-9a1b0744d0b3','admin.dashboard.review-pipeline.view'),
    ('4ee30866-2417-4edb-abae-57edfb782440','admin.dashboard.application-status.view'),
    ('38042921-30e6-42f2-a85f-f66c91e70b4d', 'admin.dashboard.queried-applications.view'),
    ('522ef6c7-741e-4c77-844e-573186600f33','admin.dashboard.expiration-alerts.view'),
    ('8eeaf733-5439-47a0-b8ee-30f5a56f1be2','admin.dashboard.refresh');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
TRUNCATE TABLE auth.permissions;
-- +goose StatementEnd