package external

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpClient"
	"github.com/jackc/pgtype"
	"go.uber.org/zap"
)

type BillioService interface {
	MakeTransactionRequest(ctx context.Context, request TransactionRequuest) (*TransactionResponse, error)
	CheckTransactionStatus(ctx context.Context, requestId string) (*CheckStatusResponse, error)
	NotifyPRNTransaction(ctx context.Context, requestId, customerRef, prn string, amount float64) (*NotificationResponse, error)
}

type billioService struct {
	config *config.Config
	logger *zap.Logger
}

func NewBillioService(config *config.Config, logger *zap.Logger) BillioService {
	return &billioService{
		config: config,
		logger: logger,
	}
}

type TransactionRequuest struct {
	CustomerRef    string  `json:"customerRef"`
	PaymentRef     string  `json:"paymentRef"`
	Amount         float64 `json:"amount"`
	TransactionRef string  `json:"transactionRef"`
	PaymentType    string  `json:"paymentType"`
	RedirectURL    string  `json:"redirectURL"`
}

type TransactionResponse struct {
	TransactionRef          string         `json:"transactionRef"`
	PaymentRef              string         `json:"paymentRef"`
	CustomerRef             string         `json:"customerRef"`
	Amount                  pgtype.Numeric `json:"amount"`
	TransactionID           string         `json:"transactionId"`
	Status                  string         `json:"status"`
	ThirdPartyTransactionID sql.NullString `json:"thirdPartyTransactionId"`
	ThirdPartyStatus        string         `json:"thirdPartyStatus"`
	PaymentType             string         `json:"paymentType"`
	PaymentRefStatus        sql.NullString `json:"paymentRefStatus"`
	FailureReason           sql.NullString `json:"failureReason"`
	Message                 string         `json:"message"`
	Data                    struct {
		URL string `json:"url"`
	} `json:"data"`
}

type CheckStatusResponse struct {
	Code int `json:"code"`
	Data struct {
		Status                  string `json:"status"`
		ThirdPartyStatus        string `json:"thirdPartyStatus"`
		ThirdPartyTransactionID struct {
			String string `json:"String"`
			Valid  bool   `json:"Valid"`
		} `json:"thirdPartyTransactionId"`
		TransactionRef string `json:"transactionRef"`
		Message        string `json:"message"`
	} `json:"data"`
	Timestamp string `json:"timestamp"`
}

type NotificationResponse struct {
	Data struct {
		Status string `json:"status"`
	}
}

func (b *billioService) MakeTransactionRequest(ctx context.Context, request TransactionRequuest) (*TransactionResponse, error) {
	bt, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	httpClient := httpClient.NewHTTPClient(b.logger, "Billio")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "application/json",
	})
	response, err := httpClient.SendRequest(http.MethodPost, headers, fmt.Sprintf("%s/api/transactions", b.config.ExternalServices.BillioConfig.BaseURL), bytes.NewBuffer(bt))
	if err != nil {
		return nil, err
	}
	var transactionResp TransactionResponse
	if err := json.Unmarshal(response, &transactionResp); err != nil {
		return nil, err
	}
	return &transactionResp, nil
}

func (b *billioService) CheckTransactionStatus(ctx context.Context, requestId string) (*CheckStatusResponse, error) {
	httpClient := httpClient.NewHTTPClient(b.logger, "Billio")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "application/json",
	})
	response, err := httpClient.SendRequest(http.MethodGet, headers, fmt.Sprintf("%s/api/transactions/status/%s", b.config.ExternalServices.BillioConfig.BaseURL, requestId), nil)
	if err != nil {
		return nil, err
	}
	log.Print(string(response))
	var transactionResp CheckStatusResponse
	if err := json.Unmarshal(response, &transactionResp); err != nil {
		return nil, err
	}

	return &transactionResp, nil
}

func (b *billioService) NotifyPRNTransaction(ctx context.Context, requestId, customerRef, prn string, amount float64) (*NotificationResponse, error) {
	httpClient := httpClient.NewHTTPClient(b.logger, "Billio")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "application/json",
	})
	body := make(map[string]interface{})
	body["transactionRef"] = requestId
	body["customerRef"] = customerRef
	body["paymentRef"] = prn
	body["currency"] = "UGX"
	body["amount"] = amount
	bt, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	response, err := httpClient.SendRequest(http.MethodPost, headers, fmt.Sprintf("%s/api/transactions/prn/notify", b.config.ExternalServices.BillioConfig.BaseURL), bytes.NewBuffer(bt))
	if err != nil {
		return nil, err
	}
	var notifyResponse NotificationResponse
	if err := json.Unmarshal(response, &notifyResponse); err != nil {
		return nil, err
	}
	return &notifyResponse, nil
}
