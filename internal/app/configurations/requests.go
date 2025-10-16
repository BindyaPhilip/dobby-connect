package configurations

import "github.com/google/uuid"

type ClassificationsRequest struct {
	Id          uuid.UUID `json:"id"`
	Description string    `json:"description" validate:"required"`
	ParentId    uuid.UUID `json:"parentId"`
	Code        string    `json:"code"`
}

type RegulatorRequest struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type NatureOfBusinessRequest struct {
	Name string    `json:"name"`
	Id   uuid.UUID `json:"id"`
}

type DpoTitleRequest struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type ProfessionalQualificationRequest struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type ProfessionalCertificationRequest struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type ProfessionalMembershipRequest struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type DataToBeCollectedRequest struct {
	Id            uuid.UUID   `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	SelectionType string      `json:"selectionType"`
	Options       interface{} `json:"options"`
}

type LawsForDataCollectionRequest struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type DataDisclosurePersonBodyRequest struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type DataDisclosurePurposeRequest struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type CountryRequest struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
