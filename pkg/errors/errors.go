package errors

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/pkg/errors"
)

// Error interface provides methods to attach metadata to errors
type Error interface {
	WithDescription(description string, args ...any) Error
	WithHTTPStatus(status int) Error
	GetHTTPStatus() int
	WithRequest(req any) Error
	Error() string
}

// ErrorModel represents a structured API error
type ErrorModel struct {
	Type        string      `json:"type"`        // Type of the source or struct
	Description string      `json:"description"` // Custom error description
	HTTPStatus  int         `json:"statusCode"`  // Corresponding HTTP status code
	Message     string      `json:"error"`       // Original error message
	Request     interface{} `json:"request"`     // Related request payload or metadata
}

func (e *ErrorModel) Error() string {
	return fmt.Sprintf("error processing %s with %T. %s, %s", e.Type, e.Request, e.Message, e.Description)
}

// Implement Error interface
func (e *ErrorModel) WithDescription(description string, args ...any) Error {
	e.Description = fmt.Sprintf(description, args...)
	return e
}

func (e *ErrorModel) WithHTTPStatus(status int) Error {
	e.HTTPStatus = status
	return e
}

func (e *ErrorModel) WithRequest(request any) Error {
	e.Request = request
	return e
}

func (e *ErrorModel) GetHTTPStatus() int {
	return e.HTTPStatus
}

// newErrorModel creates a standardized ErrorModel instance
func newErrorModel[T any](httpCode int, err error, description string, request interface{}) *ErrorModel {
	typeName := getTypeName[T]()
	if typeName == "interface{}" {
		typeName = "Undefined"
	}
	return &ErrorModel{
		Type:        typeName,
		HTTPStatus:  httpCode,
		Message:     err.Error(),
		Description: description,
		Request:     request,
	}
}

// IsError checks if two errors are of the same underlying type
func IsError(err1, err2 error) bool {
	return errors.Is(err1, err2)
}

// getTypeName returns the name of the generic type T without a pointer prefix
func getTypeName[T any]() string {
	return strings.TrimPrefix(fmt.Sprintf("%T", new(T)), "*")
}

// Convenience constructors for different types of API errors
func ValidationError[T any](err error, req interface{}) Error {
	return newErrorModel[T](http.StatusBadRequest, err, "Validation Error", req)
}

func InternalError[T any](err error, req interface{}) Error {
	return newErrorModel[T](http.StatusInternalServerError, err, "Internal Error", req)
}

func SQLError[T any](err error, req interface{}) Error {
	return newErrorModel[T](http.StatusInternalServerError, err, "SQL Error", req)
}

func DuplicateError[T any](err error, req interface{}) Error {
	return newErrorModel[T](http.StatusConflict, err, "Duplicate Error", req)
}

func NotFoundError[T any](err error, req interface{}) Error {
	return newErrorModel[T](http.StatusNotFound, err, "Record Not Found", req)
}

func AuthError[T any](err error, message string, args ...any) Error {
	var out error = err
	if len(message) > 0 {
		if err != nil {
			out = errors.Wrapf(err, message, args...)
		} else {
			out = errors.Errorf(message, args...)
		}
	}
	return newErrorModel[T](http.StatusUnauthorized, out, "Authentication Failed", nil)
}
