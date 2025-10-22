package information_centers

import (
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type CategoryRequest struct {
	Id   string `json:"id"`
	Name string `json:"name" validate:"required"`
	Icon string `json:"icon"`
}

type ResourceRequest struct {
	Id          string                           `json:"id"`
	Title       string                           `json:"title" validate:"required"`
	CategoryID  string                           `json:"categoryId" validate:"required"`
	Type        db.InformationCenterResourceType `json:"type"`
	Description string                           `json:"description"`
	Filename    string                           `json:"filename"`
}

type ResourcePagedRequest struct {
	Limit       int32  `json:"limit"`
	Page        int32  `json:"page"`
	Search      string `json:"search"`
	Type        string `json:"type"`
	CategoryId  string `json:"categoryId"`
	IsPublished bool   `json:"isPublished"`
}
