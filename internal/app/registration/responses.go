package registration

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type ClassificationResponse struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
}

type RegistrationResponse struct {
	ID                 uuid.UUID                `json:"id"`
	ApplicationId      uuid.UUID                `json:"applicationId"`
	TrackingNumber     string                   `json:"trackingNumber"`
	RegistrationNumber string                   `json:"registrationNumber,omitempty"`
	EntityType         string                   `json:"entityType,omitempty"`
	OrganizationName   string                   `json:"organizationName,omitempty"`
	IdNumber           string                   `json:"idNumber,omitempty"`
	IdType             string                   `json:"idType,omitempty"`
	FirstName          string                   `json:"firstName,omitempty"`
	LastName           string                   `json:"lastName,omitempty"`
	Status             string                   `json:"status"`
	Email              string                   `json:"email"`
	Phone              string                   `json:"phone"`
	ClassificationId   uuid.UUID                `json:"classificationId"`
	Classifications    []ClassificationResponse `json:"classifications"`
	PrimaryRegulatorId uuid.UUID                `json:"primaryRegulatorId"`
	PrimaryRegulator   string                   `json:"primaryRegulator"`
	IsBanking          bool                     `json:"isBanking"`
	VillageId          uuid.UUID                `json:"villageId"`
	Address            AddressResponse          `json:"address"`
	NationalityId      uuid.UUID                `json:"nationalityId"`
	StreetAddress      string                   `json:"streetAddress"`
	Category           []string                 `json:"category"`
	NatureOfBusinessId uuid.UUID                `json:"natureOfBusinessId"`
	NatureOfBusiness   string                   `json:"natureOfBusiness"`
	Type               string                   `json:"type"`
	CreatedAt          string                   `json:"createdAt"`
	UpdatedAt          string                   `json:"updatedAt"`
}

type RegistrationRowResponse struct {
	ID                 uuid.UUID   `json:"id"`
	ApplicationId      uuid.UUID   `json:"applicationId"`
	Name               string      `json:"name"`
	TrackingNumber     string      `json:"trackingNumber"`
	Status             string      `json:"status"`
	Email              string      `json:"email"`
	Phone              string      `json:"phone"`
	Handlers           interface{} `json:"handlers,omitempty"`
	ClassificationId   uuid.UUID   `json:"classificationId"`
	Classification     string      `json:"classification"`
	PrimaryRegulatorId uuid.UUID   `json:"primaryRegulatorId"`
	PrimaryRegulator   string      `json:"primaryRegulator"`
	IsBanking          bool        `json:"isBanking"`
	VillageId          uuid.UUID   `json:"villageId"`
	Village            string      `json:"village"`
	StreetAddress      string      `json:"streetAddress"`
	Category           []string    `json:"category"`
	NatureOfBusinessId uuid.UUID   `json:"natureOfBusinessId"`
	NatureOfBusiness   string      `json:"natureOfBusiness"`
	Type               string      `json:"type"`
	CreatedAt          string      `json:"createdAt"`
	UpdatedAt          string      `json:"updatedAt"`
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

type SecurityMeasuresResponse struct {
	TrackingNumber   string                             `json:"trackingNumber"`
	SecurityMeasures []utils.SingleDataCategoryResponse `json:"securityMeasures"`
}

type IdName struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type AddressResponse struct {
	VillageId   uuid.UUID `json:"villageId"`
	Village     string    `json:"village"`
	ParishId    uuid.UUID `json:"parishId"`
	Parish      string    `json:"parish"`
	SubCountyId uuid.UUID `json:"subCountyId"`
	SubCounty   string    `json:"subCounty"`
	County      string    `json:"county"`
	CountyId    uuid.UUID `json:"countyId"`
	District    string    `json:"district"`
	DistrictId  uuid.UUID `json:"districtId"`
	CountryId   uuid.UUID `json:"countryId"`
	Country     string    `json:"country"`
}

type DpoDetailsResponse struct {
	TrackingNumber    string          `json:"trackingNumber"`
	Email             string          `json:"email"`
	Phone             string          `json:"phone"`
	Type              string          `json:"type"`
	FirstName         string          `json:"firstName"`
	LastName          string          `json:"lastName"`
	YearsOfExperience int             `json:"yearsOfExperience"`
	OtherTitles       []string        `json:"otherTitles"`
	VillageID         uuid.UUID       `json:"villageId"`
	Address           AddressResponse `json:"address"`
	TitleID           uuid.UUID       `json:"titleId"`
	TitleName         string          `json:"titleName"`
	// Relationships
	Memberships    []IdName `json:"memberships"`
	Certifications []IdName `json:"certifications"`
	Qualifications []IdName `json:"qualifications"`
}

type EntityRegistrationResponse struct {
	ID                 uuid.UUID `json:"id"`
	RegistrationNumber string    `json:"registrationNumber" validate:"required"`
	EntityType         string    `json:"entityType" validate:"required"`
	OrganizationName   string    `json:"organizationName" validate:"required"`
}

type IndividualRegistrationResponse struct {
	ID        uuid.UUID `json:"id"`
	IdNumber  string    `json:"idNumber" validate:"required"`
	IdType    string    `json:"idType" validate:"required"`
	FirstName string    `json:"firstName" validate:"required"`
	LastName  string    `json:"lastName" validate:"required"`
}

type DataCategoryResponse struct {
	TrackingNumber   string                             `json:"trackingNumber" validate:"required"`
	DataSources      []string                           `json:"dataSources"`
	OtherDescription string                             `json:"otherDescription"`
	DataCategories   []utils.SingleDataCategoryResponse `json:"dataCategories" validate:"required"`
}

type ChildrenDataCategoryResponse struct {
	TrackingNumber string                             `json:"trackingNumber" validate:"required"`
	DataCategories []utils.SingleDataCategoryResponse `json:"dataCategories" validate:"required"`
}

type AttachmentResponse struct {
	ID       uuid.UUID `json:"id"`
	Key      string    `json:"key"`
	FileName string    `json:"fileName"`
}

type AttachmentUploadResponse struct {
	TrackingNumber string               `json:"trackingNumber"`
	Attachments    []AttachmentResponse `json:"attachments"`
}

type DisclosureBodyAndPurposeResponse struct {
	ID          uuid.UUID `json:"id"`
	BodyID      uuid.UUID `json:"bodyId"`
	BodyName    string    `json:"bodyName"`
	PurposeID   uuid.UUID `json:"purposeId"`
	PurposeName string    `json:"purposeName"`
}

type DisclosureCountryAndPurposeResponse struct {
	ID          uuid.UUID `json:"id"`
	CountryID   uuid.UUID `json:"countryId"`
	CountryName string    `json:"countryName"`
	Description string    `json:"description"`
	Purpose     string    `json:"purpose"`
}

type DataDisclosureTransferResponse struct {
	TrackingNumber      string                                `json:"trackingNumber" validate:"required"`
	Bodies              []DisclosureBodyAndPurposeResponse    `json:"bodies"`
	TransferDataOutside bool                                  `json:"transferDataOutside"`
	Countries           []DisclosureCountryAndPurposeResponse `json:"countries"`
}

type QueryResponse struct {
	ID            uuid.UUID `json:"id"`
	ApplicationID uuid.UUID `json:"applicationId"`
	Status        string    `json:"status"`
	UserID        uuid.UUID `json:"userId"`
	Type          string    `json:"type"`
	Comment       string    `json:"comment"`
	CreatedAt     string    `json:"createdAt"`
	Data          QueryData `json:"data"`
}

type FeesResponse struct {
	Amount float64 `json:"amount"`
	Years  int     `json:"years"`
}
