package external

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/config"

	"github.com/google/uuid"
)

type (
	AdminUnitHttpResponse struct {
		Name     string                  `json:"name"`
		ID       uuid.UUID               `json:"id"`
		Type     string                  `json:"type"`
		ParentID string                  `json:"parentId"`
		Children []AdminUnitHttpResponse `json:"children"`
	}
	AdminUnitHttpSuccessResponse struct {
		Data    AdminUnitHttpResponse `json:"data"`
		Message string                `json:"message"`
	}

	AdminUnitHttpClient interface {
		GetVillageById(id uuid.UUID) (AdminUnitHttpResponse, error)
		GetAdminUnitById(id uuid.UUID, unitType string) (AdminUnitHttpResponse, error)
	}
)

type httpAdminUnitHttpClient struct {
	config config.AdminUnitClientConfig
}

func NewAdminUnitRemoteClient(config config.AdminUnitClientConfig) AdminUnitHttpClient {
	return &httpAdminUnitHttpClient{
		config: config,
	}
}

func (c httpAdminUnitHttpClient) GetVillageById(id uuid.UUID) (AdminUnitHttpResponse, error) {
	if id == uuid.Nil {
		return AdminUnitHttpResponse{}, errors.New("id is required")
	}

	url := fmt.Sprintf("%s/admin-units/%s?childrenLevels=5", c.config.BaseUrl, id)

	req, err := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearere %s", c.config.ApiKey))
	if err != nil {
		return AdminUnitHttpResponse{}, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return AdminUnitHttpResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return AdminUnitHttpResponse{}, fmt.Errorf("unexpected status code %d", resp.StatusCode)
	}

	var response AdminUnitHttpSuccessResponse

	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return AdminUnitHttpResponse{}, err
	}

	if len(response.Data.Name) == 0 {
		return AdminUnitHttpResponse{}, errors.New("unknown village")
	}

	if response.Data.Type != "VILLAGE" {
		return AdminUnitHttpResponse{}, errors.New("admin unit is not a village")
	}

	return response.Data, nil

}

func (c httpAdminUnitHttpClient) GetAdminUnitById(id uuid.UUID, unitType string) (AdminUnitHttpResponse, error) {
	if id == uuid.Nil {
		return AdminUnitHttpResponse{}, errors.New("id is required")
	}

	if unitType == "" {
		unitType = "VILLAGE"
	}

	if unitType == "VILLAGE" {
		return c.GetVillageById(id)
	}

	url := fmt.Sprintf("%s/admin-units/%s", c.config.BaseUrl, id)

	req, err := http.NewRequest("GET", url, nil)
	req.Header.Set("token", c.config.ApiKey)
	if err != nil {
		return AdminUnitHttpResponse{}, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return AdminUnitHttpResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return AdminUnitHttpResponse{}, fmt.Errorf("unexpected status code %d", resp.StatusCode)
	}

	var response AdminUnitHttpSuccessResponse

	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return AdminUnitHttpResponse{}, err
	}

	if len(response.Data.Name) == 0 {
		return AdminUnitHttpResponse{}, errors.New("unknown admin unit")
	}

	if response.Data.Type != unitType {
		return AdminUnitHttpResponse{}, fmt.Errorf("expected type %s but got %s", unitType, response.Data.Type)
	}

	return response.Data, nil
}
