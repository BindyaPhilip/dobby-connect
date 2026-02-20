package registry

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type RegistryResponse struct {
	ID                 uuid.UUID     `json:"id"`
	UserID             uuid.UUID     `json:"userId"`
	RegistrationNumber string        `json:"registrationNumber"`
	Type               string        `json:"type"`
	Name               string        `json:"name"`
	Email              string        `json:"email"`
	Phone              string        `json:"phone"`
	ClassificationID   uuid.UUID     `json:"classificationId"`
	PrimaryRegulatorID uuid.UUID     `json:"primaryRegulatorId"`
	IsBanking          bool          `json:"isBanking"`
	VillageID          uuid.UUID     `json:"villageId"`
	StreetAddress      string        `json:"streetAddress"`
	Category           []string      `json:"category"`
	NatureOfBusinessID uuid.NullUUID `json:"natureOfBusinessId"`
	DateOfEffect       string        `json:"dateOfEffect"`
	ApplicationID      uuid.UUID     `json:"applicationId"`
	Status             string        `json:"status"`
	CertificateStatus  string        `json:"certificateStatus"`
	CommencementDate   string        `json:"commencementDate"`
	CreatedAt          string        `json:"createdAt"`
	UpdatedAt          string        `json:"updatedAt"`
}

type CertificateResponse struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	RegistryID         uuid.UUID `json:"registryId"`
	UserID             uuid.UUID `json:"userId"`
	ApplicationID      uuid.UUID `json:"applicationId"`
	IsActive           bool      `json:"isActive"`
	IsBanking          bool      `json:"isBanking"`
	RegistrationDate   string    `json:"registrationDate"`
	IssueDate          string    `json:"issueDate"`
	ExpiryDate         string    `json:"expiryDate"`
	CreatedAt          string    `json:"createdAt"`
	UpdatedAt          string    `json:"updatedAt"`
	Filename           string    `json:"filename"`
	RegistrationNumber string    `json:"registrationNumber"`
}

type RenewCertificateResponse struct {
	TrackingNumber    string `json:"trackingNumber"`
	OldTrackingNumber string `json:"oldTrackingNumber"`
}

type ChangeResponse struct {
	Section   string           `json:"section"`
	FieldName string           `json:"fieldName"`
	Changes   utils.ChangeMade `json:"changes"`
}
