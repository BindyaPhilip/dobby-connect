package remedial_action

import (
	"github.com/google/uuid"
)

type RemedialActionPlanResponse struct {
	ID                       uuid.UUID   `json:"id"`
	ApplicationId            uuid.UUID   `json:"applicationId"`
	ComplianceId             uuid.UUID   `json:"complianceId"`
	Name                     string      `json:"name,omitempty"`
	Email                    string      `json:"email,omitempty"`
	Description              string      `json:"description"`
	Handlers                 interface{} `json:"handlers,omitempty"`
	Phone                    string      `json:"phone,omitempty"`
	TrackingNumber           string      `json:"trackingNumber"`
	ComplianceTrackingNumber string      `json:"complianceTrackingNumber,omitempty"`
	Status                   string      `json:"status"`
	Filename                 string      `json:"filename,omitempty"`
	CreatedAt                string      `json:"createdAt"`
	UpdatedAt                string      `json:"updatedAt"`
}

type QueryResponse struct {
	ID            uuid.UUID `json:"id"`
	ApplicationID uuid.UUID `json:"applicationId"`
	Status        string    `json:"status"`
	UserID        uuid.UUID `json:"userId"`
	Type          string    `json:"type"`
	Comment       string    `json:"comment"`
	CreatedAt     string    `json:"createdAt"`
}
