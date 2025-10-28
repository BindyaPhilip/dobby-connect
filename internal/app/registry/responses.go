package registry

import (
	"github.com/google/uuid"
)

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type RegistryResponse struct {
	ID                 uuid.UUID `json:"id"`
	UserID             uuid.UUID `json:"userId"`
	LicenseNumber      string    `json:"licenseNumber"`
	RegistrationNumber string    `json:"registrationNumber"`
	LicenseNumber      string    `json:"licenseNumber"`
	Name               string    `json:"name"`
	Email              string    `json:"email"`
	Phone              string    `json:"phone"`
	TrackingNumber     string    `json:"trackingNumber"`
	ClassificationID   uuid.UUID `json:"classificationId"`
	PrimaryRegulatorID uuid.UUID `json:"primaryRegulatorId"`
	IsBanking          bool      `json:"isBanking"`
	VillageID          uuid.UUID `json:"villageId"`
	StreetAddress      string    `json:"streetAddress"`
	Category           string    `json:"category"`
	NatureOfBusinessID uuid.UUID `json:"natureOfBusinessId"`
	DateOfEffect       string    `json:"dateOfEffect"`
	ApplicationID      uuid.UUID `json:"applicationId"`
	Status             string    `json:"status"`
	CommencementDate   string    `json:"commencementDate"`
	CreatedAt          string    `json:"createdAt"`
	UpdatedAt          string    `json:"updatedAt"`
	Type               string    `json:"type"`
}

type LicenseResponse struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	RegistryID         uuid.UUID `json:"registryId"`
	UserID             uuid.UUID `json:"userId"`
	ApplicationID      uuid.UUID `json:"applicationId"`
	IsActive           bool      `json:"isActive"`
	RegistrationDate   string    `json:"registrationDate"`
	IssueDate          string    `json:"issueDate"`
	ExpiryDate         string    `json:"expiryDate"`
	CreatedAt          string    `json:"createdAt"`
	UpdatedAt          string    `json:"updatedAt"`
	LicenseNumber      string    `json:"licenseNumber"`
	Filename           string    `json:"filename"`
	RegistrationNumber string    `json:"registrationNumber"`
}

type RenewLicenseResponse struct {
	TrackingNumber    string `json:"trackingNumber"`
	OldTrackingNumber string `json:"oldTrackingNumber"`
}
