package applicationqueue

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ApplicationQueueServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/application-queue").Subrouter()
	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetAllTasks)))
	_transport.GetWithQuery(group, "/next", authorize(httpEncoders.EndpointHandler[AutoAssignmentRequest, ApplicationResponse](svc.AutoAssignApplication)))
	_transport.Post(group, "/assign", authorize(httpEncoders.EndpointHandler(svc.ManualAssignApplication)))

	return group
}
