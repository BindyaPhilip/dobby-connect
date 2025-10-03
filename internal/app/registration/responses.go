package registration

import "github.com/google/uuid"

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type RegistrationResponse struct {
	TrackingNumber     string     `json:"trackingNumber"`
	Status             string     `json:"status"`
	Email              string     `json:"email"`
	Phone              string     `json:"phone"`
	ClassificationId   uuid.UUID  `json:"classificationId"`
	Classification     string     `json:"classification"`
	PrimaryRegulatorId *uuid.UUID `json:"primaryRegulatorId"`
	PrimaryRegulator   *string    `json:"primaryRegulator"`
	IsBanking          bool       `json:"isBanking"`
	VillageId          uuid.UUID  `json:"villageId"`
	Village            string     `json:"village"`
	StreetAddress      string     `json:"streetAddress"`
	Category           string     `json:"category"`
	NatureOfBusinessId uuid.UUID  `json:"natureOfBusinessId"`
	NatureOfBusiness   string     `json:"natureOfBusiness"`
	Type               string     `json:"type"`
	CreatedAt          string     `json:"createdAt"`
	UpdatedAt          string     `json:"updatedAt"`
}

type DataCollectionPurposeResponse struct {
	TrackingNumber         string    `json:"trackingNumber"`
	Purpose                string    `json:"purpose"`
	LawForDataCollectionId uuid.UUID `json:"lawForDataCollectionId"`
	LawForDataCollection   string    `json:"lawForDataCollection"`
	TotalRecords           int64     `json:"totalRecords"`
	PercentageAnnualGrowth float32   `json:"percentageAnnualGrowth"`
	RetentionPeriod        int64     `json:"retentionPeriod"`
}
type PersonBodyPurposeResponse struct {
	TrackingNumber string    `json:"trackingNumber"`
	PersonBodyID   uuid.UUID `json:"personBodyID"`
	PurposeID      uuid.UUID `json:"purposeID"`
}

type TransferResponse struct {
	TrackingNumber string    `json:"trackingNumber"`
	CountryID      uuid.UUID `json:"countryID"`
	Description    string    `json:"description"`
	Purpose        string    `json:"purpose"`
}

type DataDisclosureTransferResponse struct {
	TrackingNumber      string             `json:"trackingNumber"`
	TransferDataOutside bool               `json:"transferDataOutside"`
	Transfers           []TransferResponse `json:"transfers"`
}

type SecurityMeasuresResponse struct {
	TrackingNumber   string   `json:"trackingNumber"`
	SecurityMeasures []string `json:"securityMeasures"`
	PhysicalMeasures []string `json:"physicalMeasures"`
}

type DpoDetailsResponse struct {
	TrackingNumber    string   `json:"trackingNumber"`
	Email             string   `json:"email"`
	Phone             string   `json:"phone"`
	Type              string   `json:"type"`
	FirstName         string   `json:"firstName"`
	LastName          string   `json:"lastName"`
	YearsOfExperience int      `json:"yearsOfExperience"`
	OtherTitles       []string `json:"otherTitles"`
	VillageID         string   `json:"villageId"`
	TitleID           string   `json:"titleId"`

	// Relationships
	Memberships    []string `json:"memberships"`
	Certifications []string `json:"certifications"`
	Qualifications []string `json:"qualifications"`
}

type DataCategoryResponse struct {
	TrackingNumber string                       `json:"trackingNumber" validate:"required"`
	DataCategories []SingleDataCategoryResponse `json:"dataCategories" validate:"required"`
}

type SingleDataCategoryResponse struct {
	ItemId  string   `json:"itemId" validate:"required"`
	Options []string `json:"options" validate:"required"`
}
