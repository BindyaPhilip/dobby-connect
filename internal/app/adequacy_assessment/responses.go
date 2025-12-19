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
