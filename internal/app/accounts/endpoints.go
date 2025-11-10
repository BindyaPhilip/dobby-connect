package accounts

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc AccountServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/accounts").Subrouter()
	_transport.Post(group, "", httpEncoders.EndpointHandler[AccountRequest, string](svc.SaveAccount))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetAccount)))

	return group
}
