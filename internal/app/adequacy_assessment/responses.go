package adequacy_assessment

import (
	"github.com/google/uuid"
)

type AssessmentRequirementResponse struct {
	TrackingNumber string `json:"trackingNumber"`
	Sections       struct {
		SectionID                         uuid.UUID `json:"sectionId"`
		ApplicableSectionUgandanLaw       string    `json:"applicableSectionUgandanLaw"`
		ApplicableSectionTargetCountryLaw string    `json:"applicableSectionTargetCountryLaw"`
		DetailedComplianceAnalysis        string    `json:"detailedComplianceAnalysis"`
	}
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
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
