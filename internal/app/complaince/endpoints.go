package registration

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ComplainceServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/complaince").Subrouter()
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

	// NEW: Get individual details by tracking number
	//_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetComplainces)))
	//_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserComplainces)))
	return group
}
