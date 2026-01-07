package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type PropertyItem struct {
	Type        string `json:"type"`
	PropertyKey string `json:"propertyKey"`
	Position    string `json:"position"`
	Size        int    `json:"size"`
}
type SignDocumentRequest struct {
	FileKey       string         `json:"fileKey"`
	ResponseType  string         `json:"responseType"`
	FileName      string         `json:"fileName"`
	PropertyItems []PropertyItem `json:"propertyItems"`
}

type DocumentResponse struct {
	Data struct {
		DocumentName string `json:"documentName"`
		RefNumber    string `json:"refNumber"`
		CreatedAt    string `json:"createdAt"`
	} `json:"data"`
	Message string `json:"message"`
}

type DocfyService interface {
	GenerateBinaryDocument(ctx context.Context, template string, trackingNo string, data interface{}) (string, error)
	SignDocument(ctx context.Context, request SignDocumentRequest) (string, error)
}

type docfyService struct {
	baseUrl string
}

func NewDocfyService(baseUrl string) DocfyService {

	return &docfyService{
		baseUrl: baseUrl,
	}
}

func (c *docfyService) GenerateBinaryDocument(ctx context.Context, template string, trackingNo string, data interface{}) (string, error) {
	url := fmt.Sprintf("%s/documents/create-document", c.baseUrl)

	reqBody := map[string]interface{}{
		"templateName": template,
		"description":  trackingNo,
		"data":         data,
	}
	fmt.Println(reqBody)
	marshaledBody, err := json.Marshal(reqBody)
	fmt.Println(string(marshaledBody))
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(marshaledBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("failed to read error response: %v", err)
		}
		return "", fmt.Errorf("failed to generate document (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse the successful response
	var response DocumentResponse

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to parse response: %v", err)
	}

	return response.Data.DocumentName, nil
}

func (c *docfyService) SignDocument(ctx context.Context, request SignDocumentRequest) (string, error) {
	url := fmt.Sprintf("%s/sign", c.baseUrl)

	marshaledBody, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(marshaledBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("failed to read error response: %v", err)
		}
		return "", fmt.Errorf("failed to generate document (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	type SuccessResponse struct {
		Data    string `json:"data"`
		Message string `json:"message"`
	}

	// Parse the successful response
	var response SuccessResponse

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to parse response: %v", err)
	}

	return response.Data, nil
}
