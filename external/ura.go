package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// ─────────────────────────────────────────────────────────────────────────────
// STRUCTS (unchanged)
// ─────────────────────────────────────────────────────────────────────────────

type TinRequest struct {
	Tin string `json:"tin"`
}

type PrnDetailsRequest struct {
	Prn string `json:"prn"`
}

type PrnRequest struct {
	AdditionalFees string `json:"additionalFees"`
	Amount         string `json:"amount"`
	AssessmentDate string `json:"assessmentDate"`
	BuildingName   string `json:"buildingName"`
	ContactNo      string `json:"contactNo"`
	Email          string `json:"email"`
	MobileNo       string `json:"mobileNo"`
	GrossAmount    string `json:"grossAmount"`
	NoOfForms      string `json:"noOfForms"`
	PaymentMode    string `json:"paymentMode"`
	PaymentType    string `json:"paymentType"`
	ReferenceNo    string `json:"referenceNo"`
	SRCSystem      string `json:"srcSystem"`
	TIN            string `json:"tin"`
	TaxHead        string `json:"taxHead"`
	TaxPayerName   string `json:"taxPayerName"`
	CustomerName   string `json:"customerName"`
	District       string `json:"district"`
	SubCounty      string `json:"subCounty"`
	MDAName        string `json:"mdaName"`
}

type TinResponse struct {
	TIN          string `json:"tin" xml:"TIN"`
	TaxpayerName string `json:"taxpayerName" xml:"TaxpayerName"`
	TaxpayerType string `json:"taxpayerType" xml:"TaxpayerType"`
	StatusCode   string `json:"statusCode" xml:"StatusCode"`
	StatusDesc   string `json:"statusDesc" xml:"StatusDesc"`
	ErrorCode    string `json:"errorCode" xml:"ErrorCode"`
	ErrorDesc    string `json:"errorDesc" xml:"ErrorDesc"`
}

type PrnResponse struct {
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

type URAService interface {
	GetTinDetails(ctx context.Context, tin string) (TinResponse, error)
	GetPrnDetails(ctx context.Context, prn string) (PrnResponse, error)
	GeneratePRN(ctx context.Context, req PrnRequest) (PrnResponse, error)
}

type uraService struct {
	httpClient  *http.Client
	tokenSource oauth2.TokenSource
	apiBase     string
	logger      *zap.Logger
}

type customTokenSource struct {
	ts     oauth2.TokenSource
	client *http.Client
	logger *zap.Logger
}

func (s *customTokenSource) Token() (*oauth2.Token, error) {
	tok, err := s.ts.Token()
	if err != nil {
		s.logger.Warn("failed to obtain URA access token", zap.Error(err))
		return nil, fmt.Errorf("URA token request failed: %w", err)
	}
	return tok, nil
}

func NewURAClient(cfg *config.Config, logger *zap.Logger) URAService {
	uraCfg := cfg.ExternalServices.URAConfig

	consumerKey := uraCfg.ConsumerKey
	consumerSecret := uraCfg.ConsumerSecret
	authBase := uraCfg.AuthBaseUrl
	scopesStr := uraCfg.Scopes
	apiBase := uraCfg.ApiBaseUrl

	authURL := strings.TrimRight(authBase, "/") + "/oauth2/token"
	scopes := strings.Fields(scopesStr)

	ccConfig := &clientcredentials.Config{
		ClientID:     consumerKey,
		ClientSecret: consumerSecret,
		TokenURL:     authURL,
		Scopes:       scopes,
		AuthStyle:    oauth2.AuthStyleInHeader,
	}

	transport := &http.Transport{
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		MaxConnsPerHost:       100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	tokenClient := &http.Client{
		Transport: transport.Clone(),
		Timeout:   10 * time.Second,
	}

	apiClient := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	innerTS := ccConfig.TokenSource(context.Background())
	tokenSrc := &customTokenSource{
		ts:     innerTS,
		client: tokenClient,
		logger: logger,
	}

	cachedTS := oauth2.ReuseTokenSource(nil, tokenSrc)

	return &uraService{
		httpClient:  apiClient,
		tokenSource: cachedTS,
		apiBase:     strings.TrimRight(apiBase, "/"),
		logger:      logger,
	}
}

// doJSONPost centralizes all POST + auth + JSON handling
func (c *uraService) doJSONPost(ctx context.Context, path string, reqBody any, respBody any) error {
	token, err := c.tokenSource.Token()
	if err != nil {
		return fmt.Errorf("get bearer token: %w", err)
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request body: %w", err)
	}

	urlStr := c.apiBase + path

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, urlStr, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("create http request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	c.logger.Debug("URA API request",
		zap.String("url", urlStr),
		zap.String("method", req.Method),
	)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1MB max
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.logger.Warn("URA API error",
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(body)),
		)
		return fmt.Errorf("URA API returned %d: %s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, respBody); err != nil {
		return fmt.Errorf("unmarshal response: %w - body: %s", err, string(body))
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// PUBLIC METHODS
// ─────────────────────────────────────────────────────────────────────────────

func (c *uraService) GetTinDetails(ctx context.Context, tin string) (TinResponse, error) {
	var resp TinResponse
	req := TinRequest{Tin: tin}
	err := c.doJSONPost(ctx, "/partner-service/2.0.0/mda-services/get-tin-details", req, &resp)
	return resp, err
}

func (c *uraService) GetPrnDetails(ctx context.Context, prn string) (PrnResponse, error) {
	var resp PrnResponse
	req := PrnDetailsRequest{Prn: prn}
	err := c.doJSONPost(ctx, "/partner-service/2.0.0/prn-services/get-prn-details", req, &resp)
	return resp, err
}

func (c *uraService) GeneratePRN(ctx context.Context, req PrnRequest) (PrnResponse, error) {
	var resp PrnResponse
	err := c.doJSONPost(ctx, "/partner-service/2.0.0/prn-services/generate-prn", req, &resp)
	return resp, err
}
