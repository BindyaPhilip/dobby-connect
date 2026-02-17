package certification

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc CertificationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/certification").Subrouter()
	_transport.Post(group, "", authorize(httpEncoders.EndpointHandler(svc.SaveCertification)))
	_transport.Post(group, "/anonymous", httpEncoders.EndpointHandler(svc.SaveCertificationAnonymous))
	_transport.Post(group, "/submit", httpEncoders.EndpointHandler(svc.SubmitCertification))

	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.GetCertification))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetCertifications)))
	_transport.GetWithQuery(group, "/fees", httpEncoders.EndpointHandler(svc.GetCertificationFees))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserCertifications)))
	return group
}
