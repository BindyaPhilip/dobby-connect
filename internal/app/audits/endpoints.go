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
	_transport.Post(group, "/executive-summary", authorize(httpEncoders.EndpointHandler(svc.SaveExecutiveSummary)))
	_transport.Post(group, "/overview", authorize(httpEncoders.EndpointHandler(svc.SaveOverview)))
	_transport.Post(group, "/review-and-scope", authorize(httpEncoders.EndpointHandler(svc.SaveReviewAndScopeOfAudit)))
	_transport.Post(group, "/oversight-and-leadership", authorize(httpEncoders.EndpointHandler(svc.SaveOversightAndLeadership)))
	_transport.Post(group, "/policies-and-procedures", authorize(httpEncoders.EndpointHandler(svc.SavePoliciesAndProcedures)))
	_transport.Post(group, "/training-and-awareness", authorize(httpEncoders.EndpointHandler(svc.SaveTrainingAndAwareness)))
	_transport.Post(group, "/individuals-rights", authorize(httpEncoders.EndpointHandler(svc.SaveIndividualsRights)))
	_transport.Post(group, "/transparency", authorize(httpEncoders.EndpointHandler(svc.SaveTransparency)))
	_transport.Post(group, "/overall-rating", authorize(httpEncoders.EndpointHandler(svc.SaveOverallRating)))
	_transport.Post(group, "/recommendations", authorize(httpEncoders.EndpointHandler(svc.SaveRecommendations)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.SubmitAudit)))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetAudit)))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetAudits)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserAudits)))
	_transport.GetWithQuery(group, "/executive-summary", authorize(httpEncoders.EndpointHandler(svc.GetExecutiveSummary)))
	_transport.GetWithQuery(group, "/overview", authorize(httpEncoders.EndpointHandler(svc.GetOverview)))
	_transport.GetWithQuery(group, "/review-and-scope", authorize(httpEncoders.EndpointHandler(svc.GetReviewAndScopeOfAudit)))
	_transport.GetWithQuery(group, "/oversight-and-leadership", authorize(httpEncoders.EndpointHandler(svc.GetOversightAndLeadership)))
	_transport.GetWithQuery(group, "/policies-and-procedures", authorize(httpEncoders.EndpointHandler(svc.GetPoliciesAndProcedures)))
	_transport.GetWithQuery(group, "/training-and-awareness", authorize(httpEncoders.EndpointHandler(svc.GetTrainingAndAwareness)))
	_transport.GetWithQuery(group, "/individuals-rights", authorize(httpEncoders.EndpointHandler(svc.GetIndividualsRights)))
	_transport.GetWithQuery(group, "/transparency", authorize(httpEncoders.EndpointHandler(svc.GetTransparency)))
	_transport.GetWithQuery(group, "/overall-rating", authorize(httpEncoders.EndpointHandler(svc.GetOverallRating)))
	_transport.GetWithQuery(group, "/recommendations", authorize(httpEncoders.EndpointHandler(svc.GetRecommendations)))
	_transport.GetWithQuery(group, "/sections", authorize(httpEncoders.EndpointHandler[AuditFilter, []AuditSectionResponse](svc.GetSections)))
	return group
}
