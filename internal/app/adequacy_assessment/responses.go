package adequacy_assessment

import (
	"github.com/google/uuid"
)

type ComplianceRequirementSections struct {
	ID                                uuid.UUID `json:"id"`
	SectionID                         uuid.UUID `json:"sectionId"`
	SectionDescription                string    `json:"sectionDescription"`
	ApplicableSectionUgandanLaw       string    `json:"applicableSectionUgandanLaw"`
	ApplicableSectionTargetCountryLaw string    `json:"applicableSectionTargetCountryLaw"`
	DetailedComplianceAnalysis        string    `json:"detailedComplianceAnalysis"`
}
type AssessmentRequirementResponse struct {
	TrackingNumber       string                          `json:"trackingNumber"`
	DestinationCountryID string                          `json:"destinationCountryId"`
	DestinationCountry   string                          `json:"destinationCountry"`
	LawName              string                          `json:"lawName"`
	LawId                string                          `json:"lawId"`
	ForeignLawName       string                          `json:"foreignLawName"`
	Reason               string                          `json:"reason"`
	Sections             []ComplianceRequirementSections `json:"sections"`
	CreatedAt            string                          `json:"createdAt"`
	UpdatedAt            string                          `json:"updatedAt"`
}

type DueDiligenceResponse struct {
	TrackingNumber              string `json:"trackingNumber"`
	IsRegistered                bool   `json:"isRegistered"`
	HasReviewedDocumentPolicies bool   `json:"hasReviewedDocumentPolicies"`
	HasInvestigatedMediaReports bool   `json:"hasInvestigatedMediaReports"`
	HasCertifications           bool   `json:"hasCertifications"`
}

type AdequacyAssessmentRowResponse struct {
	ID                   uuid.UUID   `json:"id"`
	TrackingNumber       string      `json:"trackingNumber"`
	ApplicationID        uuid.UUID   `json:"applicationId"`
	ApplicationStatus    string      `json:"applicationStatus"`
	RegistryID           uuid.UUID   `json:"registryId,omitempty"`
	DestinationCountryID string      `json:"destinationCountryId"`
	LawId                string      `json:"lawId"`
	ForeignLawName       string      `json:"foreignLawName"`
	Reason               string      `json:"reason"`
	Handlers             interface{} `json:"handlers,omitempty"`
	Name                 string      `json:"name"`
	Email                string      `json:"email"`
	Address              string      `json:"address"`
	Phone                string      `json:"phone"`
	VillageID            uuid.UUID   `json:"villageId"`
	CreatedAt            string      `json:"createdAt"`
	UpdatedAt            string      `json:"updatedAt"`
}
