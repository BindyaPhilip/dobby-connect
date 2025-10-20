package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpClient"
	"go.uber.org/zap"
)

type URSB interface {
	GetEntity(brn string) (*EntityResponse, error)
}

type ursb struct {
	logger *zap.Logger
	config *config.Config
}

func NewURSBService(config *config.Config, logger *zap.Logger) URSB {
	return &ursb{
		logger: logger,
		config: config,
	}
}

type EntityResponse struct {
	Error   string
	Message string `json:"message"`
	Data    struct {
		BusinessRegNo     string `json:"businessRegistrationNumber"`
		EntityName        string `json:"entityName"`
		Type              string `json:"type"`
		SubType           string `json:"subType"`
		IncorporationDate string `json:"incorporationDate"`
		RegistrationDate  string `json:"registrationDate"`
		RegStatus         string `json:"registrationStatus"`
	}
}

func (u *ursb) GetEntity(brn string) (*EntityResponse, error) {
	bt := []byte(fmt.Sprintf(`{"brn": "%s"}`, brn))
	httpClient := httpClient.NewHTTPClient(u.logger, "URSB")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "application/json",
		"x-api-key":    u.config.ExternalServices.URSBConfig.APIKey,
		"x-secret-key": u.config.ExternalServices.URSBConfig.APISecret,
	})
	response, err := httpClient.SendRequest(http.MethodPost, headers, u.config.ExternalServices.URSBConfig.BaseURL, bytes.NewBuffer(bt))
	if err != nil {
		return nil, err
	}
	var resp EntityResponse
	if err := json.Unmarshal(response, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
