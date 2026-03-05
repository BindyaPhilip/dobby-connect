package payments

import "errors"

type AlreadyPaidPrnRequest struct {
	TrackingNumber string   `json:"trackingNumber" validate:"required"`
	Prns           []string `json:"prns"`
}

type PaymentRequest struct {
	TrackingNumber string  `json:"trackingNumber" validate:"required"`
	Msisdn         string  `json:"msisdn"`
	Prn            string  `json:"prn"`
	Amount         float64 `json:"amount"`
	RedirectURL    string  `json:"redirectURL"`
	PaymentMethod  string  `json:"paymentMethod"`
}

func (r PaymentRequest) Validate() error {
	if r.Prn == "" {
		return errors.New("PRN is required")
	}
	if r.Amount < 500 || r.Amount > 5000000 {
		return errors.New("amount must be between 500 and 5,000,000")
	}
	if r.PaymentMethod == "CARD" || r.PaymentMethod == "MOBILE_MONEY" || r.PaymentMethod == "BANK" {
		if r.Msisdn == "" {
			return errors.New("MSISDN is required")
		}
		if r.PaymentMethod == "CARD" && r.RedirectURL == "" {
			return errors.New("RedirectURL is required for CARD payments")
		}
	}
	return nil
}

type CancelPaymentRequest struct {
	TransactionId string `json:"transactionId" validate:"required"`
}

type PRNRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	TaxPayerName   string `json:"taxPayerName"`
	Msisdn         string `json:"msisdn"`
	Email          string `json:"email"`
}
