package applicationqueue

import "github.com/google/uuid"

type ApplicationResponse struct {
	ID                 uuid.UUID `json:"id"`
	TaskID             uuid.UUID `json:"taskID"`
	TrackingNumber     string    `json:"trackingNumber"`
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	CreatedAt          string    `json:"createdAt"`
	UpdatedAt          string    `json:"updatedAt"`
	RegistrationNumber string    `json:"registrationNumber"`
}
