package complaints

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type CreateComplaintResponse struct {
	TrackingNumber string `json:"trackingNumber"`
}

type ComplaintTypeResponse struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Label    string    `json:"label"`
	Editable bool      `json:"editable"`
}

type GetComplaintResponse struct {
	ID                         uuid.UUID `json:"id"`
	TrackingNumber             string    `json:"trackingNumber"`
	ComplaintTypeID            uuid.UUID `json:"complaintTypeId"`
	ComplaintTypeName          string    `json:"complaintTypeName"`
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

type CreatePersonMakingComplaintResponse struct {
	TrackingNumber string `json:"trackingNumber"`
}

type GetPersonMakingComplaintResponse struct {
	ID             uuid.UUID `json:"id"`
	ComplaintID    uuid.UUID `json:"complaintId"`
	FirstName      string    `json:"firstName"`
	LastName       string    `json:"lastName"`
	EmailAddress   string    `json:"emailAddress"`
	PhoneNumber    string    `json:"phoneNumber"`
	AgeBracket     string    `json:"ageBracket"`
	Gender         string    `json:"gender"`
	VillageID      uuid.UUID `json:"villageId"`
	Street         string    `json:"street"`
	SubmissionType string    `json:"submissionType"`
	CreatedAt      string    `json:"createdAt"`
	UpdatedAt      string    `json:"updatedAt"`
}

type GetPersonalDataAffectedResponse struct {
	TrackingNumber       string                             `json:"trackingNumber"`
	PersonalDataAffected []utils.SingleDataCategoryResponse `json:"dataCategories"`
}

type CreateComplaintAttachmentResponse struct {
	TrackingNumber string `json:"trackingNumber"`
}

type ComplaintAttachmentResponse struct {
	ID        uuid.UUID `json:"id"`
	Key       string    `json:"key"`
	FileName  string    `json:"fileName"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
}

type GetComplaintAttachmentsResponse struct {
	TrackingNumber string                        `json:"trackingNumber"`
	Attachments    []ComplaintAttachmentResponse `json:"attachments"`
}
type UpdateApplicationStatusResponse struct {
	TrackingNumber string `json:"trackingNumber"`
	Status         string `json:"status"`
}

type ListComplaintsResponse struct {
	ComplaintID          uuid.UUID `json:"complaintId"`
	ApplicationID        uuid.UUID `json:"applicationId"`
	TrackingNumber       string    `json:"trackingNumber"`
	ApplicationStatus    string    `json:"applicationStatus"`
	ComplaintTypeCode    string    `json:"complaintTypeCode"`
	ComplaintTypeLabel   string    `json:"complaintTypeLabel"`
	ComplaintCreatedAt   string    `json:"complaintCreatedAt"`
	ComplaintUpdatedAt   string    `json:"complaintUpdatedAt"`
	OrganizationName     string    `json:"organizationName"`
	OrganizationEmail    string    `json:"organizationEmail"`
	PersonFirstName      string    `json:"personFirstName"`
	PersonLastName       string    `json:"personLastName"`
	PersonEmail          string    `json:"personEmail"`
	PersonPhone          string    `json:"personPhone"`
	PersonSubmissionType string    `json:"personSubmissionType"`
}
