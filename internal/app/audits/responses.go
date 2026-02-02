package audit

import (
	"github.com/google/uuid"
)

type AuditResponse struct {
	ID                uuid.UUID `json:"id"`
	TrackingNumber    string    `json:"trackingNumber"`
	ApplicationStatus string    `json:"applicationStatus"`
	ApplicationID     uuid.UUID `json:"applicationId"`
	RegistryID        uuid.UUID `json:"registryId"`
	DateTime          string    `json:"dateTime"`
	Purpose           string    `json:"purpose"`
	OfficerID         uuid.UUID `json:"officerId"`
	Title             string    `json:"title"`
	ScopeSummary      string    `json:"scopeSummary"`
	IntendedAudience  string    `json:"intendedAudience"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	StreetAddress     string    `json:"streetAddress"`
	Phone             string    `json:"phone"`
	VillageID         uuid.UUID `json:"villageId"`
	CreatedAt         string    `json:"createdAt"`
	UpdatedAt         string    `json:"updatedAt"`
}

type AuditRowResponse struct {
	ID                uuid.UUID   `json:"id"`
	RegistryID        uuid.UUID   `json:"registryId"`
	ApplicationID     uuid.UUID   `json:"ApplicationId"`
	DateTime          string      `json:"dateTime"`
	Purpose           string      `json:"purpose"`
	OfficerID         uuid.UUID   `json:"officerId"`
	Title             string      `json:"title"`
	ScopeSummary      string      `json:"scopeSummary"`
	IntendedAudience  string      `json:"intendedAudience"`
	Name              string      `json:"name"`
	Email             string      `json:"email"`
	StreetAddress     string      `json:"streetAddress"`
	Phone             string      `json:"phone"`
	VillageID         uuid.UUID   `json:"villageId"`
	Handlers          interface{} `json:"handlers"`
	TrackingNumber    string      `json:"trackingNumber"`
	ReportFileName    string      `json:"reportFileName"`
	ApplicationStatus string      `json:"applicationStatus"`
	CreatedAt         string      `json:"createdAt"`
	UpdatedAt         string      `json:"updatedAt"`
}

type ExecutiveSummaryResponse struct {
	ID                      uuid.UUID `json:"id"`
	SummaryText             string    `json:"summaryText"`
	KeyComplianceFindings   string    `json:"keyComplianceFindings"`
	OverallComplianceStatus string    `json:"overallComplianceStatus"`
	NextAuditDate           string    `json:"nextAuditDate"`
}

type OverviewResponse struct {
	ID                      uuid.UUID `json:"id"`
	Background              string    `json:"background"`
	OrganizationDescription string    `json:"organizationDescription"`
	EntryMeetingDate        string    `json:"entryMeetingDate"`
	DataCollectionMethods   []string  `json:"dataCollectionMethods"`
}

type ReviewAndScopeOfAuditResponse struct {
	ID                         uuid.UUID `json:"id"`
	DepartmentsAudited         []string  `json:"departmentsAudited"`
	AuditLocation              string    `json:"auditLocation"`
	ExpectedActionFromFindings string    `json:"expectedActionFromFindings"`
	DocumentationSummary       string    `json:"documentationSummary"`
	InterviewsSummary          string    `json:"interviewsSummary"`
	SamplingSummary            string    `json:"samplingSummary"`
	RatingMethodologySummary   string    `json:"ratingMethodologySummary"`
	ThematicAreasAudited       []string  `json:"thematicAreasAudited"`
}

type RequirementResponse struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
	Findings    string    `json:"findings"`
}

type SectionResponse struct {
	ID              uuid.UUID             `json:"id"`
	Description     string                `json:"description"`
	Requirements    []RequirementResponse `json:"requirements"`
	AssuranceRating string                `json:"assuranceRating"`
}

type FindingsResponse struct {
	Sections []SectionResponse `json:"sections"`
}

type OverallRatingResponse struct {
	ID                     uuid.UUID `json:"id"`
	OverallAssuranceRating string    `json:"overallAssuranceRating"`
	Comments               string    `json:"comments"`
}

type RecommendationResponse struct {
	ID                       uuid.UUID        `json:"id"`
	Recommendations          []Recommendation `json:"recommendations"`
	AdditionalRecommendation string           `json:"additionalRecommendation"`
}

type AuditRequirementResponse struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
	Position    int64     `json:"position"`
}

type AuditSectionResponse struct {
	ID           uuid.UUID                  `json:"id"`
	Description  string                     `json:"description"`
	Position     int64                      `json:"position"`
	Scope        string                     `json:"scope"`
	Requirements []AuditRequirementResponse `json:"requirements"`
}
