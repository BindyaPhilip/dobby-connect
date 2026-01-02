package complaints

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type ComplaintResponse struct {
	ID                         uuid.UUID `json:"id"`
	ApplicationID              uuid.UUID `json:"applicationId"`
	TrackingNumber             string    `json:"trackingNumber"`
	ComplaintTypeID            uuid.UUID `json:"complaintTypeId"`
	ComplaintTypeName          string    `json:"complaintTypeName"`
	Status                     string    `json:"status"`
	OrganizationID             uuid.UUID `json:"organizationId"`
	OrganizationName           string    `json:"organizationName"`
	OrganizationEmail          string    `json:"organizationEmail"`
	OrganizationAddress        string    `json:"organizationAddress"`
	OrganizationPhone          string    `json:"organizationPhone"`
	IsCustomer                 bool      `json:"isCustomer"`
	ComplainedBefore           bool      `json:"complainedBefore"`
	PreviousTrackingNumber     string    `json:"previousTrackingNumber"`
	PreviousCommunicationModel string    `json:"previousCommunicationModel"`
	PreviousContactFirstName   string    `json:"previousContactFirstName"`
	PreviousContactLastName    string    `json:"previousContactLastName"`
	PreviousContactEmail       string    `json:"previousContactEmail"`
	PreviousContactPhone       string    `json:"previousContactPhone"`
	CreatedAt                  string    `json:"createdAt"`
	UpdatedAt                  string    `json:"updatedAt"`
}

type PersonMakingComplaintResponse struct {
	ID                 uuid.UUID                 `json:"id"`
	ComplaintID        uuid.UUID                 `json:"complaintId"`
	FirstName          string                    `json:"firstName"`
	LastName           string                    `json:"lastName"`
	EmailAddress       string                    `json:"emailAddress"`
	PhoneNumber        string                    `json:"phoneNumber"`
	AgeBracket         string                    `json:"ageBracket"`
	Gender             string                    `json:"gender"`
	VillageID          string                    `json:"villageId"`
	AddressDescription string                    `json:"addressDescription"`
	Street             string                    `json:"street"`
	SubmissionType     string                    `json:"submissionType"`
	CreatedAt          string                    `json:"createdAt"`
	UpdatedAt          string                    `json:"updatedAt"`
	Address            addresses.AddressResponse `json:"address"`
}

type PersonalDataAffectedResponse struct {
	TrackingNumber       string                             `json:"trackingNumber"`
	PersonalDataAffected []utils.SingleDataCategoryResponse `json:"dataCategories"`
}

type ComplaintAttachmentResponse struct {
	ID        uuid.UUID `json:"id"`
	Key       string    `json:"key"`
	FileName  string    `json:"fileName"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
}

type ComplaintAttachmentsResponse struct {
	TrackingNumber string                        `json:"trackingNumber"`
	Attachments    []ComplaintAttachmentResponse `json:"attachments"`
}

type ListComplaintsResponse struct {
	ID                   uuid.UUID   `json:"id"`
	ApplicationID        uuid.UUID   `json:"applicationId"`
	TrackingNumber       string      `json:"trackingNumber"`
	ApplicationStatus    string      `json:"applicationStatus"`
	ComplaintTypeCode    string      `json:"complaintTypeCode"`
	ComplaintTypeLabel   string      `json:"complaintTypeLabel"`
	OrganizationName     string      `json:"organizationName"`
	OrganizationEmail    string      `json:"organizationEmail"`
	PersonFirstName      string      `json:"personFirstName"`
	PersonLastName       string      `json:"personLastName"`
	PersonEmail          string      `json:"personEmail"`
	PersonPhone          string      `json:"personPhone"`
	Handlers             interface{} `json:"handlers,omitempty"`
	PersonSubmissionType string      `json:"personSubmissionType"`
	CreatedAt            string      `json:"createdAt"`
	UpdatedAt            string      `json:"updatedAt"`
}
