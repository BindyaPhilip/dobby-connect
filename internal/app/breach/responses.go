package breach

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type CreateBreachResponse struct {
	TrackingNumber string `json:"trackingNumber"`
}

type GetBreachResponse struct {
	ID                  uuid.UUID `json:"id"`
	TrackingNumber      string    `json:"trackingNumber"`
	ApplicationID       uuid.UUID `json:"applicationId"`
	ApplicationStatus   string    `json:"applicationStatus"`
	RegistryID          uuid.UUID `json:"registryId,omitempty"`
	RegistryName        string    `json:"registryName,omitempty"`
	RegistryEmail       string    `json:"registryEmail,omitempty"`
	RegistryAddress     string    `json:"registryAddress,omitempty"`
	RegistryPhone       string    `json:"registryPhone,omitempty"`
	FirstName           string    `json:"firstName,omitempty"`
	LastName            string    `json:"lastName,omitempty"`
	EmailAddress        string    `json:"emailAddress"`
	PhoneNumber         string    `json:"phoneNumber,omitempty"`
	OrganizationName    string    `json:"organizationName"`
	OrganizationEmail   string    `json:"organizationEmail"`
	OrganizationAddress string    `json:"organizationAddress"`
	OrganizationPhone   string    `json:"organizationPhone"`
	VillageID           uuid.UUID `json:"villageId"`
	CreatedAt           string    `json:"createdAt"`
	UpdatedAt           string    `json:"updatedAt"`
}

type GetBreachDetailsAndSubjectsResponse struct {
	TrackingNumber        string                             `json:"trackingNumber"`
	BreachDate            string                             `json:"breachDate"`
	Details               string                             `json:"details"`
	LikelyCauses          string                             `json:"likelyCauses,omitempty"`
	AffectedDataSubjects  string                             `json:"affectedDataSubjects"`
	IndividualsAware      bool                               `json:"individualsAware"`
	AwarenessMethod       string                             `json:"awarenessMethod,omitempty"`
	AwarenessDetails      string                             `json:"awarenessDetails,omitempty"`
	IndividualsComplained bool                               `json:"individualsComplained"`
	ComplaintDetails      string                             `json:"complaintDetails,omitempty"`
	ReportedToAuthorities bool                               `json:"reportedToAuthorities"`
	DataSubjects          []utils.SingleDataCategoryResponse `json:"dataSubjects"`
	PersonalDataAffected  []utils.SingleDataCategoryResponse `json:"personalDataAffected"`
}

type ContainmentRecoveryResponse struct {
	TrackingNumber         string              `json:"trackingNumber"`
	MeasuresBeforeBreach   string              `json:"measuresBeforeBreach"`
	PreventiveMeasures     []PreventiveMeasure `json:"preventiveMeasures"`
	RemedialActions        string              `json:"remedialActions"`
	MinimizedEffectTaken   bool                `json:"minimizedEffectTaken"`
	MinimizedEffectDetails string              `json:"minimizedEffectDetails"`
	DataRecovered          bool                `json:"dataRecovered"`
	DataRecoveryDetails    string              `json:"dataRecoveryDetails"`
	CreatedAt              string              `json:"createdAt"`
	UpdatedAt              string              `json:"updatedAt"`
}

type ConsequenceScaleResponse struct {
	ID          uuid.UUID `json:"id"`
	Value       string    `json:"value"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   string    `json:"createdAt"`
}

type BreachConsequenceResponse struct {
	ID                  uuid.UUID  `json:"id"`
	BreachID            uuid.UUID  `json:"breachId"`
	ConsequenceTypeID   uuid.UUID  `json:"consequenceTypeId"`
	ConsequenceTypeName string     `json:"consequenceTypeName"`
	ConsequenceTypeDesc string     `json:"consequenceTypeDescription"`
	ScaleID             *uuid.UUID `json:"scaleId"`
	ScaleValue          string     `json:"scaleValue"`
	ScaleName           string     `json:"scaleName"`
	ScaleDescription    string     `json:"scaleDescription"`
	Notes               string     `json:"notes"`
	CreatedAt           string     `json:"createdAt"`
	UpdatedAt           string     `json:"updatedAt"`
}

type BreachPotentialHarmResponse struct {
	HarmID      uuid.UUID `json:"harmId"`
	HarmName    string    `json:"harmName"`
	HarmDesc    string    `json:"harmDescription"`
	SubmittedBy string    `json:"submittedBy"`
	CreatedAt   string    `json:"createdAt"`
}

type CreateBreachAttachmentResponse struct {
	TrackingNumber string `json:"trackingNumber"`
}

type BreachAttachmentResponse struct {
	ID        uuid.UUID `json:"id"`
	Key       string    `json:"key"`
	FileName  string    `json:"fileName"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
}

type GetBreachAttachmentsResponse struct {
	TrackingNumber string                     `json:"trackingNumber"`
	Attachments    []BreachAttachmentResponse `json:"attachments"`
}

type PotentialHarmResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type BreachConsequenceTypeResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}
