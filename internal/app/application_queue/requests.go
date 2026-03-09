package applicationqueue

import (
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type AutoAssignmentRequest struct {
	ApplicationType db.ApplicationType          `json:"applicationType"`
	UserType        db.ApplicationTaskQueueType `json:"userType"`
	ApprovalLevel   string                      `json:"approvalLevel"`
}

type ManualAssignmentRequest struct {
	ActionId string `json:"actionId"`
	UserId   string `json:"userId"`
}

type ReAssignmentRequest struct {
	TaskId string `json:"taskId"`
	UserId string `json:"userId"`
}

type FieldData struct {
	FieldName string `json:"fieldName"`
	Message   string `json:"message"`
}

type Section struct {
	Section string      `json:"section"`
	Fields  []FieldData `json:"fields"`
}

type QueryApplicationRequest struct {
	TaskID   string    `json:"taskId"`
	Comment  string    `json:"comment"`
	Sections []Section `json:"sections"`
}

type ResolvedIssue struct {
	Title                  string `json:"title"`
	ComplainantsSubmission string `json:"complainantsSubmission"`
	RespondentSubmission   string `json:"respondentSubmission"`
	Determination          string `json:"determination"`
}

type Decision struct {
	Summary         string          `json:"summary"`
	BackgroundFacts []string        `json:"backgroundFacts"`
	Issues          []string        `json:"issues"`
	ResolvedIssues  []ResolvedIssue `json:"resolvedIssues"`
	Declarations    []string        `json:"declarations"`
	Orders          []string        `json:"orders"`
}

type Recommendation struct {
	ID             string `json:"id"`
	Section        string `json:"section"`
	Recommendation string `json:"recommendation"`
	Position       int64  `json:"position"`
}

type BreachReport struct {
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
	Recommendations          []string `json:"recommendations"`
}

type AdequacyAssessmentLetter struct {
	Recommendation string `json:"recommendation"`
	Reference      string `json:"reference"`
	AddresseName   string `json:"addresseName"`
}

type ApprovalRequest struct {
	TaskID          string           `json:"taskId"`
	Comment         string           `json:"comment"`
	EscalateDpp     bool             `json:"escalateDpp"`
	Decision        Decision         `json:"decision,omitempty"`
	Recommendations []Recommendation `json:"recommendations,omitempty"`
	BreachReport    BreachReport     `json:"breachReport,omitempty"`
	AdequacyAssessmentLetter AdequacyAssessmentLetter `json:"adequacyAssessmentLetter,omitempty"`
}

type QueryResponseRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Comment        string `json:"comment"`
}
