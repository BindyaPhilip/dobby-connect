package registration

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc RegistrationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {

	group := router.PathPrefix("/registration").Subrouter()
	_transport.Post(group, "/", httpEncoders.EndpointHandler(svc.Register))
	///_transport.GetWithQuery(group, "/", httpEncoders.EndpointHandler(svc.Registrations))
	return router
}
