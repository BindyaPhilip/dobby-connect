package configurations

import "github.com/google/uuid"

type ClassificationResponse struct {
	Id          uuid.UUID     `json:"id"`
	Code        string        `json:"code"`
	Description string        `json:"description"`
	ParentId    uuid.NullUUID `json:"parentId"`
}

type RegulatorResponse struct {
	Name string    `json:"name"`
	Id   uuid.UUID `json:"id"`
}

type NatureOfBusinessResponse struct {
	Name string    `json:"name"`
	Id   uuid.UUID `json:"id"`
}

type DpoTitleResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type ProfessionalQualificationResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type ProfessionalCertificationResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type ProfessionalMembershipResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type DataToBeCollectedResponse struct {
	Id            uuid.UUID   `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	SelectionType string      `json:"selectionType"`
	Options       interface{} `json:"options"`
	Position      int64       `json:"position"`
	Scope         string      `json:"scope"`
}

type LawsForDataCollectionResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type DataDisclosurePersonBodyResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type DataDisclosurePurposeResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type CountryResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
