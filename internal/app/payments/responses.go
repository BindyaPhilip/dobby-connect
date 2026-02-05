package payments

import "github.com/google/uuid"

type PrnPaymentResponse struct {
	Prn     string `json:"prn"`
	Message string `json:"message"`
}

type AlreadyPaidPaymentResponse struct {
	Successful    []PrnPaymentResponse `json:"successful"`
	Failed        []PrnPaymentResponse `json:"failed"`
	PaymentUrl    string               `json:"paymentUrl"`
	TransactionId string               `json:"transactionId"`
}

type PaymentResponse struct {
	Prn           string `json:"prn"`
	PaymentUrl    string `json:"paymentUrl"`
	TransactionId string `json:"transactionId"`
}

type PaymentRowResponse struct {
	Id               uuid.UUID `json:"id"`
	TrackingNumber   string    `json:"trackingNumber"`
	ApplicationId    uuid.UUID `json:"applicationId"`
	Msisdn           string    `json:"msisdn"`
	Prn              string    `json:"prn"`
	Amount           float64   `json:"amount"`
	TransactionId    string    `json:"transactionId"`
	MnoTransactionId string    `json:"mnoTransactionId"`
	Status           string    `json:"status"`
	PaymentMethod    string    `json:"paymentMethod"`
	Reason           string    `json:"reason"`
	CreatedAt        string    `json:"createdAt"`
	UpdatedAt        string    `json:"updatedAt"`
}
