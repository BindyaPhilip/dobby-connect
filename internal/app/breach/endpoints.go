package breach

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc BreachServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/breaches").Subrouter()
	_transport.Post(group, "", authorize(httpEncoders.EndpointHandler(svc.CreateBreach)))
	_transport.Post(group, "/details", authorize(httpEncoders.EndpointHandler(svc.SaveBreachDetailsAndSubjects)))
	_transport.Post(group, "/recovery", authorize(httpEncoders.EndpointHandler(svc.SaveContainmentAndRecovery)))
	_transport.Post(group, "/consequences", authorize(httpEncoders.EndpointHandler(svc.SaveBreachConsequence)))
	_transport.Post(group, "/harm", authorize(httpEncoders.EndpointHandler(svc.SaveBreachPotentialHarms)))
	_transport.Post(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.SaveAttachments)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.Submit)))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetBreachByTrackingNumber)))
	_transport.GetWithQuery(group, "/list", authorize(httpEncoders.EndpointHandler(svc.GetBreaches)))
	_transport.GetWithQuery(group, "/under-investigation", authorize(httpEncoders.EndpointHandler(svc.ListBreachesUnderInvestigation)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserBreaches)))
	_transport.GetWithQuery(group, "/details", authorize(httpEncoders.EndpointHandler(svc.GetBreachDetailsAndSubjects)))
	_transport.GetWithQuery(group, "/recovery", authorize(httpEncoders.EndpointHandler(svc.GetContainmentAndRecovery)))
	_transport.GetWithQuery(group, "/consequences", authorize(httpEncoders.EndpointHandler(svc.GetBreachConsequences)))
	_transport.GetWithQuery(group, "/harm", authorize(httpEncoders.EndpointHandler(svc.GetBreachPotentialHarms)))
	_transport.GetWithQuery(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.GetAttachments)))
	_transport.GetWithQuery(group, "/harms", authorize(httpEncoders.EndpointHandler(svc.GetPotentialHarms)))
	_transport.GetWithQuery(group, "/consequences-type-list", authorize(httpEncoders.EndpointHandler(svc.GetBreachConsequenceTypes)))
	_transport.GetWithQuery(group, "/report", authorize(httpEncoders.EndpointHandler(svc.GetBreachReport)))

	return group
}
