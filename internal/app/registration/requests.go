package registration

type EntityRegistrationRequest struct {
	//For all
	Email              string `json:"email" validate:"required|email"`
	Phone              string `json:"phone" validate:"required"`
	ClassificationId   string `json:"classificationId" validate:"required"`
	PrimaryRegulatorId string `json:"primaryRegulatorId" validate:"required"`
	IsBanking          bool   `json:"isBanking" validate:"required"`
	VillageId          string `json:"villageId" validate:"required"`
	StreetAddress      string `json:"streetAddress" validate:"required"`
	Category           string `json:"category" validate:"required"`
	NatureOfBusinessId string `json:"natureOfBusinessId" validate:"required"`

	RegistrationNumber string `json:"registrationNumber" validate:"required"`
	EntityType         string `json:"entityType" validate:"required"`
	OrganizationName   string `json:"organizationName" validate:"required"`
}

type IndividualRegistrationRequest struct {
	//For all
	Email              string `json:"email" validate:"required|email"`
	Phone              string `json:"phone" validate:"required"`
	ClassificationId   string `json:"classificationId" validate:"required"`
	PrimaryRegulatorId string `json:"primaryRegulatorId" validate:"required"`
	IsBanking          bool   `json:"isBanking" validate:"required"`
	VillageId          string `json:"villageId" validate:"required"`
	StreetAddress      string `json:"streetAddress" validate:"required"`
	Category           string `json:"category" validate:"required"`
	NatureOfBusinessId string `json:"natureOfBusinessId" validate:"required"`

	IdNumber  string `json:"idNumber" validate:"required"`
	IdType    string `json:"idType" validate:"required"`
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
}

type DpoDetailsRequest struct {
	TrackingNumber    string   `json:"trackingNumber" validate:"required"`
	Email             string   `json:"email" validate:"required"`
	Phone             string   `json:"phone" validate:"required"`
	Type              string   `json:"type" validate:"required"`
	FirstName         string   `json:"firstName" validate:"required"`
	LastName          string   `json:"lastName" validate:"required"`
	YearsOfExperience int      `json:"yearsOfExperience"`
	OtherTitles       []string `json:"otherTitles"`
	VillageID         string   `json:"villageId" validate:"required"`
	TitleID           string   `json:"titleId" validate:"required"`

	// Relationships
	Memberships    []string `json:"memberships" validate:"required"`
	Certifications []string `json:"certifications" validate:"required"`
	Qualifications []string `json:"qualifications" validate:"required"`
}

type DataCategoryRequest struct {
	TrackingNumber string                      `json:"trackingNumber" validate:"required"`
	DataCategories []SingleDataCategoryRequest `json:"dataCategories" validate:"required"`
}

type SingleDataCategoryRequest struct {
	ItemId  string   `json:"itemId" validate:"required"`
	Options []string `json:"options" validate:"required"`
}
type DataCollectionPurposeRequest struct {
	TrackingNumber         string  `json:"trackingNumber" validate:"required"`
	Purpose                string  `json:"purpose" validate:"required"`
	LawForDataCollectionId string  `json:"lawForDataCollectionId" validate:"required"`
	TotalRecords           int64   `json:"totalRecords" validate:"required"`
	PercentageAnnualGrowth float32 `json:"percentageAnnualGrowth" validate:"required"`
	RetentionPeriod        int64   `json:"retentionPeriod" validate:"required"`
}
