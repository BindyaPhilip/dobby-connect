package remedial_action

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc RemedialActionPlanServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/remedial-action-plans").Subrouter()
	_transport.Post(group, "/compliance", authorize(httpEncoders.EndpointHandler(svc.SaveComplianceRemedialActionPlan)))
	_transport.Post(group, "/dpia", authorize(httpEncoders.EndpointHandler(svc.SaveDpiaRemedialActionPlan)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.SubmitRemedialActionPlan)))
	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetRemedialActionPlan)))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetRemedialActionPlans)))
	_transport.GetWithQuery(group, "/dpia/list", authorize(httpEncoders.EndpointHandler(svc.GetDpiaRemedialActionPlans)))
	_transport.GetWithQuery(group, "/dpia/user", authorize(httpEncoders.EndpointHandler(svc.GetUserDpiaRemedialActionPlans)))
	_transport.GetWithQuery(group, "/compliance/list", authorize(httpEncoders.EndpointHandler(svc.GetComplianceRemedialActionPlans)))
	_transport.GetWithQuery(group, "/compliance/user", authorize(httpEncoders.EndpointHandler(svc.GetUserComplianceRemedialActionPlans)))
	return group
}
