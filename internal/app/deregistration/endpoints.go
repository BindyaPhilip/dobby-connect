package deregistration

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc DeRegistrationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/deregistration").Subrouter()
	_transport.Post(group, "", authorize(httpEncoders.EndpointHandler(svc.SaveDeRegistration)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.SubmitDeRegistration)))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetDeRegistration)))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetDeRegistrations)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserDeRegistrations)))
	return group
}
