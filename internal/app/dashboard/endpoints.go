package configurations

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ServiceImp, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/dashboard").Subrouter()
	_transport.GetWithQuery(group, "/kpis", httpEncoders.EndpointHandler(svc.GetKpis))
	_transport.GetWithQuery(group, "/kpis", httpEncoders.EndpointHandler(svc.GetKpis))
	return group

}
