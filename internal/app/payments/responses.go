package payments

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
