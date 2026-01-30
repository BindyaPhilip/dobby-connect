package investigations

type ReportRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Comment        string `json:"comment"`
	ReportFilename string `json:"reportFilename"`
}
