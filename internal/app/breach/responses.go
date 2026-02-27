package breach

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type BreachResponse struct {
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
	Gravity           float64     `json:"gravity"`
	VillageID         uuid.UUID   `json:"villageId"`
	Comment           string      `json:"comment"`
	DppComment        string      `json:"dppComment"`
	DppReportFilename string      `json:"dppReportFilename"`
	CreatedAt         string      `json:"createdAt"`
	UpdatedAt         string      `json:"updatedAt"`
}

type BreachUnderInvestigationResponse struct {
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
	Gravity           float64     `json:"gravity"`
	VillageID         uuid.UUID   `json:"villageId"`
	Comment           string      `json:"comment"`
	DppComment        string      `json:"dppComment"`
	DppReportFilename string      `json:"dppReportFilename"`
	CreatedAt         string      `json:"createdAt"`
	UpdatedAt         string      `json:"updatedAt"`
}

type GetBreachDetailsAndSubjectsResponse struct {
	TrackingNumber        string                             `json:"trackingNumber"`
	BreachDate            string                             `json:"breachDate"`
	Details               string                             `json:"details"`
	LikelyCauses          string                             `json:"likelyCauses,omitempty"`
	AffectedDataSubjects  int32                              `json:"affectedDataSubjects"`
	IndividualsAware      bool                               `json:"individualsAware"`
	AwarenessMethod       string                             `json:"awarenessMethod,omitempty"`
	AwarenessDetails      string                             `json:"awarenessDetails,omitempty"`
	IndividualsComplained bool                               `json:"individualsComplained"`
	ComplaintDetails      string                             `json:"complaintDetails,omitempty"`
	ReportedToAuthorities bool                               `json:"reportedToAuthorities"`
	Gravity               float64                            `json:"gravity"`
	DataSubjects          []string                           `json:"dataSubjects"`
	HasMediaCoverage      bool                               `json:"hasMediaCoverage"`
	MediaCoverageLink     string                             `json:"mediaCoverageLink"`
	PersonalDataAffected  []utils.SingleDataCategoryResponse `json:"personalDataAffected"`
}

type ContainmentRecoveryResponse struct {
	TrackingNumber         string              `json:"trackingNumber"`
	MeasuresBeforeBreach   string              `json:"measuresBeforeBreach"`
	PreventiveMeasures     []PreventiveMeasure `json:"preventiveMeasures"`
	RemedialActions        string              `json:"remedialActions"`
	MinimizedEffectTaken   bool                `json:"minimizedEffectTaken"`
	MinimizedEffectDetails string              `json:"minimizedEffectDetails"`
	DataRecovered          bool                `json:"dataRecovered"`
	DataRecoveryDetails    string              `json:"dataRecoveryDetails"`
	CreatedAt              string              `json:"createdAt"`
	UpdatedAt              string              `json:"updatedAt"`
}

type BreachConsequenceResponse struct {
	ID                  uuid.UUID `json:"id"`
	BreachID            uuid.UUID `json:"breachId"`
	ConsequenceTypeID   uuid.UUID `json:"consequenceTypeId"`
	ConsequenceTypeDesc string    `json:"consequenceTypeDescription"`
	Notes               string    `json:"notes"`
	CreatedAt           string    `json:"createdAt"`
	UpdatedAt           string    `json:"updatedAt"`
}

type BreachPotentialHarmResponse struct {
	HarmID      uuid.UUID `json:"harmId"`
	HarmName    string    `json:"harmName"`
	HarmDesc    string    `json:"harmDescription"`
	Scale       int64     `json:"scale"`
	SubmittedBy string    `json:"submittedBy"`
	CreatedAt   string    `json:"createdAt"`
}

type CreateBreachAttachmentResponse struct {
	TrackingNumber string `json:"trackingNumber"`
}

type PotentialHarmResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Scale       int64  `json:"scale"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type BreachConsequenceTypeResponse struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type BreachReportResponse struct {
	Background               string   `json:"background"`
	InvestigationSummary     string   `json:"investigationSummary"`
	PotentialRiskAssessment  string   `json:"potentialRiskAssessment"`
	PotentialHarmsAssessment string   `json:"potentialHarmsAssessment"`
	ConsequencesAssessment   string   `json:"consequencesAssessment"`
	DataSecurityBreach       string   `json:"dataSecurityBreach"`
	BreachCauses             []string `json:"breachCauses"`
	ActionsTaken             []string `json:"actionsTaken"`
	SubjectNotification      string   `json:"subjectNotification"`
	Conclusion               string   `json:"conclusion"`
}
