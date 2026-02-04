package remedial_action

type ComplianceRemedialActionPlanRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	ComplianceId   string `json:"complianceId"`
	Description    string `json:"description"`
	Filename       string `json:"fileName"`
}

type DpiaRemedialActionPlanRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	DpiaId         string `json:"dpiaId"`
	Description    string `json:"description"`
	Filename       string `json:"fileName"`
}

type SubmitRemedialActionPlanRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
