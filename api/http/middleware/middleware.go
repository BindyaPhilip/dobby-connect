package middleware

import (
	"context"
	"fmt"

	"github.com/go-kit/kit/auth/jwt"
	"github.com/go-kit/kit/endpoint"
	"github.com/dobby-connect/dobby-connect/config"
	"github.com/dobby-connect/dobby-connect/pkg/errors"
)

type Middleware func(next endpoint.Endpoint) endpoint.Endpoint

type AuthRequest struct {
}

func AuthMiddleware(config *config.Config) Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			token := ctx.Value(jwt.JWTContextKey)
			if token == nil {
				return errors.AuthError[AuthRequest](fmt.Errorf("bad authentication"), ""), nil
			}
			response, err = next(ctx, request)
			return
		}
	}
}
