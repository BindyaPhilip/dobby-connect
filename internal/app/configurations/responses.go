package configurations

import "github.com/google/uuid"

type ClassificationResponse struct {
	Description       string        `json:"description"`
	Id                uuid.UUID     `json:"id"`
	ParentId          uuid.NullUUID `json:"parentId"`
	Code              string        `json:"code"`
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
