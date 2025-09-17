package registration

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc RegistrationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/registration").Subrouter()
	_transport.Post(group, "/entity-details", httpEncoders.EndpointHandler(svc.EntityOrganizationDetails))
	_transport.Post(group, "/individual-details", httpEncoders.EndpointHandler(svc.IndividualOrganizationDetails))
	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.Registrations))
	return group
}
