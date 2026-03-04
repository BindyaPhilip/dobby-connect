package billing

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc BillingServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/billing").Subrouter()
	_transport.Post(group, "/generate", authorize(httpEncoders.EndpointHandler(svc.GenerateBill)))
	_transport.Post(group, "/generate-public-bill", httpEncoders.EndpointHandler(svc.GeneratePublicBill))
	return group
}
