package registry

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc RegistryServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/registry").Subrouter()

	// NEW: Get individual details by tracking number
	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetRegistry)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserRegistry)))
	_transport.GetWithQuery(group, "/changes", authorize(httpEncoders.EndpointHandler(svc.GetChangesMade)))
	_transport.GetWithQuery(group, "/public", httpEncoders.EndpointHandler(svc.GetRegistry))
	_transport.GetWithQuery(group, "/certificates", authorize(httpEncoders.EndpointHandler(svc.GetCertificates)))
	_transport.GetWithQuery(group, "/certificates/id/{query}", authorize(httpEncoders.EndpointHandler(svc.GetEntityCertificateByID)))
	_transport.GetWithQuery(group, "/certificates/current", authorize(httpEncoders.EndpointHandler(svc.GetEntityCurrentCertificate)))

	return group
}
