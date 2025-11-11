package compliance

import (
	"fmt"
	"strings"

	"github.com/pkg/errors"

	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type ComplainceInitRequest struct {
	//For all
	TrackingNumber string `json:"trackingNumber"`
	ReportMonth    int64  `json:"reportMonth"`
	ReportYear     string `json:"reportYear"`
	Overview       string `json:"overview"`
}

func (r *ComplainceInitRequest) Validate() error {
	if r.ReportMonth < 1 || r.ReportMonth > 12 {
		return fmt.Errorf("reportMonth must be between 1 and 12")
	}
	if r.Overview == "" {
		return fmt.Errorf("overview must not be empty")
	}
	return nil
}

type ComplaincePdpoRegistration struct {
	TrackingNumber string         `json:"trackingNumber"`
	StartDate      string         `json:"startDate"`
	ExpiryDate     string         `json:"endDate"`
	ChangesMade    map[string]any `json:"changesMade"`
}

type ComplainceDpoTeamMemberRequest struct {
	Name     string `json:"name"`
	Position string `json:"position"`
}

type ComplainceLeadershipAndOversightRequest struct {
	TrackingNumber                   string                           `json:"trackingNumber"`
	ReportingLine                    string                           `json:"reportingLine"`
	HasPerformanceAppraisal          bool                             `json:"hasPerformanceAppraisal"`
	PerformanceAppraisalFilename     string                           `json:"performanceAppraisalFilename"`
	HasJobDescription                bool                             `json:"hasJobDescription"`
	JobDescriptionFilename           string                           `json:"jobDescriptionFilename"`
	HasSeniorManagementAccess        bool                             `json:"hasSeniorManagementAccess"`
	SeniorManagementMeetingFrequency string                           `json:"seniorManagementMeetingFrequency"`
	AllocatedResources               string                           `json:"allocatedResources"`
	TeamMembers                      []ComplainceDpoTeamMemberRequest `json:"teamMembers"`
}

func (r *ComplainceLeadershipAndOversightRequest) Validate() error {
	if strings.TrimSpace(r.ReportingLine) == "" {
		return fmt.Errorf("reportingLine must not be empty")
	}
	if r.HasPerformanceAppraisal && strings.TrimSpace(r.PerformanceAppraisalFilename) == "" {
		return errors.New("Please upload a performance appraisal")
	}
	if r.HasJobDescription && strings.TrimSpace(r.JobDescriptionFilename) == "" {
		return errors.New("Please upload a job description")
	}
	if len(r.TeamMembers) < 1 {
		return errors.New("Please add team members")
	}

	if len(r.ReportingLine) > 500 {
		return fmt.Errorf("reportingLine must not exceed 500 characters")
	}

	if len(r.SeniorManagementMeetingFrequency) > 500 {
		return fmt.Errorf("Senior Management Meeting Frequency must not exceed 500 characters ")
	}

	if len(r.AllocatedResources) > 500 {
		return fmt.Errorf("Allocated Resources must not exceed 500 characters ")
	}

	return nil
}

type ComplaincePolicy struct {
	PolicyTitle        string   `json:"policyTitle"`
	IsSelected         bool     `json:"isSelected"`
	ApprovalDate       string   `json:"approvalDate"`
	ReviewDate         string   `json:"reviewDate"`
	TrainingsConducted int64    `json:"trainingsConducted"`
	Attachments        []string `json:"attachments"`
}
type ComplainceNoticesPolicyProcedureRequest struct {
	TrackingNumber            string             `json:"trackingNumber"`
	PoliciesAvailableToStaff  bool               `json:"policiesAvailableToStaff"`
	PolicyCommunicationMethod string             `json:"policyCommunicationMethod"`
	Policies                  []ComplaincePolicy `json:"policies"`
}

type DpoTrainingAttended struct {
	TrainingTitle string `json:"trainingTitle"`
	ConductedBy   string `json:"conductedBy"`
	TrainingDate  string `json:"trainingDate"`
	EvidencePath  string `json:"evidencePath"`
}

type DpoStaffTrainingConducted struct {
	Department             string `json:"department"`
	TotalStaffToTrain      int64  `json:"totalStaffToTrain"`
	StaffCompletedTraining int64  `json:"staffCompletedTraining"`
	EvidencePath           string `json:"evidencePath"`
}

type ThirdPartyTrainingConducted struct {
	ThirdPartyName    string `json:"thirdPartyName"`
	TotalToTrain      int64  `json:"totalToTrain"`
	CompletedTraining int64  `json:"completedTraining"`
	EvidencePath      string `json:"evidencePath"`
}

type ComplainceTrainingAwarenessRequest struct {
	TrackingNumber               string                        `json:"trackingNumber"`
	PrivacyDayReport             string                        `json:"privacyDayReport"`
	PrivacyDayReportFilename     string                        `json:"privacyDayReportFilename"`
	TrainingsAttended            []DpoTrainingAttended         `json:"trainingsAttended"`
	StaffTrainingsConducted      []DpoStaffTrainingConducted   `json:"staffTrainingsConducted"`
	ThirdPartyTrainingsConducted []ThirdPartyTrainingConducted `json:"thirdPartyTrainingsConducted"`
}

type ComplaintDetailRequest struct {
	NatureOfComplaint string `json:"natureOfComplaint"`
	TotalComplaints   int64  `json:"totalComplaints"`
	ResolvedCount     int64  `json:"resolvedCount"`
	PendingCount      int64  `json:"pendingCount"`
}

type ComplianceComplaintRequest struct {
	TrackingNumber             string                   `json:"trackingNumber"`
	ReceivedComplaints         bool                     `json:"receivedComplaints"`
	CommonComplaintDescription string                   `json:"commonComplaintDescription"`
	PreventiveMeasures         string                   `json:"preventiveMeasures"`
	ComplaintDetails           []ComplaintDetailRequest `json:"complaintDetails"`
}

type ComplainceConclusionRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	ConclusionText string `json:"conclusionText"`
}

type AttachmentRequest struct {
	Key      string `json:"key"`
	Section  string `json:"section"`
	FileName string `json:"fileName"`
}

type ComplainceAttachmentsRequest struct {
	TrackingNumber string              `json:"trackingNumber"`
	Attachments    []AttachmentRequest `json:"attachments"`
}

type ComplianceBreachRequest struct {
	TrackingNumber                string                `json:"trackingNumber"`
	SufferedBreaches              bool                  `json:"sufferedBreaches" binding:"required"`
	FrequentCauseDescription      string                `json:"frequentCauseDescription,omitempty"`
	PreventiveMeasuresImplemented string                `json:"preventiveMeasuresImplemented,omitempty"`
	BreachDetails                 []BreachDetailRequest `json:"breachDetails,omitempty"`
}

type BreachDetailRequest struct {
	BreachType       db.BreachTypeEnum `json:"breachType" binding:"required"`
	BreachTypeOther  string            `json:"breachTypeOther,omitempty"`
	NumberOfBreaches int64             `json:"numberOfBreaches" binding:"min=0"`
	BreachYear       int64             `json:"breachYear" binding:"required,min=2000,max=2030"`
	ResolvedCount    int64             `json:"resolvedCount" binding:"min=0"`
	PendingCount     int64             `json:"pendingCount" binding:"min=0"`
}

type ComplianceImpactAssessmentRequest struct {
	TrackingNumber             string                          `json:"trackingNumber"`
	ConductedAssessments       bool                            `json:"conductedAssessments"`
	KeyFindingsRecommendations string                          `json:"keyFindingsRecommendations"`
	ImplementedMeasures        string                          `json:"implementedMeasures"`
	AssessmentDetails          []ImpactAssessmentDetailRequest `json:"assessmentDetails"`
}

type ImpactAssessmentDetailRequest struct {
	DataActivity             string `json:"dataActivity"`
	AssessmentConclusionDate string `json:"assessmentConclusionDate"`
	AssessmentDocumentPath   string `json:"assessmentDocumentPath"`
}

type ComplianceAuditRequest struct {
	TrackingNumber      string                         `json:"trackingNumber"`
	ConductedAudits     bool                           `json:"conductedAudits"`
	KeyFindingsSummary  string                         `json:"keyFindingsSummary"`
	ImplementedMeasures string                         `json:"implementedMeasures"`
	AuditDetails        []ComplianceAuditDetailRequest `json:"auditDetails"`
}

type ComplianceAuditDetailRequest struct {
	CategoryType             db.AuditCategoryTypeEnum `json:"categoryType"`
	CategoryName             string                   `json:"categoryName"`
	NumberOfAudits           int64                    `json:"numberOfAudits"`
	ImplementationPercentage int64                    `json:"implementationPercentage"`
	AuditDocumentPath        string                   `json:"auditDocumentPath"`
}

type Recommendation struct {
	Section        string `json:"section"`
	Recommendation string `json:"recommendation"`
	Position       int64  `json:"position"`
}

type ApproveComplianceRequest struct {
	TaskID          string           `json:"taskId"`
	Comment         string           `json:"comment"`
	Recommendations []Recommendation `json:"recommendations"`
}

type QueryData struct {
	Sections []struct {
		Message string   `json:"message"`
		Section string   `json:"section"`
		Fields  []string `json:"fields"`
	} `json:"sections"`
}

type QueryComplianceRequest struct {
	TaskId  string    `json:"taskId"`
	Comment string    `json:"comment"`
	Data    QueryData `json:"data"`
}

type DeclarationRequest struct {
	TrackingNumber        string `json:"trackingNumber"`
	DeclarantName         string `json:"declarantName"`
	PersonSubmittingName  string `json:"personSubmittingName"`
	PersonSubmittingTitle string `json:"personSubmittingTitle"`
	DateSubmitted         string `json:"dateSubmitted"`
}

type SubmitComplianceRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
