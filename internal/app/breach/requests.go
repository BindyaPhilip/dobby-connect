package breach

type CreateBreachRequest struct {
	TrackingNumber      string `json:"trackingNumber"`
	RegistryID          string `json:"registryId"`
	FirstName           string `json:"firstName"`
	LastName            string `json:"lastName"`
	EmailAddress        string `json:"emailAddress"`
	PhoneNumber         string `json:"phoneNumber"`
	OrganizationName    string `json:"organizationName"`
	OrganizationEmail   string `json:"organizationEmail"`
	OrganizationPhone   string `json:"organizationPhone"`
	OrganizationAddress string `json:"organizationAddress"`
	VillageID           string `json:"villageId"`
}

type BreachDetailsAndSubjectsRequest struct {
	TrackingNumber        string                      `json:"trackingNumber"`
	BreachDate            string                      `json:"breachDate"`
	Details               string                      `json:"details"`
	LikelyCauses          string                      `json:"likelyCauses"`
	AffectedDataSubjects  string                      `json:"affectedDataSubjects"`
	IndividualsAware      bool                        `json:"individualsAware"`
	AwarenessMethod       string                      `json:"awarenessMethod"`
	AwarenessDetails      string                      `json:"awarenessDetails"`
	IndividualsComplained bool                        `json:"individualsComplained"`
	ComplaintDetails      string                      `json:"complaintDetails"`
	ReportedToAuthorities bool                        `json:"reportedToAuthorities"`
	DataSubjects          []SingleDataCategoryRequest `json:"dataSubjects"`
	PersonalDataAffected  []SingleDataCategoryRequest `json:"personalDataAffected"`
}

type SingleDataCategoryRequest struct {
	ItemId  string   `json:"itemId" validate:"required"`
	Options []string `json:"options" validate:"required"`
}

type ContainmentRecoveryRequest struct {
	TrackingNumber         string              `json:"trackingNumber"`
	MeasuresBeforeBreach   string              `json:"measuresBeforeBreach"`
	PreventiveMeasures     []PreventiveMeasure `json:"preventiveMeasures"`
	RemedialActions        string              `json:"remedialActions"`
	MinimizedEffectTaken   bool                `json:"minimizedEffectTaken"`
	MinimizedEffectDetails string              `json:"minimizedEffectDetails"`
	DataRecovered          bool                `json:"dataRecovered"`
	DataRecoveryDetails    string              `json:"dataRecoveryDetails"`
}

type PreventiveMeasure struct {
	Description        string `json:"description" validate:"required"`
	ImplementationDate string `json:"implementationDate" validate:"required"`
}

type BreachConsequenceRequest struct {
	TrackingNumber    string `json:"trackingNumber"`
	ConsequenceTypeID string `json:"consequenceTypeId"`
	ScaleID           string `json:"scaleId"`
	Notes             string `json:"notes"`
}

type BreachGetConsequencesRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type BreachPotentialHarmsRequest struct {
	TrackingNumber string   `json:"trackingNumber"`
	HarmIDs        []string `json:"harmIds"`
	FirstName      string   `json:"firstName"`
	LastName       string   `json:"lastName"`
}

type BreachGetPotentialHarmsRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type CreateBreachAttachmentRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Key            string `json:"key"`
	FileName       string `json:"fileName"`
}
