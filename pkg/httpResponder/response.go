package httpResponder

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/dobby-connect/dobby-connect/pkg/errors"
)

// Response is the standard structure for success responses.
type Response struct {
	Code      int         `json:"code"`
	Data      interface{} `json:"data"`
	Timestamp string      `json:"timestamp"`
}

// ErrorResponse defines the required interface for error types.
type ErrorResponse interface {
	error
	GetHTTPStatus() int
}

// EncodeSuccess writes a successful HTTP response with a standard format.
func EncodeSuccess(ctx context.Context, w http.ResponseWriter, data interface{}) error {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/json")
	res := Response{
		Code:      http.StatusOK,
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	return json.NewEncoder(w).Encode(res)
}

// EncodeError writes an error HTTP response using the ErrorResponse interface.
func EncodeError(ctx context.Context, w http.ResponseWriter, err errors.Error) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(err.GetHTTPStatus())
	return json.NewEncoder(w).Encode(map[string]interface{}{
		"error":     err,
		"timestamp": time.Now().Format(time.RFC3339),
		"code":      err.GetHTTPStatus(),
	})
}

// Encode dynamically chooses between success and error encoding.
func Encode(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	if errResp, ok := response.(*errors.ErrorModel); ok {
		return EncodeError(ctx, w, errResp)
	}
	return EncodeSuccess(ctx, w, response)
}

// BasicError is a sample implementation of the ErrorResponse interface.
type BasicError struct {
	Data interface{} `json:"message"`
	Code int         `json:"-"`
}

func (e BasicError) Error() interface{} {
	return e.Data
}

func (e BasicError) GetHTTPStatus() int {
	return e.Code
}

// NewError creates a new BasicError instance.
func NewError(err interface{}, code int) BasicError {
	return BasicError{Data: err, Code: code}
}
