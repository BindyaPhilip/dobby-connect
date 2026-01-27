package payments

import "errors"

type PaymentRequest struct {
	TrackingNumber string  `json:"trackingNumber" validate:"required"`
	Msisdn         string  `json:"msisdn"`
	Prn            string  `json:"prn"`
	TaxPayerName   string  `json:"taxPayerName"`
	Email          string  `json:"email"`
	Amount         float64 `json:"amount"`
	RedirectURL    string  `json:"redirectURL"`
	PaymentMethod  string  `json:"paymentMethod" validate:"required"`
}

func (r PaymentRequest) Validate() error {
	if r.Amount < 500 || r.Amount > 5000000 {
		return errors.New("amount must be between 500 and 5,000,000")
	}
	if r.PaymentMethod == "CARD" || r.PaymentMethod == "MOBILE_MONEY" || r.PaymentMethod == "BANK" {
		if r.TaxPayerName == "" {
			return errors.New("tax Payer name is required")
		}
		if r.Msisdn == "" {
			return errors.New("MSISDN is required")
		}
		if r.PaymentMethod == "CARD" && r.RedirectURL == "" {
			return errors.New("RedirectURL is required for CARD payments")
		}
	} else if r.PaymentMethod == "ALREADY_PAID_PRN" {
		if r.Prn == "" {
			return errors.New("PRN is required for method ALREADY_PAID_PRN")
		}
	}
	return nil
}
