package audit

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc AuditServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/audits").Subrouter()
	_transport.Post(group, "", authorize(httpEncoders.EndpointHandler(svc.SaveAudit)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.SubmitAudit)))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetAudit)))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetAudits)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserAudits)))
	return group
}
