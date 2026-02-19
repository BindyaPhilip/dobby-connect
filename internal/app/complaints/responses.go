package complaints

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type NaturesResponse struct {
	NatureId         uuid.UUID `json:"natureId"`
	TypeId           uuid.UUID `json:"typeId"`
	TypeName         string    `json:"typeName"`
	NatureName       string    `json:"natureName"`
	OtherDescription string    `json:"otherDescription"`
}

type ComplaintResponse struct {
	ID                         uuid.UUID         `json:"id"`
	ApplicationID              uuid.UUID         `json:"applicationId"`
	TrackingNumber             string            `json:"trackingNumber"`
	Description                string            `json:"description"`
	Natures                    []NaturesResponse `json:"natures"`
	Status                     string            `json:"status"`
	OrganizationID             uuid.UUID         `json:"organizationId"`
	OrganizationName           string            `json:"organizationName"`
	OrganizationEmail          string            `json:"organizationEmail"`
	OrganizationAddress        string            `json:"organizationAddress"`
	OrganizationPhone          string            `json:"organizationPhone"`
	IsCustomer                 bool              `json:"isCustomer"`
	ComplainedBefore           bool              `json:"complainedBefore"`
	PreviousTrackingNumber     string            `json:"previousTrackingNumber"`
	PreviousCommunicationModel string            `json:"previousCommunicationModel"`
	PreviousContactFirstName   string            `json:"previousContactFirstName"`
	PreviousContactLastName    string            `json:"previousContactLastName"`
	PreviousContactEmail       string            `json:"previousContactEmail"`
	PreviousContactPhone       string            `json:"previousContactPhone"`
	Comment                    string            `json:"comment"`
	DppComment                 string            `json:"dppComment"`
	DppReportFilename          string            `json:"dppReportFilename"`
	CreatedAt                  string            `json:"createdAt"`
	UpdatedAt                  string            `json:"updatedAt"`
}

type PersonMakingComplaintResponse struct {
	ID                  uuid.UUID                 `json:"id"`
	ComplaintID         uuid.UUID                 `json:"complaintId"`
	FirstName           string                    `json:"firstName"`
	LastName            string                    `json:"lastName"`
	EmailAddress        string                    `json:"emailAddress"`
	PhoneNumber         string                    `json:"phoneNumber"`
	AgeBracket          string                    `json:"ageBracket"`
	Gender              string                    `json:"gender"`
	VillageID           string                    `json:"villageId"`
	Address             addresses.AddressResponse `json:"address"`
	AddressDescription  string                    `json:"addressDescription"`
	Street              string                    `json:"street"`
	IsIndividual        bool                      `json:"isIndividual"`
	RepresentativeName  string                    `json:"representativeName"`
	LetterOfInstruction string                    `json:"letterOfInstruction"`
	CreatedAt           string                    `json:"createdAt"`
	UpdatedAt           string                    `json:"updatedAt"`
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
	ID                   uuid.UUID        `json:"id"`
	ApplicationID        uuid.UUID        `json:"applicationId"`
	TrackingNumber       string           `json:"trackingNumber"`
	ApplicationStatus    string           `json:"applicationStatus"`
	ComplaintType        db.ComplaintType `json:"complaintType"`
	OrganizationName     string           `json:"organizationName"`
	OrganizationEmail    string           `json:"organizationEmail"`
	PersonFirstName      string           `json:"personFirstName"`
	PersonLastName       string           `json:"personLastName"`
	PersonEmail          string           `json:"personEmail"`
	PersonPhone          string           `json:"personPhone"`
	Handlers             interface{}      `json:"handlers,omitempty"`
	PersonSubmissionType string           `json:"personSubmissionType"`
	CreatedAt            string           `json:"createdAt"`
	UpdatedAt            string           `json:"updatedAt"`
}
type ListComplaintsUnderInvestigationResponse struct {
	ID                   uuid.UUID        `json:"id"`
	ApplicationID        uuid.UUID        `json:"applicationId"`
	TrackingNumber       string           `json:"trackingNumber"`
	ApplicationStatus    string           `json:"applicationStatus"`
	ComplaintType        db.ComplaintType `json:"complaintType"`
	OrganizationName     string           `json:"organizationName"`
	OrganizationEmail    string           `json:"organizationEmail"`
	PersonFirstName      string           `json:"personFirstName"`
	PersonLastName       string           `json:"personLastName"`
	PersonEmail          string           `json:"personEmail"`
	PersonPhone          string           `json:"personPhone"`
	Handlers             interface{}      `json:"handlers,omitempty"`
	PersonSubmissionType string           `json:"personSubmissionType"`
	Comment              string           `json:"comment"`
	DppComment           string           `json:"dppComment"`
	DppReportFilename    string           `json:"dppReportFilename"`
	CreatedAt            string           `json:"createdAt"`
	UpdatedAt            string           `json:"updatedAt"`
}
