package payments

type PaymentResponse struct {
	Prn           string `json:"prn"`
	PaymentUrl    string `json:"paymentUrl"`
	TransactionId string `json:"transactionId"`
}
