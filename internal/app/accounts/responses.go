package accounts

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type AccountResponse struct {
	ID             uuid.UUID           `json:"id"`
	UserID         uuid.UUID           `json:"userId"`
	TrackingNumber string              `json:"trackingNumber"`
	ApplicationID  uuid.UUID           `json:"applicationId"`
	Type           db.RegistrationType `json:"type"`
	Name           string              `json:"name"`
	FirstName      string              `json:"firstName"`
	LastName       string              `json:"lastName"`
	IsUgandan      bool                `json:"isUgandan"`
	Email          string              `json:"email"`
	Phone          string              `json:"phone"`
	CreatedAt      string              `json:"createdAt"`
	UpdatedAt      string              `json:"updatedAt"`
}
