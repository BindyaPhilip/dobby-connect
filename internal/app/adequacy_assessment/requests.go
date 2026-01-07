package adequacy_assessment

import "errors"

type AssessmentRequirementRequest struct {
	TrackingNumber       string `json:"trackingNumber"`
	DestinationCountryID string `json:"destinationCountryId"`
	LawId                string `json:"lawId"`
	ForeignLawName       string `json:"foreignLawName"`
	Reason               string `json:"reason"`
	Sections             []struct {
		SectionID                         string `json:"sectionId"`
		ApplicableSectionUgandanLaw       string `json:"applicableSectionUgandanLaw"`
		ApplicableSectionTargetCountryLaw string `json:"applicableSectionTargetCountryLaw"`
		DetailedComplianceAnalysis        string `json:"detailedComplianceAnalysis"`
	}
}

func (r AssessmentRequirementRequest) Validate() error {
	if r.DestinationCountryID == "" {
		return errors.New("destination country is required")
	}

	if r.LawId == "" {
		return errors.New("select ugandan law to equate with")
	}
	if r.ForeignLawName == "" {
		return errors.New("foreign Law Name is required")
	}
	if len(r.Sections) < 1 {
		return errors.New("please submit sections")
	}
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
