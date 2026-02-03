package payments

import "errors"

type PaymentRequest struct {
	TrackingNumber string   `json:"trackingNumber" validate:"required"`
	Msisdn         string   `json:"msisdn"`
	Prns           []string `json:"prns"`
	Amount         float64  `json:"amount"`
	RedirectURL    string   `json:"redirectURL"`
	PaymentMethod  string   `json:"paymentMethod"`
}

func (r PaymentRequest) Validate() error {
	if len(r.Prns) == 0 {
		return errors.New("PRN list is empty")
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

type PRNRequest struct {
	TrackingNumber string  `json:"trackingNumber"`
	TaxPayerName   string  `json:"taxPayerName"`
	Msisdn         string  `json:"msisdn"`
	Email          string  `json:"email"`
	Amount         float64 `json:"amount"`
}
