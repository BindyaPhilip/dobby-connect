package payments

import "github.com/google/uuid"

type GeneratePrnResponse struct {
	Prn     string `json:"prn"`
	Message string `json:"message"`
}

type CheckPrnResponse struct {
	Prn               string `json:"prn"`
	Amount            string `json:"amountPaid"`
	PaymentBank       string `json:"paymentBank"`
	Status            string `json:"statusCode"`
	Error             string `json:"statusDesc"`
	TaxHeadCode       string `json:"taxHeadCode"`
	PaymentMode       string `json:"paymentMode"`
	MobileNumber      string `json:"mobileNumber"`
	TaxPayerName      string `json:"taxPayerName"`
	TaxPayerEmail     string `json:"taxPayerEmail"`
	ReferenceNumber   string `json:"referenceNo"`
	TaxHeadName       string `json:"taxHeadName"`
	Currency          string `json:"currency"`
	DatePaid          string `json:"datePaid"`
	PaymentExpiryDate string `json:"expiryDate"`
	SearchCode        string `json:"searchCode"`
	StationName       string `json:"stationName"`
	MDAName           string `json:"mdaName"`
	VillageName       string `json:"village"`
}

type AlreadyPaidPaymentResponse struct {
	Successful    []GeneratePrnResponse `json:"successful"`
	Failed        []GeneratePrnResponse `json:"failed"`
	PaymentUrl    string                `json:"paymentUrl"`
	TransactionId string                `json:"transactionId"`
}

type PaymentResponse struct {
	Prn           string `json:"prn"`
	PaymentUrl    string `json:"paymentUrl"`
	TransactionId string `json:"transactionId"`
}

type CancelPaymentResponse struct {
	TransactionId string `json:"transactionId"`
	Status        string `json:"status"`
	Message       string `json:"message"`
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
