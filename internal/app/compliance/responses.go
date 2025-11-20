package compliance

import (
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type ComplainceInitResponse struct {
	ReportMonth int64  `json:"reportMonth"`
	ReportYear  string `json:"reportYear"`
	Overview    string `json:"overview"`
}

type ComplaincePdpoRegistrationResponse struct {
	StartDate   string         `json:"startDate"`
	ExpiryDate  string         `json:"endDate"`
	ChangesMade map[string]any `json:"changesMade"`
}

type ComplainceDpoTeamMemberResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Position string    `json:"position"`
}

type ComplainceLeadershipAndOversightResponse struct {
	ReportingLine                    string                            `json:"reportingLine"`
	HasSeniorManagementAccess        bool                              `json:"hasSeniorManagementAccess"`
	HasPerformanceAppraisal          bool                              `json:"hasPerformanceAppraisal"`
	PerformanceAppraisalFilename     string                            `json:"performanceAppraisalFilename"`
	HasJobDescription                bool                              `json:"hasJobDescription"`
	JobDescriptionFilename           string                            `json:"jobDescriptionFilename"`
	SeniorManagementMeetingFrequency string                            `json:"seniorManagementMeetingFrequency"`
	AllocatedResources               string                            `json:"allocatedResources"`
	TeamMembers                      []ComplainceDpoTeamMemberResponse `json:"teamMembers"`
}

type ComplainceNoticesPolicyProcedureResponse struct {
	PoliciesAvailableToStaff  bool               `json:"policiesAvailableToStaff"`
	PolicyCommunicationMethod string             `json:"policyCommunicationMethod"`
	Policies                  []ComplaincePolicy `json:"policies"`
}

type ComplainceTrainingAwarenessResponse struct {
	PrivacyDayReport             string                        `json:"privacyDayReport"`
	PrivacyDayReportFilename     string                        `json:"privacyDayReportFilename"`
	TrainingsAttended            []DpoTrainingAttended         `json:"trainingsAttended"`
	StaffTrainingsConducted      []DpoStaffTrainingConducted   `json:"staffTrainingsConducted"`
	ThirdPartyTrainingsConducted []ThirdPartyTrainingConducted `json:"thirdPartyTrainingsConducted"`
}

type ComplaintDetailResponse struct {
	NatureOfComplaint string `json:"natureOfComplaint" validate:"required"`
	TotalComplaints   int64  `json:"totalComplaints"`
	ResolvedCount     int64  `json:"resolvedCount"`
	PendingCount      int64  `json:"pendingCount"`
}

type ComplianceComplaintResponse struct {
	ReceivedComplaints         bool                      `json:"receivedComplaints"`
	CommonComplaintDescription string                    `json:"commonComplaintDescription"`
	PreventiveMeasures         string                    `json:"preventiveMeasures"`
	ComplaintDetails           []ComplaintDetailResponse `json:"complaintDetails"`
}

type AttachmentResponse struct {
	Key      string `json:"key"`
	Section  string `json:"section"`
	FileName string `json:"fileName"`
}

type ComplainceAttachmentsResponse struct {
	Attachments []AttachmentResponse `json:"attachments" validate:"required"`
}

type ComplianceBreachResponse struct {
	SufferedBreaches              bool                   `json:"sufferedBreaches" binding:"required"`
	FrequentCauseDescription      string                 `json:"frequentCauseDescription,omitempty"`
	PreventiveMeasuresImplemented string                 `json:"preventiveMeasuresImplemented,omitempty"`
	BreachDetails                 []BreachDetailResponse `json:"breachDetails,omitempty"`
}

type BreachDetailResponse struct {
	BreachTypeId     uuid.UUID `json:"breachTypeId" binding:"required"`
	BreachTypeName   string    `json:"breachTypeName" binding:"required"`
	BreachTypeOther  string    `json:"breachTypeOther,omitempty"`
	NumberOfBreaches int64     `json:"numberOfBreaches" binding:"min=0"`
	BreachYear       int64     `json:"breachYear" binding:"required,min=2000,max=2030"`
	ResolvedCount    int64     `json:"resolvedCount" binding:"min=0"`
	PendingCount     int64     `json:"pendingCount" binding:"min=0"`
}

type ComplianceImpactAssessmentResponse struct {
	ConductedAssessments       bool                             `json:"conductedAssessments"`
	KeyFindingsRecommendations string                           `json:"keyFindingsRecommendations"`
	ImplementedMeasures        string                           `json:"implementedMeasures"`
	AssessmentDetails          []ImpactAssessmentDetailResponse `json:"assessmentDetails"`
}

type ImpactAssessmentDetailResponse struct {
	DataActivity             string `json:"dataActivity"`
	AssessmentConclusionDate string `json:"assessmentConclusionDate"`
	AssessmentDocumentPath   string `json:"assessmentDocumentPath"`
}

type ComplianceAuditResponse struct {
	ConductedAudits     bool                            `json:"conductedAudits"`
	KeyFindingsSummary  string                          `json:"keyFindingsSummary"`
	ImplementedMeasures string                          `json:"implementedMeasures"`
	AuditDetails        []ComplianceAuditDetailResponse `json:"auditDetails"`
}

type ComplianceAuditDetailResponse struct {
	CategoryType             db.AuditCategoryTypeEnum `json:"categoryType"`
	CategoryName             string                   `json:"categoryName"`
	NumberOfAudits           int64                    `json:"numberOfAudits"`
	ImplementationPercentage int64                    `json:"implementationPercentage"`
	AuditDocumentPath        string                   `json:"auditDocumentPath"`
}

type QueryResponse struct {
	ID            uuid.UUID `json:"id"`
	ApplicationID uuid.UUID `json:"applicationId"`
	Status        string    `json:"status"`
	UserID        uuid.UUID `json:"userId"`
	Type          string    `json:"type"`
	Comment       string    `json:"comment"`
	CreatedAt     string    `json:"createdAt"`
	Data          QueryData `json:"data"`
}

type ComplianceResponse struct {
	ID             uuid.UUID   `json:"id"`
	ApplicationId  uuid.UUID   `json:"applicationId"`
	Name           string      `json:"name"`
	ReportMonth    int64       `json:"reportMonth"`
	ReportYear     string      `json:"reportYear"`
	Overview       string      `json:"overview"`
	ConclusionText string      `json:"conclusionText"`
	TrackingNumber string      `json:"trackingNumber"`
	Status         string      `json:"status"`
	Filename       string      `json:"filename,omitempty"`
	Email          string      `json:"email"`
	Phone          string      `json:"phone"`
	Handlers       interface{} `json:"handlers,omitempty"`
	ApprovedAt     string      `json:"approvedAt"`
	CreatedAt      string      `json:"createdAt"`
	UpdatedAt      string      `json:"updatedAt"`
}

type DeclarationResponse struct {
	ID                    uuid.UUID `json:"id"`
	DeclarantName         string    `json:"declarantName"`
	PersonSubmittingName  string    `json:"personSubmittingName"`
	PersonSubmittingTitle string    `json:"personSubmittingTitle"`
	DateSubmitted         string    `json:"dateSubmitted"`
	ConclusionText        string    `json:"conclusionText"`
}
