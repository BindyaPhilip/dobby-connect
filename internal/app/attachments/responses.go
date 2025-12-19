package attachments

type AttachmentResponse struct {
	ID       string `json:"id"`
	Key      string `json:"key"`
	FileName string `json:"fileName"`
}

type AttachmentUploadResponse struct {
	TrackingNumber string               `json:"trackingNumber"`
	Attachments    []AttachmentResponse `json:"attachments"`
}
