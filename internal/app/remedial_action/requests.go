package remedial_action

type RemedialActionPlanRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	ComplianceId   string `json:"complianceId"`
	Description    string `json:"description"`
	Filename       string `json:"fileName"`
}

type ApproveRemedialActionPlanRequest struct {
	TaskID  string `json:"taskId"`
	Comment string `json:"comment"`
}

type QueryRemedialActionPlanRequest struct {
	TaskId  string                 `json:"taskId"`
	Comment string                 `json:"comment"`
	Data    map[string]interface{} `json:"data"`
}

type SubmitRemedialActionPlanRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
