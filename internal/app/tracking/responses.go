package tracking

import (
	"github.com/google/uuid"
	applicationqueue "github.com/govnet-pdpo/pdpo-core-api/internal/app/application_queue"
)

type TrackingResponse struct {
	Status      string                     `json:"status"`
	UserID      uuid.UUID                  `json:"userId"`
	Type        string                     `json:"type"`
	Data        applicationqueue.QueryData `json:"data"`
	Description string                     `json:"description"`
	CreatedAt   string                     `json:"createdAt"`
	Level       int64                      `json:"level"`
}
