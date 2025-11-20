package remedial_action

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc RemedialActionPlanServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/remedial-action-plans").Subrouter()
	_transport.Post(group, "", authorize(httpEncoders.EndpointHandler(svc.SaveRemedialActionPlan)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.SubmitRemedialActionPlan)))
	_transport.Post(group, "/approve", authorize(httpEncoders.EndpointHandler(svc.ApproveRemedialActionPlan)))
	_transport.Post(group, "/query", authorize(httpEncoders.EndpointHandler(svc.QueryRemedialActionPlan)))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetRemedialActionPlan)))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetRemedialActionPlans)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserRemedialActionPlans)))
	return group
}
