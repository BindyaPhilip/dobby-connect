package applicationqueue

import "github.com/google/uuid"

type ApplicationResponse struct {
	ID             uuid.UUID `json:"id"`
	TaskID         uuid.UUID `json:"taskId"`
	TrackingNumber string    `json:"trackingNumber"`
	ApprovalLevel  int64     `json:"approvalLevel"`
	FromUserID     uuid.UUID `json:"fromUserId"`
	UserID         uuid.UUID `json:"userId"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	CreatedAt      string    `json:"createdAt"`
	UpdatedAt      string    `json:"updatedAt"`
}
