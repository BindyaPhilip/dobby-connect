package applicationqueue

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type TaskResponse struct {
	ID             uuid.UUID `json:"id"`
	TaskID         uuid.UUID `json:"taskId"`
	ApplicationID  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
	ApprovalLevel  int64     `json:"approvalLevel"`
	FromUserID     uuid.UUID `json:"fromUserId"`
	UserID         uuid.UUID `json:"userId"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	CreatedAt      string    `json:"createdAt"`
	UpdatedAt      string    `json:"updatedAt"`
}

type PendingActionResponse struct {
	ID                uuid.UUID `json:"id"`
	ApplicationID     uuid.UUID `json:"applicationId"`
	ApplicationStatus string    `json:"applicationStatus"`
	TrackingNumber    string    `json:"trackingNumber"`
	ApprovalLevel     int64     `json:"approvalLevel"`
	UserType          string    `json:"userType"`
}

type ApplicationTaskQueueResponse struct {
	ID             uuid.UUID                     `json:"id"`
	ApplicationID  uuid.UUID                     `json:"applicationId"`
	TrackingNumber string                        `json:"trackingNumber"`
	FromUserID     uuid.UUID                     `json:"fromUserId"`
	ToUserID       uuid.UUID                     `json:"toUserId"`
	Type           db.ApplicationTaskQueueType   `json:"type"`
	Status         db.ApplicationTaskQueueStatus `json:"status"`
	ApprovalLevel  int64                         `json:"approvalLevel"`
}

type ApplicationTaskRow struct {
	ID                uuid.UUID                     `json:"id"`
	ApplicationID     uuid.UUID                     `json:"applicationId"`
	FromUserID        uuid.NullUUID                 `json:"fromUserId"`
	Type              db.ApplicationTaskQueueType   `json:"type"`
	Status            db.ApplicationTaskQueueStatus `json:"status"`
	CreatedAt         string                        `json:"createdAt"`
	UpdatedAt         string                        `json:"updatedAt"`
	ToUserID          uuid.NullUUID                 `json:"toUserId"`
	ApprovalLevel     int64                         `json:"approvalLevel"`
	ApplicationStatus string                        `json:"applicationStatus"`
	ToUser            string                        `json:"toUser"`
	FromUser          string                        `json:"fromUser"`
	TrackingNumber    string                        `json:"trackingNumber"`
}

type QueryResponse struct {
	ID            uuid.UUID     `json:"id"`
	ApplicationID uuid.UUID     `json:"applicationId"`
	Status        string        `json:"status"`
	UserID        uuid.NullUUID `json:"userId"`
	Type          string        `json:"type"`
	Comment       string        `json:"comment"`
	Sections      []Section     `json:"sections"`
	CreatedAt     string        `json:"createdAt"`
}


type QueryConversationMessage struct {
	ID uuid.UUID `json:"id"`
	Source string `json:"source"`
	Comment string `json:"comment"`
	Sections []Section `json:"sections"`
	CreatedAt string `json:"createdAt"`
}
