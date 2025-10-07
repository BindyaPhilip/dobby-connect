package payments

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc PaymentServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/payments").Subrouter()
	_transport.Post(group, "/make", httpEncoders.EndpointHandler(svc.MakePayment))
	_transport.Post(group, "/prn/generate", httpEncoders.EndpointHandler(svc.GeneratePaymentPRN))
	_transport.GetWithQuery(group, "/status/{query}", httpEncoders.EndpointHandler(svc.GetPaymentByTransactionID))
	_transport.GetWithQuery(group, "/prn/check/{query}", httpEncoders.EndpointHandler(svc.GetPaymentPRNStatus))
	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.ListPayments))
	_transport.GetWithQuery(group, "/application/{query}", httpEncoders.EndpointHandler(svc.GetPaymentByApplicationId))
	return group
}
