package deregistration

import (
	"github.com/google/uuid"
)

type DeRegistrationResponse struct {
	ID                 uuid.UUID   `json:"id"`
	ApplicationID      uuid.UUID   `json:"applicationId"`
	RegistryID         uuid.UUID   `json:"registryId"`
	Name               string      `json:"name"`
	Email              string      `json:"email"`
	Phone              string      `json:"phone"`
	TrackingNumber     string      `json:"trackingNumber"`
	Status             string      `json:"status"`
	Handlers           interface{} `json:"handlers,omitempty"`
	ApplicantName      string      `json:"applicantName"`
	ApplicantEmail     string      `json:"applicantEmail"`
	ApplicantPhone     string      `json:"applicantPhone"`
	ApplicantTitle     string      `json:"applicantTitle"`
	Reason             string      `json:"reason"`
	DeletionPlan       string      `json:"deletionPlan"`
	AdditionalComments string      `json:"additionalComments"`
	CreatedAt          string      `json:"createdAt"`
	UpdatedAt          string      `json:"updatedAt"`
}
