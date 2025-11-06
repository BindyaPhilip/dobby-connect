package tracking

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc TrackingServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/tracking").Subrouter()

	// NEW: Get individual details by tracking number
	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetTracking)))
	return group
}
