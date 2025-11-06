package registration

import (
	"fmt"
)

type EntityRegistrationRequest struct {
	//For all
	TrackingNumber     string   `json:"trackingNumber"`
	Email              string   `json:"email" validate:"required|email"`
	Phone              string   `json:"phone" validate:"required"`
	ClassificationId   string   `json:"classificationId" validate:"required"`
	PrimaryRegulatorId string   `json:"primaryRegulatorId" validate:"required"`
	IsBanking          bool     `json:"isBanking"`
	VillageId          string   `json:"villageId" validate:"required"`
	StreetAddress      string   `json:"streetAddress" validate:"required"`
	Category           []string `json:"category" validate:"required"`
	NatureOfBusinessId string   `json:"natureOfBusinessId" validate:"required"`

	RegistrationNumber string `json:"registrationNumber" validate:"required"`
	EntityType         string `json:"entityType" validate:"required"`
	OrganizationName   string `json:"organizationName" validate:"required"`
}

type IndividualRegistrationRequest struct {
	//For all
	TrackingNumber     string   `json:"trackingNumber"`
	Email              string   `json:"email" validate:"required|email"`
	Phone              string   `json:"phone" validate:"required"`
	ClassificationId   string   `json:"classificationId" validate:"required"`
	PrimaryRegulatorId string   `json:"primaryRegulatorId" validate:"required"`
	IsBanking          bool     `json:"isBanking"`
	VillageId          string   `json:"villageId" validate:"required"`
	StreetAddress      string   `json:"streetAddress" validate:"required"`
	Category           []string `json:"category" validate:"required"`
	NatureOfBusinessId string   `json:"natureOfBusinessId" validate:"required"`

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

type SecurityMeasuresRequest struct {
	TrackingNumber   string                      `json:"trackingNumber" validate:"required"`
	SecurityMeasures []SingleDataCategoryRequest `json:"securityMeasures" validate:"required"`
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
	TrackingNumber      string                               `json:"trackingNumber" validate:"required"`
	Bodies              []DisclosureBodyAndPurposeRequest    `json:"bodies"`
	TransferDataOutside bool                                 `json:"transferDataOutside"`
	Countries           []DisclosureCountryAndPurposeRequest `json:"countries"`
}

type AttachmentRequest struct {
	Key      string `json:"key"`
	FileName string `json:"fileName"`
}

type AttachmentUploadRequest struct {
	TrackingNumber string              `json:"trackingNumber"`
	Attachments    []AttachmentRequest `json:"attachments" validate:"required"`
}
type SubmitApplicationRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Comment        string `json:"comment"`
}

type ApproveApplicationRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	ApprovalLevel  int64  `json:"approvalLevel"`
	UserType       string `json:"userType"`
	Description    string `json:"description"`
}

type RetryAccountCreationRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type QueryData struct {
	Sections []struct {
		Message string   `json:"message"`
		Section string   `json:"section"`
		Fields  []string `json:"fields"`
	} `json:"sections"`
}

type QueryApplicationRequest struct {
	ApplicationID string    `json:"applicationId"`
	Comment       string    `json:"comment"`
	Data          QueryData `json:"data"`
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

type DeclarationRequest struct {
	TrackingNumber        string `json:"trackingNumber"`
	DeclarantName         string `json:"declarantName" validate:"required"`
	PersonSubmittingName  string `json:"personSubmittingName" validate:"required"`
	PersonSubmittingTitle string `json:"personSubmittingTitle" validate:"required"`
	DateSubmitted         string `json:"dateSubmitted" validate:"required"`
}
