package dpia

import (
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type BackgroundInformationRequest struct {
	TrackingNumber                string `json:"trackingNumber"`
	ProcessingActivityDescription string `json:"processingActivityDescription"`
	ProcessingActivityPurpose     string `json:"processingActivityPurpose"`
	ProcessingActivityLegalBasis  string `json:"processingActivityLegalBasis"`
	DataCollectedSecondaryPurpose string `json:"dataCollectedSecondaryPurpose"`
	SecondaryProcessingLegalBasis string `json:"secondaryProcessingLegalBasis"`
	FunctionCreepPrevention       string `json:"functionCreepPrevention"`
	IndividualProcessingBenefits  string `json:"individualProcessingBenefits"`
	CompanyProcessingBenefits     string `json:"companyProcessingBenefits"`
	CreatedAt                     string `json:"createdAt"`
	UpdatedAt                     string `json:"updatedAt"`
}

type PrivacyAssessmentRequest struct {
	TrackingNumber   string   `json:"trackingNumber"`
	DataCollectionID string   `json:"dataCollectionId"`
	Options          []string `json:"options"`
	OtherDescription string   `json:"otherDescription"`
	DpiaPlace        string   `json:"dpiaPlace"`
}

func (r PrivacyAssessmentRequest) Validate() error {
	return nil
}

type ScopeOfProcessingRequest struct {
	TrackingNumber                       string                            `json:"trackingNumber"`
	PersonalData                         []utils.SingleDataCategoryRequest `json:"personalData"`
	DataProcessingJustification          string                            `json:"dataProcessingJustification"`
	DataCollectionFrequency              db.DpiaDataCollectionFrequency    `json:"dataCollectionFrequency"`
	DataCollectionProcedure              []string                          `json:"dataCollectionProcedure"`
	RetentionPolicy                      string                            `json:"retentionPolicy"`
	RetentionJustification               string                            `json:"retentionJustification"`
	GeographicalScopeAndRegulatoryImpact string                            `json:"geographicalScopeAndRegulatoryImpact"`
	StorageMethodsAndSecurity            string                            `json:"storageMethodsAndSecurity"`
	ProcessingIntrusivenessAssessment    string                            `json:"processingIntrusivenessAssessment"`
}

func (r ScopeOfProcessingRequest) Validate() error {
	return nil
}

type NatureOfDataProcessingRequest struct {
	TrackingNumber                   string   `json:"trackingNumber"`
	DataDeletionProtocol             string   `json:"dataDeletionProtocol"`
	DataSources                      []string `json:"dataSources"`
	DataSourcesOtherDescription      string   `json:"dataSourcesOtherDescription"`
	DataRecipients                   string   `json:"dataRecipients"`
	DataAutomatedDecisionsProcessing string   `json:"dataAutomatedDecisionsProcessing"`
}

func (r NatureOfDataProcessingRequest) Validate() error {
	return nil
}

type ContextOfProcessingRequest struct {
	TrackingNumber                   string   `json:"trackingNumber"`
	IndividualRelationship           []string `json:"individualRelationship"`
	OtherIndividualRelationship      string   `json:"otherIndividualRelationship"`
	IndividualDataControl            string   `json:"individualDataControl"`
	IndividualsExpectDataUsage       bool     `json:"individualsExpectDataUsage"`
	IncludesChildrenOrVulnerableData bool     `json:"includesChildrenOrVulnerableData"`
	IndividualsArePaid               bool     `json:"individualsArePaid"`
	DataAccuracyMeasures             string   `json:"dataAccuracyMeasures"`
	PriorRiskAndInnovationAssessment string   `json:"priorRiskAndInnovationAssessment"`
	IsNovelProcessing                bool     `json:"isNovelProcessing"`
	StateOfTechnology                string   `json:"stateOfTechnology"`
	HasPublicConcern                 bool     `json:"hasPublicConcern"`
	AdheresToApprovedCodeOfConduct   bool     `json:"adheresToApprovedCodeOfConduct"`
}

func (r ContextOfProcessingRequest) Validate() error {
	return nil
}

type ConsultationAndRightsRequest struct {
	TrackingNumber                          string `json:"trackingNumber"`
	IndividualDataControl                   string `json:"individualDataControl"`
	HasSufficientInformationForTransparency bool   `json:"hasSufficientInformationForTransparency"`
	StakeholderConsultation                 string `json:"stakeholderConsultation"`
	UnplannedConsultationJustification      string `json:"unplannedConsultationJustification"`
	OrganizationInvolvement                 string `json:"organizationInvolvement"`
	NotificationMechanism                   string `json:"notificationMechanism"`
	RequiresProcessorAssistance             bool   `json:"requiresProcessorAssistance"`
	RequiresExpertAssistance                bool   `json:"requiresExpertAssistance"`
	DataSubjectRights                       string `json:"dataSubjectRights"`
	ReliesOnConsent                         bool   `json:"reliesOnConsent"`
	ConsentMechanism                        string `json:"consentMechanism"`
	InternationalSafeguardMechanisms        string `json:"internationalSafeguardMechanisms"`
}

func (r ConsultationAndRightsRequest) Validate() error {
	return nil
}

type RiskAssessment struct {
	RiskID          string `json:"riskId"`
	RiskName        string `json:"riskName"`
	RiskDescription string `json:"riskDescription"`
	LikelyHood      int64  `json:"likelyHood"`
	Severity        int64  `json:"severity"`
	Overall         int64  `json:"overall"`
}

type RiskConsultation struct {
	Type           string `json:"type"`
	PeopleInvolved string `json:"peopleInvolved"`
	AdviceSummary  string `json:"adviceSummary"`
	SignoffDate    string `json:"signoffDate"`
}

type RiskActionPlan struct {
	Action      string `json:"action"`
	Date        string `json:"date"`
	Responsible string `json:"responsible"`
	Status      string `json:"status"`
}

type RiskMitigationMeasures struct {
	RiskReference     string `json:"riskReference"`
	MitigationControl string `json:"mitigationControl"`
	Effect            string `json:"effect"`
	ResidualRisk      string `json:"residualRisk"`
	Status            string `json:"status"`
}

type RiskAssessmentMatrixRequest struct {
	TrackingNumber     string                   `json:"trackingNumber"`
	Risks              []RiskAssessment         `json:"risks"`
	Consultations      []RiskConsultation       `json:"consultations"`
	ActionPlans        []RiskActionPlan         `json:"actionPlans"`
	MitigationMeasures []RiskMitigationMeasures `json:"mitigationMeasures"`
	SignOffData        SignOffData              `json:"signOffData"`
}

type SignOffData struct {
	MeasuresApprovedBy         string `json:"measuresApprovedBy"`
	MeasuresApprovedAt         string `json:"measuresApprovedAt"`
	MeasuresApprovedNotes      string `json:"measuresApprovedNotes"`
	ResidualRisksApprovedBy    string `json:"residualRisksApprovedBy"`
	ResidualRisksApprovedAt    string `json:"residualRisksApprovedAt"`
	ResidualRisksApprovedNotes string `json:"residualRisksApprovedNotes"`
	DpoAdviceProvidedAt        string `json:"dpoAdviceProvidedAt"`
	DpoAdviceProvidedNotes     string `json:"dpoAdviceProvidedNotes"`
	DpoAdviceSummary           string `json:"dpoAdviceSummary"`
	DpiaReviewedBy             string `json:"dpiaReviewedBy"`
	DpiaReviewedAt             string `json:"dpiaReviewedAt"`
	DpiaReviewedNotes          string `json:"dpiaReviewedNotes"`
}

type SubmitRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
