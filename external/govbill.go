package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpClient"
	"go.uber.org/zap"
)

type GovBill interface {
}

type govbill struct {
	logger *zap.Logger
	config *Config
}

func NewClient(logger *zap.Logger, config *Config) GovBill {
	return &govbill{
		logger: logger,
		config: config,
	}
}

type Config struct {
	BaseURL   string
	PublicKey string
}

type ValidationResponse struct {
	Code    int    `json:"code"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		InternalReference string `json:"internal_reference"`
	} `json:"data"`
}

// ValidateServicePayment validate service payment of paid transaction to GovBill
func (g *govbill) ValidateServicePayment(prn, transactionId, currency, msisdn string, amount float64) (*ValidationResponse, error) {
	bt := []byte(fmt.Sprintf(`{"account_no": "%s", "merchant_reference": "%s", "currency": "%s", "amount": %2.f, "service_code": "URA", "request_source": "API", "additional_params": {
    "customer_phone": "%s"
    }}`, prn, transactionId, currency, amount, msisdn))
	httpClient := httpClient.NewHTTPClient(g.logger, "Billio")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "application/json",
		"public-key":   g.config.PublicKey,
	})
	response, err := httpClient.SendRequest(http.MethodPost, headers, fmt.Sprintf("%s/service-payments/validate-payments", g.config.BaseURL), bytes.NewBuffer(bt))
	if err != nil {
		return nil, err
	}
	var validationResponse ValidationResponse
	if err := json.Unmarshal(response, &validationResponse); err != nil {
		return nil, err
	}
	return &validationResponse, nil
}
