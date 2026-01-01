package registration

import (
	"fmt"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type EntityRegistrationRequest struct {
	TrackingNumber     string   `json:"trackingNumber"`
	Email              string   `json:"email" validate:"required|email"`
	Phone              string   `json:"phone"`
	ClassificationId   string   `json:"classificationId"`
	PrimaryRegulatorId string   `json:"primaryRegulatorId"`
	IsBanking          bool     `json:"isBanking"`
	VillageId          string   `json:"villageId"`
	CountryID          string   `json:"countryId" validate:"required"`
	Address            string   `json:"address"`
	NationalityId      string   `json:"nationalityId"`
	StreetAddress      string   `json:"streetAddress"`
	Category           []string `json:"category"`
	NatureOfBusinessId string   `json:"natureOfBusinessId"`
	RegistrationNumber string   `json:"registrationNumber"`
	EntityType         string   `json:"entityType"`
	OrganizationName   string   `json:"organizationName"`
}

type IndividualRegistrationRequest struct {
	//For all
	TrackingNumber     string   `json:"trackingNumber"`
	Email              string   `json:"email" validate:"required|email"`
	Phone              string   `json:"phone"`
	ClassificationId   string   `json:"classificationId"`
	PrimaryRegulatorId string   `json:"primaryRegulatorId"`
	IsBanking          bool     `json:"isBanking"`
	VillageId          string   `json:"villageId"`
	CountryID          string   `json:"countryId" validate:"required"`
	Address            string   `json:"address"`
	StreetAddress      string   `json:"streetAddress"`
	Category           []string `json:"category"`
	NatureOfBusinessId string   `json:"natureOfBusinessId"`

	IdNumber      string `json:"idNumber"`
	IdType        string `json:"idType"`
	FirstName     string `json:"firstName"`
	LastName      string `json:"lastName"`
	NationalityId string `json:"nationalityId"`
}

type DpoDetailsRequest struct {
	TrackingNumber    string   `json:"trackingNumber"`
	Email             string   `json:"email"`
	Phone             string   `json:"phone"`
	Type              string   `json:"type"`
	FirstName         string   `json:"firstName"`
	LastName          string   `json:"lastName"`
	YearsOfExperience int      `json:"yearsOfExperience"`
	OtherTitles       []string `json:"otherTitles"`
	VillageID         string   `json:"villageId"`
	CountryID         string   `json:"countryId" validate:"required"`
	Address           string   `json:"address"`
	TitleID           string   `json:"titleId"`

	// Relationships
	Memberships    []string `json:"memberships"`
	Certifications []string `json:"certifications"`
	Qualifications []string `json:"qualifications"`
}

type DataCategoryRequest struct {
	TrackingNumber   string                            `json:"trackingNumber"`
	DataSources      []string                          `json:"dataSources"`
	OtherDescription string                            `json:"otherDescription"`
	DataCategories   []utils.SingleDataCategoryRequest `json:"dataCategories"`
}
type ChildrenDataCategoryRequest struct {
	TrackingNumber string                            `json:"trackingNumber"`
	DataCategories []utils.SingleDataCategoryRequest `json:"dataCategories"`
}

type DataCollectionPurposeRequest struct {
	TrackingNumber         string  `json:"trackingNumber"`
	Purpose                string  `json:"purpose"`
	LawForDataCollectionId string  `json:"lawForDataCollectionId"`
	TotalRecords           int64   `json:"totalRecords"`
	PercentageAnnualGrowth float32 `json:"percentageAnnualGrowth"`
	RetentionPeriod        int64   `json:"retentionPeriod"`
}

type SecurityMeasuresRequest struct {
	TrackingNumber string                            `json:"trackingNumber"`
	DataCategories []utils.SingleDataCategoryRequest `json:"dataCategories"`
}

type DisclosureBodyAndPurposeRequest struct {
	BodyID    string `json:"bodyID"`
	PurposeID string `json:"purposeID"`
}

type DisclosureCountryAndPurposeRequest struct {
	CountryID   string `json:"countryID"`
	Description string `json:"description"`
	Purpose     string `json:"purpose"`
}

type DataDisclosureTransferRequest struct {
	TrackingNumber      string                               `json:"trackingNumber"`
	Bodies              []DisclosureBodyAndPurposeRequest    `json:"bodies"`
	TransferDataOutside bool                                 `json:"transferDataOutside"`
	Countries           []DisclosureCountryAndPurposeRequest `json:"countries"`
}

type RetryAccountCreationRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type SubmitRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

func (r DataDisclosureTransferRequest) validate() error {

	if r.TransferDataOutside {
		if len(r.Countries) == 0 {
			return fmt.Errorf("countries of transfer are required")
		}
		return nil
	}
	return nil
}
