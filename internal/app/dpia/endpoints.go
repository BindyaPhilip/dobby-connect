package dpia

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc DpiaServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/dpia").Subrouter()
	_transport.Post(group, "/background-information", authorize(httpEncoders.EndpointHandler(svc.SaveBackGroundInformation)))
	_transport.Post(group, "/privacy-assessment", authorize(httpEncoders.EndpointHandler(svc.SavePrivacyAssessment)))
	_transport.Post(group, "/scope-of-processing", authorize(httpEncoders.EndpointHandler(svc.SaveScopeOfProcessing)))
	_transport.Post(group, "/nature-of-processing", authorize(httpEncoders.EndpointHandler(svc.SaveNatureOfProcessing)))
	_transport.Post(group, "/context-of-processing", authorize(httpEncoders.EndpointHandler(svc.SaveContextOfProcessing)))
	_transport.Post(group, "/consultation-and-rights", authorize(httpEncoders.EndpointHandler(svc.SaveConsultationAndRights)))
	_transport.Post(group, "/risk-assessment-matrix", authorize(httpEncoders.EndpointHandler(svc.SaveRiskAssessmentMatrix)))
	_transport.Post(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.SaveAttachments)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.Submit)))

	_transport.Post(group, "/background-information", authorize(httpEncoders.EndpointHandler(svc.GetBackGroundInformation)))
	_transport.Post(group, "/privacy-assessment", authorize(httpEncoders.EndpointHandler(svc.GetPrivacyAssessment)))
	_transport.Post(group, "/scope-of-processing", authorize(httpEncoders.EndpointHandler(svc.GetScopeOfProcessing)))
	_transport.Post(group, "/nature-of-processing", authorize(httpEncoders.EndpointHandler(svc.GetNatureOfProcessing)))
	_transport.Post(group, "/context-of-processing", authorize(httpEncoders.EndpointHandler(svc.GetContextOfProcessing)))
	_transport.Post(group, "/consultation-and-rights", authorize(httpEncoders.EndpointHandler(svc.GetConsultationAndRights)))
	_transport.Post(group, "/risk-assessment-matrix", authorize(httpEncoders.EndpointHandler(svc.GetRiskAssessmentMatrix)))
	_transport.GetWithQuery(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.GetAttachments)))
	return group
}
