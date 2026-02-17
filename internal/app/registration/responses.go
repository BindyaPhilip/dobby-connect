package registration

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/configurations"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type RegistrationResponse struct {
	ID                    string                                  `json:"id"`
	ApplicationId         string                                  `json:"applicationId"`
	TrackingNumber        string                                  `json:"trackingNumber"`
	RegistrationNumber    string                                  `json:"registrationNumber,omitempty"`
	EntityType            string                                  `json:"entityType,omitempty"`
	Name                  string                                  `json:"name"`
	OrganizationName      string                                  `json:"organizationName,omitempty"`
	IdNumber              string                                  `json:"idNumber,omitempty"`
	IdType                string                                  `json:"idType,omitempty"`
	FirstName             string                                  `json:"firstName,omitempty"`
	LastName              string                                  `json:"lastName,omitempty"`
	Status                string                                  `json:"status"`
	Email                 string                                  `json:"email"`
	Phone                 string                                  `json:"phone"`
	ClassificationId      string                                  `json:"classificationId"`
	Classifications       []configurations.ClassificationResponse `json:"classifications"`
	PrimaryRegulatorId    uuid.NullUUID                           `json:"primaryRegulatorId"`
	PrimaryRegulator      string                                  `json:"primaryRegulator"`
	SecondaryRegulatorId  uuid.NullUUID                           `json:"secondaryRegulatorId"`
	SecondaryRegulator    string                                  `json:"secondaryRegulator"`
	IsBanking             bool                                    `json:"isBanking"`
	VillageId             string                                  `json:"villageId"`
	CountryId             string                                  `json:"countryId"`
	AddressDescription    string                                  `json:"addressDescription"`
	Address               addresses.AddressResponse               `json:"address"`
	NationalityId         string                                  `json:"nationalityId"`
	Nationality           string                                  `json:"nationality"`
	StreetAddress         string                                  `json:"streetAddress"`
	Category              []string                                `json:"category"`
	NatureOfBusinessId    string                                  `json:"natureOfBusinessId"`
	NatureOfBusiness      string                                  `json:"natureOfBusiness"`
	OtherNatureOfBusiness string                                  `json:"otherNatureOfBusiness"`
	Type                  string                                  `json:"type"`
	CreatedAt             string                                  `json:"createdAt"`
	UpdatedAt             string                                  `json:"updatedAt"`
}

type RegistrationRowResponse struct {
	ID                   string      `json:"id"`
	ApplicationId        string      `json:"applicationId"`
	Name                 string      `json:"name"`
	TrackingNumber       string      `json:"trackingNumber"`
	Status               string      `json:"status"`
	Email                string      `json:"email"`
	Phone                string      `json:"phone"`
	Handlers             interface{} `json:"handlers,omitempty"`
	ClassificationId     string      `json:"classificationId"`
	Classification       string      `json:"classification"`
	PrimaryRegulatorId   string      `json:"primaryRegulatorId"`
	PrimaryRegulator     string      `json:"primaryRegulator"`
	SecondaryRegulatorId string      `json:"secondaryRegulatorId"`
	SecondaryRegulator   string      `json:"secondaryRegulator"`
	IsBanking            bool        `json:"isBanking"`
	VillageId            string      `json:"villageId"`
	CountryId            string      `json:"countryId"`
	AddressDescription   string      `json:"addressDescription"`
	Village              string      `json:"village"`
	StreetAddress        string      `json:"streetAddress"`
	Category             []string    `json:"category"`
	NatureOfBusinessId   string      `json:"natureOfBusinessId"`
	NatureOfBusiness     string      `json:"natureOfBusiness"`
	Type                 string      `json:"type"`
	CreatedAt            string      `json:"createdAt"`
	UpdatedAt            string      `json:"updatedAt"`
}

type LawForDataCollectionResponse struct {
	Id      uuid.UUID `json:"id"`
	LawId   uuid.UUID `json:"lawId"`
	LawName string    `json:"lawName"`
}
type DataCollectionPurposeResponse struct {
	TrackingNumber        string                         `json:"trackingNumber"`
	Purpose               string                         `json:"purpose"`
	LawsForDataCollection []LawForDataCollectionResponse `json:"lawsForDataCollection"`
	RetentionPeriod       string                         `json:"retentionPeriod"`
}
type PersonBodyPurposeResponse struct {
	TrackingNumber string `json:"trackingNumber"`
	PersonBodyID   string `json:"personBodyID"`
	PurposeID      string `json:"purposeID"`
}

type SecurityMeasuresResponse struct {
	TrackingNumber string                             `json:"trackingNumber"`
	DataCategories []utils.SingleDataCategoryResponse `json:"dataCategories"`
}

type IdName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type EducationQualificationsResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Course string `json:"course"`
}

type DpoDetailsResponse struct {
	TrackingNumber     string                    `json:"trackingNumber"`
	Email              string                    `json:"email"`
	Phone              string                    `json:"phone"`
	Type               string                    `json:"type"`
	FirstName          string                    `json:"firstName"`
	LastName           string                    `json:"lastName"`
	YearsOfExperience  string                    `json:"yearsOfExperience"`
	OtherTitles        []string                  `json:"otherTitles"`
	VillageID          string                    `json:"villageId"`
	CountryId          string                    `json:"countryId"`
	AddressDescription string                    `json:"addressDescription"`
	Address            addresses.AddressResponse `json:"address"`
	TitleID            string                    `json:"titleId"`
	TitleName          string                    `json:"titleName"`
	// Relationships
	Memberships    []IdName                          `json:"memberships"`
	Certifications []IdName                          `json:"certifications"`
	Qualifications []EducationQualificationsResponse `json:"qualifications"`
}

type EntityRegistrationResponse struct {
	ID                 string `json:"id"`
	RegistrationNumber string `json:"registrationNumber" validate:"required"`
	EntityType         string `json:"entityType" validate:"required"`
	OrganizationName   string `json:"organizationName" validate:"required"`
}

type IndividualRegistrationResponse struct {
	ID         string `json:"id"`
	IdNumber   string `json:"idNumber"`
	IdType     string `json:"idType"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
	LastName   string `json:"lastName"`
}

type DataCategoryResponse struct {
	TrackingNumber   string                             `json:"trackingNumber" validate:"required"`
	DataSources      []string                           `json:"dataSources"`
	OtherDescription string                             `json:"otherDescription"`
	DataCategories   []utils.SingleDataCategoryResponse `json:"dataCategories" validate:"required"`
}

type ChildrenDataCategoryResponse struct {
	TrackingNumber       string                             `json:"trackingNumber" validate:"required"`
	CollectsChildrenData bool                               `json:"collectsChildrenData"`
	DataCategories       []utils.SingleDataCategoryResponse `json:"dataCategories" validate:"required"`
}

type DisclosureBodyAndPurposeResponse struct {
	ID               uuid.UUID `json:"id"`
	BodyID           uuid.UUID `json:"bodyId"`
	BodyName         string    `json:"bodyName"`
	OtherBodyName    string    `json:"otherBodyName"`
	PurposeID        uuid.UUID `json:"purposeId"`
	PurposeName      string    `json:"purposeName"`
	OtherPurposeName string    `json:"OtherPurposeName"`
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

type FeesResponse struct {
	Amount float64 `json:"amount"`
	Years  int     `json:"years"`
}

type ChangeResponse struct {
	Section   string           `json:"section"`
	FieldName string           `json:"fieldName"`
	Changes   utils.ChangeMade `json:"changes"`
}
