package httpClient

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type HTTP struct {
	log     *zap.Logger
	service string
}

type SSLConfig struct {
	SkipSSLVerify bool
}

func NewHTTPClient(logger *zap.Logger, service string) *HTTP {
	return &HTTP{
		log:     logger,
		service: service,
	}
}

func (h *HTTP) SendRequest(method string, headers []map[string]string, url string, body *bytes.Buffer) ([]byte, error) {
	start := time.Now()
	var req *http.Request
	var err error
	if body != nil {
		req, err = http.NewRequest(method, url, body)
	} else {
		req, err = http.NewRequest(method, url, nil)
	}
	if err != nil {
		h.log.Error(fmt.Sprintf("%s, failed to create request", h.service), zap.String("method", method), zap.String("url", url), zap.Error(err))
		return nil, err
	}
	for _, header := range headers {
		for v, k := range header {
			req.Header.Set(v, k)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s, request failed", h.service), zap.String("method", method), zap.String("url", url), zap.Error(err), zap.Duration("duration", time.Since(start)))
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		log.Print(resp)
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			h.log.Error(fmt.Sprintf("%s, failed to read response body", h.service), zap.String("url", url), zap.Error(err))
			return nil, err
		}
		h.log.Warn(h.service,
			zap.String("warn", "non-200 response"),
			zap.String("method", method),
			zap.String("url", url),
			zap.Int("status_code", resp.StatusCode),
			zap.String("body", string(respBody)),
			zap.Duration("duration", time.Since(start)),
		)
		log.Print(string(respBody))
		return nil, fmt.Errorf("Invalid status code %d %s", resp.StatusCode, string(respBody))
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Print("error on read body", err.Error())
		h.log.Error(fmt.Sprintf("%s, failed to read response body", h.service), zap.String("url", url), zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()
	h.log.Info(h.service,
		zap.String("success", "Request successfull"),
		zap.String("method", method),
		zap.String("url", url),
		zap.String("response_body", string(respBody)),
		zap.Int("status_code", resp.StatusCode),
		zap.Duration("duration", time.Since(start)),
	)
	return respBody, nil
}
