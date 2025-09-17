package configurations

import "github.com/google/uuid"

type ClassificationResponse struct {
	Description       string        `json:"description"`
	Id                uuid.UUID     `json:"id"`
	ParentId          uuid.NullUUID `json:"parentId"`
	ParentDescription *string       `json:"parentDescription"`
}

type RegulatorResponse struct {
	Name string    `json:"name"`
	Id   uuid.UUID `json:"id"`
}

type NatureOfBusinessResponse struct {
	Name string    `json:"name"`
	Id   uuid.UUID `json:"id"`
}
