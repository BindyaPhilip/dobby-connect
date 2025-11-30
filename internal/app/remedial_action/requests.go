package remedial_action

type RemedialActionPlanRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	ComplianceId   string `json:"complianceId"`
	Description    string `json:"description"`
	Filename       string `json:"fileName"`
}

type SubmitRemedialActionPlanRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
