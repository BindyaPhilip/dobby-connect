package information_centers

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type CategoryResponse struct {
	Id            uuid.UUID `json:"id"`
	Name          string    `json:"name" validate:"required"`
	Icon          string    `json:"icon"`
	ResourceCount int64     `json:"resource_count"`
}

type ResourceResponse struct {
	Id          uuid.UUID                        `json:"id"`
	Title       string                           `json:"title" validate:"required"`
	CategoryID  uuid.UUID                        `json:"categoryId" validate:"required"`
	Type        db.InformationCenterResourceType `json:"type"`
	Description string                           `json:"description"`
	Filename    string                           `json:"filename"`
	CreatedAt   string                           `json:"createdAt"`
	UpdatedAt   string                           `json:"updatedAt"`
}
