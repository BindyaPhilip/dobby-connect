package configurations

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

type NatureOfBusinessRequest struct {
	Name string `json:"name"`
	Id   string `json:"id"`
}

type DpoTitleRequest struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type ProfessionalQualificationRequest struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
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

type DataDisclosurePurposeRequest struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type CountryRequest struct {
	Id   string `json:"id"`
	Name string `json:"name"`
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
