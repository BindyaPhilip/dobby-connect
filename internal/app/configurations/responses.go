package configurations

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type ClassificationResponse struct {
	Id          uuid.UUID     `json:"id"`
	Code        string        `json:"code"`
	Description string        `json:"description"`
	ParentId    uuid.NullUUID `json:"parentId"`
	Status      string        `json:"status"`
}

type ComplaintTypeResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type NatureOfComplaintResponse struct {
	Id              uuid.UUID `json:"id"`
	ComplaintTypeId uuid.UUID `json:"complaintTypeId"`
	Name            string    `json:"name"`
}

type RegulatorResponse struct {
	Name   string    `json:"name"`
	Id     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

type ClassificationRegulatorResponse struct {
	Id                 uuid.UUID `json:"id"`
	ClassificationId   uuid.UUID `json:"classificationId"`
	RegulatorId        uuid.UUID `json:"regulatorId"`
	RegulatorName      string    `json:"regulatorName"`
	ClassificationName string    `json:"classificationName"`
}

type NatureOfBusinessResponse struct {
	Id               uuid.UUID `json:"id"`
	ClassificationId uuid.UUID `json:"classificationId"`
	Classification   string    `json:"classification"`
	Name             string    `json:"name"`
	Status           string    `json:"status"`
}

type DpoTitleResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type DpiaRiskResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}
type DpiaDataCollectionProcedureResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type AdequacyAssessmentSectionResponse struct {
	Id          uuid.UUID `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type EducationQualificationResponse struct {
	Id            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	ProvideCourse bool      `json:"provideCourse"`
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
	Status        string      `json:"status"`
}

type LawsForDataCollectionResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type BreachTypeResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type DisclosureBodyResponse struct {
	Id     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Status string    `json:"status"`
}

type DisclosurePurposeResponse struct {
	Id     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Status string    `json:"status"`
}

type BodyPurposeResponse struct {
	Id          uuid.UUID `json:"id"`
	BodyId      uuid.UUID `json:"bodyId"`
	PurposeId   uuid.UUID `json:"purposeId"`
	BodyName    string    `json:"bodyName"`
	PurposeName string    `json:"purposeName"`
}
type CountryResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type SettingResponse struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type TaxHeadResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type ServiceResponse struct {
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Cost      string    `json:"cost"`
	TaxHeadId string    `json:"taxHeadId"`
	Currency  string    `json:"currency"`
}

type ApplicationTaxHeadResponse struct {
	Id              uuid.UUID          `json:"id"`
	TaxHeadId       uuid.UUID          `json:"taxHeadId"`
	ApplicationType db.ApplicationType `json:"applicationType"`
	TaxHeadName     string             `json:"taxHeadName"`
	TaxHeadCode     string             `json:"taxHeadCode"`
}

type ServiceCostResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Currency    string    `json:"currency"`
	Amount      float64   `json:"amount"`
	IsSurcharge bool      `json:"isSurcharge"`
}

type BillableServiceResponse struct {
	Id              uuid.UUID          `json:"id"`
	ApplicationType db.ApplicationType `json:"applicationType"`
	ServiceCostId   uuid.UUID          `json:"serviceCostId"`
	ServiceCostName string             `json:"serviceCostName"`
	ServiceCostCode string             `json:"serviceCostCode"`
	Amount          float64            `json:"amount"`
	Currency        string             `json:"currency"`
	IsSurcharge     bool               `json:"isSurcharge"`
}
