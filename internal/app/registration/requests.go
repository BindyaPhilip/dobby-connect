package registration

import (
	"fmt"

	"github.com/pkg/errors"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type EntityRegistrationRequest struct {
	TrackingNumber        string   `json:"trackingNumber"`
	Email                 string   `json:"email" validate:"required|email"`
	Phone                 string   `json:"phone"`
	ClassificationId      string   `json:"classificationId"`
	PrimaryRegulatorId    string   `json:"primaryRegulatorId"`
	SecondaryRegulatorId  string   `json:"secondaryRegulatorId"`
	IsBanking             bool     `json:"isBanking"`
	VillageId             string   `json:"villageId"`
	CountryID             string   `json:"countryId" validate:"required"`
	AddressDescription    string   `json:"addressDescription"`
	NationalityId         string   `json:"nationalityId"`
	StreetAddress         string   `json:"streetAddress"`
	Category              []string `json:"category"`
	NatureOfBusinessId    string   `json:"natureOfBusinessId"`
	OtherNatureOfBusiness string   `json:"otherNatureOfBusiness"`
	RegistrationNumber    string   `json:"registrationNumber"`
	EntityType            string   `json:"entityType"`
	OrganizationName      string   `json:"organizationName"`
}

func (r EntityRegistrationRequest) Validate() error {
	if r.TrackingNumber == "" {
		return errors.New("Tracking number is required")
	}
	if len(r.Category) < 1 {
		return errors.New("Please select a category")
	}
	if r.PrimaryRegulatorId == "" {
		return errors.New("Please select a primary regulator")
	}
	if r.ClassificationId == "" {
		return errors.New("Please select a classification")
	}
	if r.Email == "" {
		return errors.New("Please provide an email")
	}
	if r.EntityType == "" {
		return errors.New("entity type is required")
	}

	return nil
}

type IndividualRegistrationRequest struct {
	//For all
	TrackingNumber        string   `json:"trackingNumber"`
	Email                 string   `json:"email"`
	Phone                 string   `json:"phone"`
	ClassificationId      string   `json:"classificationId"`
	PrimaryRegulatorId    string   `json:"primaryRegulatorId"`
	SecondaryRegulatorId  string   `json:"secondaryRegulatorId"`
	IsBanking             bool     `json:"isBanking"`
	VillageId             string   `json:"villageId"`
	CountryID             string   `json:"countryId"`
	AddressDescription    string   `json:"addressDescription"`
	StreetAddress         string   `json:"streetAddress"`
	Category              []string `json:"category"`
	NatureOfBusinessId    string   `json:"natureOfBusinessId"`
	OtherNatureOfBusiness string   `json:"otherNatureOfBusiness"`
	IdNumber              string   `json:"idNumber"`
	IdType                string   `json:"idType"`
	FirstName             string   `json:"firstName"`
	MiddleName            string   `json:"middleName"`
	LastName              string   `json:"lastName"`
	NationalityId         string   `json:"nationalityId"`
}

func (r IndividualRegistrationRequest) Validate() error {
	if r.TrackingNumber == "" {
		return errors.New("Tracking number is required")
	}
	if r.FirstName == "" {
		return errors.New("first name is required")
	}
	if r.LastName == "" {
		return errors.New("last name is required")
	}
	if r.IdNumber == "" {
		return errors.New("Id number is required")
	}
	if len(r.Category) < 1 {
		return errors.New("Please select a category")
	}
	if r.PrimaryRegulatorId == "" {
		return errors.New("Please select a primary regulator")
	}
	if r.ClassificationId == "" {
		return errors.New("Please select a classification")
	}
	if r.Email == "" {
		return errors.New("Please provide an email")
	}
	return nil
}

type EducationQualificationsRequest struct {
	EducationQualificationId string `json:"educationQualificationId"`
	Course                   string `json:"course"`
}

type DpoDetailsRequest struct {
	TrackingNumber     string   `json:"trackingNumber"`
	Email              string   `json:"email"`
	Phone              string   `json:"phone"`
	Type               string   `json:"type"`
	FirstName          string   `json:"firstName"`
	LastName           string   `json:"lastName"`
	YearsOfExperience  string   `json:"yearsOfExperience"`
	OtherTitles        []string `json:"otherTitles"`
	VillageID          string   `json:"villageId"`
	CountryID          string   `json:"countryId" validate:"required"`
	AddressDescription string   `json:"addressDescription"`
	TitleID            string   `json:"titleId"`

	// Relationships
	Memberships    []string                         `json:"memberships"`
	Certifications []string                         `json:"certifications"`
	Qualifications []EducationQualificationsRequest `json:"qualifications"`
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
	TrackingNumber        string   `json:"trackingNumber"`
	Purpose               []string   `json:"purpose"`
	LawsForDataCollection []string `json:"lawsForDataCollection"`
	RetentionPeriod       string   `json:"retentionPeriod"`
	OtherLawDescription   string   `json:"otherLawDescription"`
}

type SecurityMeasuresRequest struct {
	TrackingNumber string                            `json:"trackingNumber"`
	DataCategories []utils.SingleDataCategoryRequest `json:"dataCategories"`
}

type DisclosureBodyAndPurposeRequest struct {
	BodyID       string `json:"bodyID"`
	OtherBody    string `json:"otherBody"`
	PurposeID    string `json:"purposeID"`
	OtherPurpose string `json:"otherPurpose"`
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
