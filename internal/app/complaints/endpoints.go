package complaints

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ComplaintsServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/complaints").Subrouter()
	_transport.Post(group, "", httpEncoders.EndpointHandler(svc.CreateComplaint))
	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.GetComplaint))
	_transport.Post(group, "/person", httpEncoders.EndpointHandler(svc.CreatePersonMakingComplaint))
	_transport.GetWithQuery(group, "/person", httpEncoders.EndpointHandler(svc.GetPersonMakingComplaint))
	_transport.Post(group, "/personal-data-affected", httpEncoders.EndpointHandler(svc.SavePersonalDataAffected))
	_transport.GetWithQuery(group, "/personal-data-affected", httpEncoders.EndpointHandler(svc.GetPersonalDataAffected))
	_transport.Post(group, "/attachments", httpEncoders.EndpointHandler(svc.SaveAttachments))
	_transport.GetWithQuery(group, "/attachments", httpEncoders.EndpointHandler(svc.GetAttachments))
	_transport.GetWithQuery(group, "/preview-letter", httpEncoders.EndpointHandler(svc.GenerateComplaintLetter))
	_transport.Post(group, "/submit", httpEncoders.EndpointHandler(svc.Submit))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.ListComplaints)))
	_transport.GetWithQuery(group, "/under-investigation", authorize(httpEncoders.EndpointHandler(svc.ListComplaintsUnderInvestigation)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.ListUserComplaints)))
	_transport.Post(group, "/escalate", httpEncoders.EndpointHandler(svc.EscalateComplaint))

	return group
}
