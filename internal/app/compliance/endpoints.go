package compliance

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ComplainceServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/compliance").Subrouter()
	_transport.Post(group, "/init", authorize(httpEncoders.EndpointHandler(svc.SaveComplaince)))
	_transport.Post(group, "/pdpo-registration", authorize(httpEncoders.EndpointHandler(svc.SavePdpoRegistrationDetails)))
	_transport.Post(group, "/leadership-and-oversight", authorize(httpEncoders.EndpointHandler(svc.SaveLeadershipAndOversight)))
	_transport.Post(group, "/policies", authorize(httpEncoders.EndpointHandler(svc.SavePolicies)))
	_transport.Post(group, "/training-awareness", authorize(httpEncoders.EndpointHandler(svc.SaveTrainingAwareness)))
	_transport.Post(group, "/complaints", authorize(httpEncoders.EndpointHandler(svc.SaveComplaints)))
	_transport.Post(group, "/breaches", authorize(httpEncoders.EndpointHandler(svc.SaveBreaches)))
	_transport.Post(group, "/impact-assessment", authorize(httpEncoders.EndpointHandler(svc.SaveImpactAssessment)))
	_transport.Post(group, "/audits", authorize(httpEncoders.EndpointHandler(svc.SaveAudit)))
	_transport.Post(group, "/conclusion", authorize(httpEncoders.EndpointHandler(svc.SaveConclusion)))
	_transport.Post(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.SaveAttachments)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.SubmitCompliance)))
	_transport.Post(group, "/approve-compliance", authorize(httpEncoders.EndpointHandler[ApproveComplianceRequest, string](svc.LegalApproveCompliance)))
	_transport.Post(group, "/approve-technical", authorize(httpEncoders.EndpointHandler[ApproveComplianceRequest, string](svc.TechnicalApproveCompliance)))
	_transport.Post(group, "/approve-director", authorize(httpEncoders.EndpointHandler(svc.DirectorApproveCompliance)))
	_transport.Post(group, "/query-director", authorize(httpEncoders.EndpointHandler(svc.QueryDirector)))
	_transport.Post(group, "/query-compliance", authorize(httpEncoders.EndpointHandler(svc.QueryCompliance)))
	_transport.Post(group, "/query-technical", authorize(httpEncoders.EndpointHandler(svc.QueryTechnical)))

	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetCompliances)))
	_transport.GetWithQuery(group, "/user/list", authorize(httpEncoders.EndpointHandler(svc.GetUserCompliances)))
	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetComplaince)))
	_transport.GetWithQuery(group, "/pdpo-registration", authorize(httpEncoders.EndpointHandler(svc.GetPdpoRegistrationDetails)))
	_transport.GetWithQuery(group, "/leadership-and-oversight", authorize(httpEncoders.EndpointHandler(svc.GetLeadershipAndOversight)))
	_transport.GetWithQuery(group, "/policies", authorize(httpEncoders.EndpointHandler(svc.GetPolicies)))
	_transport.GetWithQuery(group, "/training-awareness", authorize(httpEncoders.EndpointHandler(svc.GetTrainingAwareness)))
	_transport.GetWithQuery(group, "/complaints", authorize(httpEncoders.EndpointHandler(svc.GetComplaints)))
	_transport.GetWithQuery(group, "/breaches", authorize(httpEncoders.EndpointHandler(svc.GetBreaches)))
	_transport.GetWithQuery(group, "/impact-assessment", authorize(httpEncoders.EndpointHandler(svc.GetImpactAssessment)))
	_transport.GetWithQuery(group, "/audits", authorize(httpEncoders.EndpointHandler(svc.GetAudit)))
	_transport.GetWithQuery(group, "/conclusion", authorize(httpEncoders.EndpointHandler(svc.GetConclusion)))
	_transport.GetWithQuery(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.GetAttachments)))
	_transport.GetWithQuery(group, "/recommendations", authorize(httpEncoders.EndpointHandler(svc.GetRecommendations)))
	return group
}
