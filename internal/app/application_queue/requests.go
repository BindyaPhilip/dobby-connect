package applicationqueue

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type AutoAssignmentRequest struct {
	ApplicationType db.ApplicationType          `json:"applicationType"`
	UserType        db.ApplicationTaskQueueType `json:"userType"`
	ApprovalLevel   string                      `json:"approvalLevel"`
}

type ManualAssignmentRequest struct {
	TrackingNumber string    `json:"trackingNumber"`
	OfficerId      uuid.UUID `json:"officerId"`
}

type QueryData struct {
	Sections []struct {
		Message string   `json:"message"`
		Section string   `json:"section"`
		Fields  []string `json:"fields"`
	} `json:"sections"`
}

type QueryApplicationRequest struct {
	TaskID  string    `json:"taskId"`
	Comment string    `json:"comment"`
	Data    QueryData `json:"data"`
}

type ResolvedIssue struct {
	Title                  string `json:"title"`
	ComplainantsSubmission string `json:"complainantsSubmission"`
	RespondentSubmission   string `json:"respondentSubmission"`
	Determination          string `json:"determination"`
}

type Decision struct {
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

type ApprovalRequest struct {
	TaskID          string           `json:"taskId"`
	Comment         string           `json:"comment"`
	Decision        Decision         `json:"decision,omitempty"`
	Recommendations []Recommendation `json:"recommendations,omitempty"`
}

type QueryResponseRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Comment        string `json:"comment"`
}
