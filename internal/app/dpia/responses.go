package dpia

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type BackgroundInformationResponse struct {
	Id                            uuid.UUID `json:"id"`
	ProcessingActivityDescription string    `json:"processingActivityDescription"`
	ProcessingActivityPurpose     string    `json:"processingActivityPurpose"`
	ProcessingActivityLegalBasis  string    `json:"processingActivityLegalBasis"`
	DataCollectedSecondaryPurpose string    `json:"dataCollectedSecondaryPurpose"`
	SecondaryProcessingLegalBasis string    `json:"secondaryProcessingLegalBasis"`
	FunctionCreepPrevention       string    `json:"functionCreepPrevention"`
	IndividualProcessingBenefits  string    `json:"individualProcessingBenefits"`
	CompanyProcessingBenefits     string    `json:"companyProcessingBenefits"`
	CreatedAt                     string    `json:"createdAt"`
	UpdatedAt                     string    `json:"updatedAt"`
}

type PrivacyAssessmentResponse struct {
	Id               uuid.UUID `json:"id"`
	DataCollectionID uuid.UUID `json:"dataCollectionId"`
	Name             string    `json:"name"`
	Options          []string  `json:"options"`
	DpiaPlace        string    `json:"dpiaPlace"`
	OtherDescription string    `json:"otherDescription"`
	CreatedAt        string    `json:"createdAt"`
	UpdatedAt        string    `json:"updatedAt"`
}

type ScopeOfProcessingResponse struct {
	Id                                   uuid.UUID                          `json:"id"`
	DataProcessingJustification          string                             `json:"dataProcessingJustification"`
	PersonalData                         []utils.SingleDataCategoryResponse `json:"personalData"`
	DataCollectionFrequency              db.DpiaDataCollectionFrequency     `json:"dataCollectionFrequency"`
	DataCollectionProcedures             []string                           `json:"dataCollectionProcedure"`
	RetentionPolicy                      string                             `json:"retentionPolicy"`
	RetentionJustification               string                             `json:"retentionJustification"`
	GeographicalScopeAndRegulatoryImpact string                             `json:"geographicalScopeAndRegulatoryImpact"`
	StorageMethodsAndSecurity            string                             `json:"storageMethodsAndSecurity"`
	ProcessingIntrusivenessAssessment    string                             `json:"processingIntrusivenessAssessment"`
	CreatedAt                            string                             `json:"createdAt"`
	UpdatedAt                            string                             `json:"updatedAt"`
}

type NatureOfDataProcessingResponse struct {
	Id                               uuid.UUID `json:"id"`
	DataDeletionProtocol             string    `json:"dataDeletionProtocol"`
	DataSources                      []string  `json:"dataSources"`
	DataSourcesOtherDescription      string    `json:"dataSourcesOtherDescription"`
	DataRecipients                   string    `json:"dataRecipients"`
	DataThirdPartyRecipients         string    `json:"dataThirdPartyRecipients"`
	DataAutomatedDecisionsProcessing string    `json:"dataAutomatedDecisionsProcessing"`
	CreatedAt                        string    `json:"createdAt"`
	UpdatedAt                        string    `json:"updatedAt"`
}

type ContextOfProcessingResponse struct {
	Id                               uuid.UUID `json:"id"`
	IndividualRelationship           string    `json:"individualRelationship"`
	OtherIndividualRelationship      string    `json:"otherIndividualRelationship"`
	IndividualDataControl            string    `json:"individualDataControl"`
	IndividualsExpectDataUsage       bool      `json:"individualsExpectDataUsage"`
	IncludesChildrenOrVulnerableData bool      `json:"includesChildrenOrVulnerableData"`
	IndividualsArePaid               bool      `json:"individualsArePaid"`
	DataAccuracyMeasures             string    `json:"dataAccuracyMeasures"`
	PriorRiskAndInnovationAssessment string    `json:"priorRiskAndInnovationAssessment"`
	IsNovelProcessing                bool      `json:"isNovelProcessing"`
	StateOfTechnology                string    `json:"stateOfTechnology"`
	HasPublicConcern                 bool      `json:"hasPublicConcern"`
	AdheresToApprovedCodeOfConduct   bool      `json:"adheresToApprovedCodeOfConduct"`
	CreatedAt                        string    `json:"createdAt"`
	UpdatedAt                        string    `json:"updatedAt"`
}

type ConsultationAndRightsResponse struct {
	Id                                      uuid.UUID `json:"id"`
	IndividualDataControl                   string    `json:"individualDataControl"`
	HasSufficientInformationForTransparency bool      `json:"hasSufficientInformationForTransparency"`
	StakeholderConsultation                 string    `json:"stakeholderConsultation"`
	UnplannedConsultationJustification      string    `json:"unplannedConsultationJustification"`
	OrganizationInvolvement                 string    `json:"organizationInvolvement"`
	NotificationMechanism                   string    `json:"notificationMechanism"`
	RequiresProcessorAssistance             bool      `json:"requiresProcessorAssistance"`
	RequiresExpertAssistance                bool      `json:"requiresExpertAssistance"`
	DataSubjectRights                       string    `json:"dataSubjectRights"`
	ReliesOnConsent                         bool      `json:"reliesOnConsent"`
	ConsentMechanism                        string    `json:"consentMechanism"`
	InternationalSafeguardMechanisms        string    `json:"internationalSafeguardMechanisms"`
	CreatedAt                               string    `json:"createdAt"`
	UpdatedAt                               string    `json:"updatedAt"`
}

type RiskAssessmentMatrixResponse struct {
	TrackingNumber     string                   `json:"trackingNumber"`
	Risks              []RiskAssessment         `json:"risks"`
	Consultations      []RiskConsultation       `json:"consultations"`
	ActionPlans        []RiskActionPlan         `json:"actionPlans"`
	MitigationMeasures []RiskMitigationMeasures `json:"mitigationMeasures"`
	SignOffData        SignOffData              `json:"signOffData"`
}

type DpiaRowResponse struct {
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
