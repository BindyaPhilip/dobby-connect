-- +goose Up
-- +goose StatementBegin
INSERT INTO auth.permissions(name)
VALUES ('admin.registrations.view'),
       ('admin.renewals.view'),
       ('admin.users.view'),
       ('admin.registry.view'),
       ('admin.billing.view'),
       ('admin.settings.view'),
       ('admin.mediacenter.view'),
       ('admin.infocenter.view'),
       ('admin.dashboard.view'),
       ('admin.users.admins'),
       ('admin.users.entities'),
       ('admin.compliance.view'),
       ('approval.type.legal'),
       ('approval.type.technical'),
       ('approval.type.compliance'),
       ('approval.level.officer'),
       ('approval.level.manager'),
       ('approval.level.director'),
       ('registrations.approve'),
       ('renewals.approve'),
       ('change-of-particulars.approve'),
       ('admin.change-of-particulars.view'),
       ('admin.complaints.view'),
       ('complaints.approve'),
       ('remedial-action-plans.approve'),
       ('admin.remedial-action-plans.view'),
       ('compliance.approve'),
       ('admin.breach-reports.view'),
       ('breach-reports.approve'),
       ('deregistration.approve'),
       ('admin.deregistrations.view'),
       ('document-certification.approve'),
       ('admin.document-certification.view'),
       ('dpia.approve'),
       ('admin.dpia.view'),
       ('adequacy-assessment.approve'),
       ('admin.adequacy-assessment.view'),
       ('admin.audits.view'),
       ('audits.approve'),
       ('inspections.approve'),
       ('admin.inspections.view')
ON CONFLICT (name) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
