package adequacy_assessment

import (
	"github.com/google/uuid"
)

type RequirementDetailResponse struct {
	ID                                uuid.UUID `json:"id"`
	SectionID                         uuid.UUID `json:"sectionId"`
	SectionName                       string    `json:"sectionName"`
	ApplicableSectionUgandanLaw       string    `json:"applicableSectionUgandanLaw"`
	ApplicableSectionTargetCountryLaw string    `json:"applicableSectionTargetCountryLaw"`
	Analysis                          string    `json:"analysis"`
}

type CountryRequirementResponse struct {
	DestinationCountryID  uuid.UUID                   `json:"destinationCountryId"`
	DestinationCountry    string                      `json:"destinationCountry"`
	ForeignCountryLaw     string                      `json:"foreignCountryLaw"`
	ReasonForDataTransfer string                      `json:"reasonForDataTransfer"`
	RequirementDetails    []RequirementDetailResponse `json:"requirementDetails"`
}

type AssessmentRequirementResponse struct {
	TrackingNumber string                       `json:"trackingNumber"`
	Requirements   []CountryRequirementResponse `json:"requirements"`
	CreatedAt      string                       `json:"createdAt"`
	UpdatedAt      string                       `json:"updatedAt"`
}

type DueDiligenceResponse struct {
	TrackingNumber              string `json:"trackingNumber"`
	IsRegistered                bool   `json:"isRegistered"`
	HasReviewedDocumentPolicies bool   `json:"hasReviewedDocumentPolicies"`
	HasInvestigatedMediaReports bool   `json:"hasInvestigatedMediaReports"`
	HasCertifications           bool   `json:"hasCertifications"`
}

type AdequacyAssessmentRowResponse struct {
	ID                uuid.UUID   `json:"id"`
	TrackingNumber    string      `json:"trackingNumber"`
	ApplicationID     uuid.UUID   `json:"applicationId"`
	ApplicationStatus string      `json:"applicationStatus"`
	RegistryID        uuid.UUID   `json:"registryId,omitempty"`
	Handlers          interface{} `json:"handlers,omitempty"`
	Name              string      `json:"name"`
	Email             string      `json:"email"`
	Address           string      `json:"address"`
	Phone             string      `json:"phone"`
	VillageID         uuid.UUID   `json:"villageId"`
	CreatedAt         string      `json:"createdAt"`
	UpdatedAt         string      `json:"updatedAt"`
}
