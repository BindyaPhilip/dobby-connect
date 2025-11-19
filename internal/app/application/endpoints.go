package application

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ApplicationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/applications").Subrouter()
	_transport.GetWithQuery(group, "/statistics", authorize(httpEncoders.EndpointHandler(svc.GetAllStatistics)))
	_transport.GetWithQuery(group, "/status-statistics", authorize(httpEncoders.EndpointHandler(svc.GetAllStatusStatistics)))

	return group
}
