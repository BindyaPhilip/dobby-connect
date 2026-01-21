package audit

type AuditRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	RegistryId     string `json:"registryId"`
	DateTime       string `json:"dateTime"`
	Purpose        string `json:"purpose"`
	Officer        string `json:"officer"`
}

type GeneralReportRequest struct {
	TrackingNumber   string `json:"trackingNumber"`
	Title            string `json:"title"`
	ScopeSummary     string `json:"scopeSummary"`
	IntendedAudience string `json:"intendedAudience"`
}

type ExecutiveSummaryRequest struct {
	TrackingNumber          string `json:"trackingNumber"`
	SummaryText             string `json:"summaryText"`
	KeyComplianceFindings   string `json:"keyComplianceFindings"`
	OverallComplianceStatus string `json:"overallComplianceStatus"`
	NextAuditDate           string `json:"nextAuditDate"`
}

type OverviewRequest struct {
	TrackingNumber          string   `json:"trackingNumber"`
	Background              string   `json:"background"`
	OrganizationDescription string   `json:"organizationDescription"`
	EntryMeetingDate        string   `json:"entryMeetingDate"`
	DataCollectionMethods   []string `json:"dataCollectionMethods"`
}

type ReviewAndScopeOfAuditRequest struct {
	TrackingNumber             string   `json:"trackingNumber"`
	DepartmentsAudited         []string `json:"departmentsAudited"`
	AuditLocation              string   `json:"auditLocation"`
	ExpectedActionFromFindings string   `json:"expectedActionFromFindings"`
	DocumentationSummary       string   `json:"documentationSummary"`
	InterviewsSummary          string   `json:"interviewsSummary"`
	SamplingSummary            string   `json:"samplingSummary"`
	RatingMethodologySummary   string   `json:"ratingMethodologySummary"`
	ThematicAreasAudited       []string `json:"thematicAreasAudited"`
}

type Requirement struct {
	RequirementId string `json:"requirementId"`
	Findings      string `json:"findings"`
}

type Section struct {
	SectionId       string        `json:"sectionId"`
	Requirements    []Requirement `json:"requirements"`
	AssuranceRating string        `json:"assuranceRating"`
}

type OversightAndLeadershipRequest struct {
	TrackingNumber string    `json:"trackingNumber"`
	Sections       []Section `json:"sections"`
}

type PoliciesAndProceduresRequest struct {
	TrackingNumber string    `json:"trackingNumber"`
	Sections       []Section `json:"sections"`
}

type TrainingAndAwarenessRequest struct {
	TrackingNumber string    `json:"trackingNumber"`
	Sections       []Section `json:"sections"`
}

type IndividualsRightsRequest struct {
	TrackingNumber string    `json:"trackingNumber"`
	Sections       []Section `json:"sections"`
}

type TransparencyRequest struct {
	TrackingNumber string    `json:"trackingNumber"`
	Sections       []Section `json:"sections"`
}

type OverallRatingRequest struct {
	TrackingNumber         string `json:"trackingNumber"`
	OverallAssuranceRating string `json:"overallAssuranceRating"`
	Comments               string `json:"comments"`
}

type Recommendation struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}
type RecommendationRequest struct {
	TrackingNumber           string           `json:"trackingNumber"`
	Recommendations          []Recommendation `json:"recommendations"`
	AdditionalRecommendation string           `json:"additionalRecommendation"`
}
type SubmitAuditRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
