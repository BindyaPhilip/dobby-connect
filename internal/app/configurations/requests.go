package configurations

import "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"

type ClassificationsRequest struct {
	Id          string `json:"id"`
	Description string `json:"description" validate:"required"`
	ParentId    string `json:"parentId" validate:"required"`
	Code        string `json:"code"`
}

type RegulatorRequest struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type ClassificationRegulatorRequest struct {
	Id               string `json:"id"`
	ClassificationId string `json:"classificationId"`
	RegulatorId      string `json:"regulatorId"`
}
type NatureOfComplaintFilter struct {
	ComplaintTypeId string `json:"complaintTypeId"`
	Search          string `json:"search"`
}

type NatureOfBusinessRequest struct {
	Id               string `json:"id"`
	ClassificationId string `json:"classificationId"`
	Name             string `json:"name"`
}
type NatureOfBusinessFilter struct {
	ClassificationId string `json:"classificationId"`
	Search           string `json:"search"`
}
type ClassificationRegulatorFilter struct {
	ClassificationId string `json:"classificationId"`
}

type DisclosureBodyPurposeFilter struct {
	BodyId string `json:"bodyId"`
}

type BodyPurposeRequest struct {
	Id        string `json:"Id"`
	BodyId    string `json:"bodyId"`
	PurposeId string `json:"purposeId"`
}

type DpoTitleRequest struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type EducationQualificationRequest struct {
	Id            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Status        string `json:"status"`
	ProvideCourse bool   `json:"provideCourse"`
}

type ProfessionalCertificationRequest struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type ProfessionalMembershipRequest struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type DataToBeCollectedRequest struct {
	Id            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	SelectionType string   `json:"selectionType"`
	Position      int64    `json:"position"`
	Options       []string `json:"options"`
	Scope         string   `json:"scope"`
}

type LawsForDataCollectionRequest struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
type TaxHeadRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type ApplicationTaxHeadRequest struct {
	ApplicationType db.ApplicationType `json:"applicationType"`
	TaxHeadId       string             `json:"taxHeadId"`
}

type ServiceRequest struct {
	Name      string `json:"name"`
	Code      string `json:"code"`
	Cost      string `json:"cost"`
	TaxHeadId string `json:"taxHeadId"`
	Currency  string `json:"currency"`
}

type BreachTypeRequest struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type DataDisclosurePersonBodyRequest struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type DisclosurePurposeRequest struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type CountryRequest struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Setting struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type SettingsRequest struct {
	Settings []Setting `json:"settings"`
}

type DataCollectionFilter struct {
	Search string `json:"search"`
	Scope  string `json:"scope"`
	Status string `json:"status"`
}

type ClassificationFilter struct {
	Search        string `json:"search"`
	ChildrenLevel int64  `json:"childrenLevel"`
	ParentID      int64  `json:"parentId"`
}

type Stamp struct {
	StampFileName string `json:"stampFileName"`
}

type ServiceCostRequest struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Currency    string  `json:"currency"`
	Amount      float64 `json:"amount"`
	IsSurcharge bool    `json:"isSurcharge"`
}

type BillableServiceRequest struct {
	Id              string             `json:"id"`
	ApplicationType db.ApplicationType `json:"applicationType"`
	ServiceCostId   string             `json:"serviceCostId"`
}

type BillableServiceFilter struct {
	ApplicationType string `json:"applicationType"`
}
