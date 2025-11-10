package auth

import (
	errorz "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/kod2ulz/gostart/api"
	"github.com/pkg/errors"
)

var (
	ErrLoginInvalid        = errors.New("invalid username or password")
	ErrLoginDisabled       = errors.New("this user has been disabled")
	ErrLoginBlocked        = errors.New("this user has been blocked")
	ErrLoginNotVerified    = errors.New("this user has not been verified")
	ErrTokenValidation     = errors.New("token validation failed")
	ErrUnauthorised        = errors.New("insufficient rights")
	ErrUserNotFound        = errors.New("user not found")
	ErrStoreNotInitialized = errors.New("store not initialised")
	ErrInvalidID           = errors.New("invalid format for id")
	ErrInvalidToken        = errors.New("token is invalid or has expired")

	ErrorServiceUnauthorized = func(e error) errorz.Error {
		return extendedError(e, errorz.AuthError[User](e, "You are not authorized to use this service"))
	}
	ErrorVerificationFailed = func(e error, message string, args ...any) errorz.Error {
		return extendedError(e, errorz.AuthError[TokenRequest](e, message, args))
	}
	ErrorRealmUnavailable = func(e api.Error, message string, args ...any) errorz.Error {
		return errorz.AuthError[string](e, message, args...).WithHTTPStatus(403)
	}
)

func extendedError(old error, in errorz.Error) (out errorz.Error) {
	if erx, ok := any(old).(errorz.Error); ok {
		in.WithHTTPStatus(erx.GetHTTPStatus())
	}
	return in
}

var (
	StatusErrorCreation = "CreationError"
)

var (
	ServiceStatusUnauthorized = "InvalidCredentials"
)
