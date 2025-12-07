package deregistration

type DeRegistrationRequest struct {
	TrackingNumber     string `json:"trackingNumber"`
	ApplicantName      string `json:"applicantName"`
	ApplicantEmail     string `json:"applicantEmail"`
	ApplicantPhone     string `json:"applicantPhone"`
	ApplicantTitle     string `json:"applicantTitle"`
	Reason             string `json:"reason"`
	DeletionPlan       string `json:"deletionPlan"`
	AdditionalComments string `json:"additionalComments"`
}

type SubmitDeRegistrationRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
