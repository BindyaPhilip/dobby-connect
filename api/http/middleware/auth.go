package middleware

import (
	"github.com/go-kit/kit/endpoint"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
)

type WithAuthorization func(next endpoint.Endpoint) endpoint.Endpoint

func Authorize(client auth.SessionVerifier, next endpoint.Endpoint) endpoint.Endpoint {
	return auth.Authorize(client, next)
}
