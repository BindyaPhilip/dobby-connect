package applicationqueue

import (
	"github.com/google/uuid"
)

type AutoAssignmentRequest struct {
	ApplicationType string `json:"applicationType"`
	UserType        string `json:"userType"`
	ApprovalLevel   string `json:"approvalLevel"`
}

type ManualAssignmentRequest struct {
	TrackingNumber string    `json:"trackingNumber"`
	OfficerId      uuid.UUID `json:"officerId"`
}
