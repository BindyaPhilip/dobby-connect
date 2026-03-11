package registry

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type RegistryResponse struct {
	Id                 uuid.UUID `json:"id"`
	Email              string    `json:"email"`
	Phone              string    `json:"phone"`
	TrackingNumber     string    `json:"trackingNumber"`
	RegistrationNumber string    `json:"registrationNumber"`
	Type               string    `json:"type"`
	Name               string    `json:"name"`
	IsBanking          bool      `json:"isBanking"`
	Category           []string  `json:"category"`
	DateOfEffect       string    `json:"dateOfEffect"`
	Status             string    `json:"status"`
	CertificateStatus  string    `json:"certificateStatus"`
	CommencementDate   string    `json:"commencementDate"`
	StreetAddress      string    `json:"streetAddress"`
	CreatedAt          string    `json:"createdAt"`
	UpdatedAt          string    `json:"updatedAt"`
}

type RegistryRowResponse struct {
	Id                 uuid.UUID `json:"id"`
	Email              string    `json:"email"`
	Phone              string    `json:"phone"`
	TrackingNumber     string    `json:"trackingNumber"`
	RegistrationNumber string    `json:"registrationNumber"`
	Type               string    `json:"type"`
	Name               string    `json:"name"`
	IsBanking          bool      `json:"isBanking"`
	Category           []string  `json:"category"`
	DateOfEffect       string    `json:"dateOfEffect"`
	StreetAddress      string    `json:"streetAddress"`
	Status             string    `json:"status"`
	CertificateStatus  string    `json:"certificateStatus"`
	CommencementDate   string    `json:"commencementDate"`
	CreatedAt          string    `json:"createdAt"`
	UpdatedAt          string    `json:"updatedAt"`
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
	Filename           string    `json:"filename"`
	RegistrationNumber string    `json:"registrationNumber"`
	CreatedAt          string    `json:"createdAt"`
	UpdatedAt          string    `json:"updatedAt"`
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
