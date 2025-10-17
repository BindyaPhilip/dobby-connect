package registration

import (
	"github.com/google/uuid"
)

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type ComplainceResponse struct {
	ApplicationId  uuid.UUID `json:"applicationId"`
	TrackingNumber string    `json:"trackingNumber"`
	CreatedAt      string    `json:"createdAt"`
	UpdatedAt      string    `json:"updatedAt"`
}
