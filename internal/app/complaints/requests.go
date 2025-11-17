package complaints

import "github.com/govnet-pdpo/pdpo-core-api/pkg/utils"

type CreateComplaintRequest struct {
	TrackingNumber             string `json:"trackingNumber"`
	ComplaintTypeID            string `json:"complaintTypeId"`
	OrganizationID             string `json:"organizationId"`
	IsCustomer                 bool   `json:"isCustomer"`
	ComplainedBefore           bool   `json:"complainedBefore"`
	PreviousTrackingNumber     string `json:"PreviousTrackingNumber"`
	PreviousCommunicationModel string `json:"PreviousCommunicationModel"`
	PreviousContactFirstName   string `json:"previousContactFirstName"`
	PreviousContactLastName    string `json:"PreviousContactLastName"`
	PreviousContactEmail       string `json:"PreviousContactEmail"`
	PreviousContactPhone       string `json:"previousContactPhone"`
}

type CreatePersonMakingComplaintRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	FirstName      string `json:"firstName"`
	LastName       string `json:"lastName"`
	EmailAddress   string `json:"emailAddress"`
	PhoneNumber    string `json:"phoneNumber"`
	AgeBracket     string `json:"ageBracket"`
	Gender         string `json:"gender"`
	VillageID      string `json:"villageId"`
	Street         string `json:"street"`
	SubmissionType string `json:"submissionType"`
}

type PersonalDataAffectedRequest struct {
	TrackingNumber       string                      `json:"trackingNumber"`
	PersonalDataAffected []SingleDataCategoryRequest `json:"dataCategories"`
}

type SingleDataCategoryRequest struct {
	ItemId  string   `json:"itemId"`
	Options []string `json:"options"`
}

type CreateComplaintAttachmentRequest struct {
	TrackingNumber string `json:"trackingNumber" validate:"required"`
	Key            string `json:"key" validate:"required"`
	FileName       string `json:"fileName" validate:"required"`
}

type UpdateApplicationStatusRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
