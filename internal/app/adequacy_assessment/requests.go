package adequacy_assessment

import (
	"errors"
	"fmt"
)

type RequirementDetail struct {
	SectionID                         string `json:"sectionId"`
	ApplicableSectionUgandanLaw       string `json:"applicableSectionUgandanLaw"`
	ApplicableSectionTargetCountryLaw string `json:"applicableSectionTargetCountryLaw"`
	Analysis                          string `json:"analysis"`
}

type CountryRequirement struct {
	DestinationCountryID  string              `json:"destinationCountryId"`
	ForeignCountryLaw     string              `json:"foreignCountryLaw"`
	ReasonForDataTransfer string              `json:"reasonForDataTransfer"`
	RequirementDetails    []RequirementDetail `json:"requirementDetails"`
}

type AssessmentRequirementRequest struct {
	TrackingNumber string               `json:"trackingNumber"`
	Requirements   []CountryRequirement `json:"requirements"`
}

func (r AssessmentRequirementRequest) Validate() error {
	if len(r.Requirements) < 1 {
		return errors.New("please submit requirements")
	}

	for i, requirement := range r.Requirements {
		if requirement.DestinationCountryID == "" {
			return fmt.Errorf("destinationCountryId is required for requirement at position %d", i)
		}

		if len(requirement.RequirementDetails) < 1 {
			return fmt.Errorf("please submit requirementDetails for requirement at position %d", i)
		}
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
