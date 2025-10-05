package payments

type PRNRequest struct {
	Amount  float64 `json:"amount" validate:"required"`
	Msisdn  string  `json:"msisdn" validate:"required"`
	TaxHead string  `json:"taxHead" validate:"required"`
}

type PaymentRequest struct {
	PRN            string  `json:"prn" validate:"required"`
	Amount         float64 `json:"amount" validate:"required"`
	PaymentMethod  string  `json:"paymentMethod" validate:"required"`
	Msisdn         string  `json:"msisdn" validate:"required"`
	ApplicationID  string  `json:"applicationId" validate:"required"`
	TrackingNumber string  `json:"trackingNumber" validate:"required"`
	RedirectURL    string  `json:"redirectURL"`
	TransactionID  string  `json:"transactionID"`
}
