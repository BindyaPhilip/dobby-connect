package adequacy_assessment

import "errors"

type AssessmentRequirementRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Sections       []struct {
		SectionID                         string `json:"sectionId"`
		ForeignCountryLaw                 string `json:"foreignCountryLaw"`
		ReasonForDataTransfer             string `json:"reasonForDataTransfer"`
		DestinationCountryID              string `json:"destinationCountryId"`
		ApplicableSectionUgandanLaw       string `json:"applicableSectionUgandanLaw"`
		ApplicableSectionTargetCountryLaw string `json:"applicableSectionTargetCountryLaw"`
		Analysis                          string `json:"analysis"`
	}
}

func (r AssessmentRequirementRequest) Validate() error {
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
