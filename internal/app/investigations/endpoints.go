package investigations

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc InvestigationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/investigations").Subrouter()
	_transport.Post(group, "/submit-report", authorize(httpEncoders.EndpointHandler(svc.SubmitDppReport)))

	return group
}
