package remedial_action

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/jackc/pgtype"
)

type RemedialActionPlanResponse struct {
	ID                uuid.UUID          `json:"id"`
	ApplicationID     uuid.UUID          `json:"applicationId"`
	ApplicationType   db.ApplicationType `json:"applicationType"`
	FileName          string             `json:"fileName"`
	Description       string             `json:"description"`
	TrackingNumber    string             `json:"trackingNumber"`
	ApplicationStatus string             `json:"applicationStatus"`
	CreatedAt         string             `json:"createdAt"`
	UpdatedAt         string             `json:"updatedAt"`
}

type RemedialActionPlanRowResponse struct {
	ID                uuid.UUID          `json:"id"`
	TrackingNumber    string             `json:"trackingNumber"`
	ApplicationStatus string             `json:"applicationStatus"`
	ApplicationID     uuid.UUID          `json:"applicationId"`
	ApplicationType   db.ApplicationType `json:"applicationType"`

	FileName    string       `json:"fileName"`
	Description string       `json:"description"`
	Overview    string       `json:"overview"`
	ReportMonth int64        `json:"reportMonth"`
	ReportYear  string       `json:"reportYear"`
	Handlers    pgtype.JSONB `json:"handlers"`
	CreatedAt   string       `json:"createdAt"`
	UpdatedAt   string       `json:"updatedAt"`
}

type ComplianceRemedialPlanRowResponse struct {
	ID                uuid.UUID    `json:"id"`
	TrackingNumber    string       `json:"trackingNumber"`
	ApplicationID     uuid.UUID    `json:"applicationId"`
	ApplicationStatus string       `json:"applicationStatus"`
	Name              string       `json:"name"`
	Email             string       `json:"email"`
	Phone             string       `json:"phone"`
	FileName          string       `json:"fileName"`
	Description       string       `json:"description"`
	ComplianceID      uuid.UUID    `json:"complianceId"`
	Overview          string       `json:"overview"`
	ReportMonth       int64        `json:"reportMonth"`
	ReportYear        string       `json:"reportYear"`
	Handlers          pgtype.JSONB `json:"handlers"`
	CreatedAt         string       `json:"createdAt"`
	UpdatedAt         string       `json:"updatedAt"`
}
type DpiaRemedialPlanRowResponse struct {
	ID                            uuid.UUID    `json:"id"`
	ApplicationID                 uuid.UUID    `json:"applicationId"`
	ApplicationStatus             string       `json:"applicationStatus"`
	TrackingNumber                string       `json:"trackingNumber"`
	Name                          string       `json:"name"`
	Email                         string       `json:"email"`
	Phone                         string       `json:"phone"`
	FileName                      string       `json:"fileName"`
	Description                   string       `json:"description"`
	DpiaID                        uuid.UUID    `json:"dpiaId"`
	CompanyProcessingBenefits     string       `json:"companyProcessingBenefits"`
	DataCollectedSecondaryPurpose string       `json:"dataCollectedSecondaryPurpose"`
	FunctionCreepPrevention       string       `json:"functionCreepPrevention"`
	ProcessingActivityDescription string       `json:"processingActivityDescription"`
	ProcessingActivityLegalBasis  string       `json:"processingActivityLegalBasis"`
	SecondaryProcessingLegalBasis string       `json:"secondaryProcessingLegalBasis"`
	Handlers                      pgtype.JSONB `json:"handlers"`
	CreatedAt                     string       `json:"createdAt"`
	UpdatedAt                     string       `json:"updatedAt"`
}
