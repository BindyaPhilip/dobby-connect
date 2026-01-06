package certification

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type CertificationResponse struct {
	ID                 uuid.UUID            `json:"id"`
	ApplicationID      uuid.UUID            `json:"applicationId"`
	RegistryID         uuid.UUID            `json:"registryId"`
	Name               string               `json:"name"`
	Email              string               `json:"email"`
	Phone              string               `json:"phone"`
	TrackingNumber     string               `json:"trackingNumber"`
	Status             string               `json:"status"`
	Handlers           interface{}          `json:"handlers,omitempty"`
	CertificationType  db.CertificationType `json:"certificationType"`
	Sections           []string             `json:"sections"`
	ApplicantName      string               `json:"applicantName"`
	ApplicantEmail     string               `json:"applicantEmail"`
	ApplicantPhone     string               `json:"applicantPhone"`
	ApplicantPlace     string               `json:"applicantPlace"`
	RegistrationNumber string               `json:"registrationNumber"`
	RegistrationDate   string               `json:"registrationDate"`
	Purpose            string               `json:"purpose"`
	FileName           string               `json:"fileName"`
	CreatedAt          string               `json:"createdAt"`
	UpdatedAt          string               `json:"updatedAt"`
}

type FeesResponse struct {
	Amount float64 `json:"amount"`
}
