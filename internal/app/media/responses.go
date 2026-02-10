package media

import (
	"github.com/google/uuid"
)

type CollectionResponse struct {
	Id      string   `json:"id"`
	Name    string   `json:"name" validate:"required"`
	Caption string   `json:"caption"`
	Files   []string `json:"files"`
}

type CollectionRowResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Caption      string    `json:"caption"`
	FeatureImage string    `json:"featureImage"`
	CreatedAt    string    `json:"createdAt"`
	UpdatedAt    string    `json:"updatedAt"`
}
