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
	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.GetRegistry))
	_transport.GetWithQuery(group, "/licenses", httpEncoders.EndpointHandler(svc.GetLicenses))
	_transport.GetWithQuery(group, "/licenses/{query}", httpEncoders.EndpointHandler(svc.GetEntityLicenseByID))
	_transport.GetWithQuery(group, "/licenses/current", httpEncoders.EndpointHandler(svc.GetEntityCurrentLicense))

	return group
}
