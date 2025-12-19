package attachments

type AttachmentRequest struct {
	Key      string `json:"key"`
	FileName string `json:"fileName"`
}

type AttachmentUploadRequest struct {
	TrackingNumber string              `json:"trackingNumber"`
	Attachments    []AttachmentRequest `json:"attachments"`
}
