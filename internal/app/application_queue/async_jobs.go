package applicationqueue

import (
	"context"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// jobEnqueuer is implemented by *river.Client[pgx.Tx] but hides the pgx/v5 type parameter,
// so service.go does not need to import jackc/pgx/v5 directly.
type jobEnqueuer interface {
	InsertMany(ctx context.Context, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error)
}

// NotificationOnlyArgs sends a single notification with no document generation.
// Used for RemedialActionPlan, DeRegistration, Audit approvals, and QueryApplication.
type NotificationOnlyArgs struct {
	Template    string         `json:"template"`
	Name        string         `json:"name"`
	Email       string         `json:"email"`
	Phone       string         `json:"phone"`
	Data        map[string]any `json:"data"`
	Attachments []string       `json:"attachments,omitempty"`
}

func (NotificationOnlyArgs) Kind() string { return "notification_only" }

// BreachApprovalArgs generates the breach investigation report then sends a notification.
type BreachApprovalArgs struct {
	ApplicationID  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
	UserID         uuid.UUID `json:"userId"`
	SignatoryName  string    `json:"signatoryName"`
}

func (BreachApprovalArgs) Kind() string { return "breach_approval" }

// ComplaintApprovalArgs generates the complaint decision document, saves the filename,
// then sends a notification.
type ComplaintApprovalArgs struct {
	ApplicationID  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
	UserID         uuid.UUID `json:"userId"`
	SignatoryName  string    `json:"signatoryName"`
}

func (ComplaintApprovalArgs) Kind() string { return "complaint_approval" }

// ComplianceApprovalArgs generates the compliance report, saves the filename,
// then sends a notification.
type ComplianceApprovalArgs struct {
	ApplicationID  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
	UserID         uuid.UUID `json:"userId"`
	SignatoryName  string    `json:"signatoryName"`
}

func (ComplianceApprovalArgs) Kind() string { return "compliance_approval" }

// DpiaApprovalArgs generates the DPIA report then sends a notification.
type DpiaApprovalArgs struct {
	ApplicationID  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
	UserID         uuid.UUID `json:"userId"`
	SignatoryName  string    `json:"signatoryName"`
}

func (DpiaApprovalArgs) Kind() string { return "dpia_approval" }

// RegistrationApprovalArgs generates the registration certificate, signs it,
// updates the certificate filename, then sends a notification.
type RegistrationApprovalArgs struct {
	ApplicationID uuid.UUID `json:"applicationId"`
	CertificateID uuid.UUID `json:"certificateId"`
	UserID        uuid.UUID `json:"userId"`
	SignatoryName string    `json:"signatoryName"`
	AppType       string    `json:"appType"` // REGISTRATION, RENEWAL, or CHANGE_OF_PARTICULARS
}

func (RegistrationApprovalArgs) Kind() string { return "registration_approval" }

// AdequacyAssessmentApprovalArgs generates the letter of no objection then sends a notification.
type AdequacyAssessmentApprovalArgs struct {
	ApplicationID  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
	UserID         uuid.UUID `json:"userId"`
	SignatoryName  string    `json:"signatoryName"`
}

func (AdequacyAssessmentApprovalArgs) Kind() string { return "adequacy_assessment_approval" }

// DocumentCertificationApprovalArgs stamps/certifies all requested documents
// then creates attachment records and sends a notification.
type DocumentCertificationApprovalArgs struct {
	ApplicationID  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
}

func (DocumentCertificationApprovalArgs) Kind() string { return "document_certification_approval" }
