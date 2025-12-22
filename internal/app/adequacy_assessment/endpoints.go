package adequacy_assessment

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc AdequacyAssessmentServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/adequacy-assessment").Subrouter()
	_transport.Post(group, "/requirements", authorize(httpEncoders.EndpointHandler(svc.SaveRequirements)))
	_transport.Post(group, "/due-diligence", authorize(httpEncoders.EndpointHandler(svc.SaveDueDiligence)))
	_transport.Post(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.SaveAttachments)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.Submit)))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetAdequacyAssessmentByTrackingNumber)))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetAdequacyAssessmentApplications)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserAdequacyAssessmentApplications)))
	_transport.GetWithQuery(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.GetAttachments)))
	_transport.GetWithQuery(group, "/requirements", authorize(httpEncoders.EndpointHandler(svc.GetRequirements)))
	_transport.GetWithQuery(group, "/due-diligence", authorize(httpEncoders.EndpointHandler(svc.GetDueDiligence)))
	return group
}
