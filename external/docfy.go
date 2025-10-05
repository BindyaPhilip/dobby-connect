package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type DocfyService interface {
	GenerateBinaryDocument(ctx context.Context, template string, trackingNo string, data interface{}) (io.ReadCloser, error)
	GenerateBase64Document(ctx context.Context, template string, trackingNo string, data interface{}) (*string, error)
}

type docfyService struct {
	baseUrl string
}

func NewDocfyService() DocfyService {

	return &docfyService{
		baseUrl: "http://docfy.pdpo.labs.govnet.ug/api/",
	}
}

func (c *docfyService) GenerateBinaryDocument(ctx context.Context, template string, trackingNo string, data interface{}) (io.ReadCloser, error) {
	url := fmt.Sprintf("%sdocuments/preview-document", c.baseUrl)

	fmt.Println(url)

	reqBody := map[string]interface{}{
		"templateName": template,
		"description":  trackingNo,
		"data":         data,
	}

	marshaledBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", url, bytes.NewReader(marshaledBody))
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			panic(err)
		}
		bodyString := string(bodyBytes)

		return nil, fmt.Errorf("failed to generate doc %v", bodyString)
	}

	return resp.Body, nil
}

func (c *docfyService) GenerateBase64Document(ctx context.Context, template string, trackingNo string, data interface{}) (*string, error) {
	url := fmt.Sprintf("%sdocuments/preview-document", c.baseUrl)

	fmt.Println(url)

	reqBody := map[string]interface{}{
		"templateName": template,
		"description":  trackingNo,
		"responseType": "base64",
		"data":         data,
	}

	marshaledBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", url, bytes.NewReader(marshaledBody))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			panic(err)
		}
		bodyString := string(bodyBytes)
		return nil, fmt.Errorf("failed to generate doc %v", bodyString)
	}

	resBody := map[string]interface{}{}
	err = json.NewDecoder(resp.Body).Decode(&resBody)
	if err != nil {
		return nil, err
	}
	if resBody["base64String"] == "" || resBody["base64String"] == nil {
		return nil, fmt.Errorf("no data in response")
	}

	document := fmt.Sprintf("%s", resBody["base64String"])

	return &document, nil
}
