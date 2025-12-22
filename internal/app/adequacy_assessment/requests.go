package adequacy_assessment

import "github.com/google/uuid"

type AssessmentRequirementRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Sections       []struct {
		SectionID                         uuid.UUID `json:"sectionId"`
		ApplicableSectionUgandanLaw       string    `json:"applicableSectionUgandanLaw"`
		ApplicableSectionTargetCountryLaw string    `json:"applicableSectionTargetCountryLaw"`
		DetailedComplianceAnalysis        string    `json:"detailedComplianceAnalysis"`
	}
}

func (r AssessmentRequirementRequest) Validate() error {
	return nil
}

type DueDiligenceRequest struct {
	TrackingNumber              string `json:"trackingNumber"`
	IsRegistered                bool   `json:"isRegistered"`
	HasReviewedDocumentPolicies bool   `json:"hasReviewedDocumentPolicies"`
	HasInvestigatedMediaReports bool   `json:"hasInvestigatedMediaReports"`
	HasCertifications           bool   `json:"hasCertifications"`
}

func (r DueDiligenceRequest) Validate() error {
	return nil
}

type SubmitRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
