package user

import (
	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
	"net/http"
)

func InitializeRoutes(router *mux.Router, svc UserServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/users").Subrouter()

	_transport.GetWithQuery(group, "/signature", authorize(httpEncoders.EndpointHandler(svc.GetSignature)))
	_transport.Post(group, "/signature", authorize(httpEncoders.EndpointHandler(svc.NewSignature)))

	return group
}
