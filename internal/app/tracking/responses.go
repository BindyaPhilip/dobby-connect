package tracking

import (
	"github.com/google/uuid"
)

type TrackingResponse struct {
	Status      string    `json:"status"`
	UserID      uuid.UUID `json:"userId"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   string    `json:"createdAt"`
	Level       int64     `json:"level"`
}
