package breach

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc BreachServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/breaches").Subrouter()
	_transport.Post(group, "", httpEncoders.EndpointHandler(svc.CreateBreach))
	_transport.Post(group, "/details", httpEncoders.EndpointHandler(svc.SaveBreachDetailsAndSubjects))
	_transport.Post(group, "/recovery", httpEncoders.EndpointHandler(svc.SaveContainmentAndRecovery))
	_transport.Post(group, "/consequences", httpEncoders.EndpointHandler(svc.SaveBreachConsequence))
	_transport.Post(group, "/harm", httpEncoders.EndpointHandler(svc.SaveBreachPotentialHarms))
	_transport.Post(group, "/attachments", httpEncoders.EndpointHandler(svc.CreateBreachAttachment))

	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.GetBreachByTrackingNumber))
	_transport.GetWithQuery(group, "/details", httpEncoders.EndpointHandler(svc.GetBreachDetailsAndSubjects))
	_transport.GetWithQuery(group, "/recovery", httpEncoders.EndpointHandler(svc.GetContainmentAndRecovery))
	_transport.GetWithQuery(group, "/consequence-scales", httpEncoders.EndpointHandler(svc.GetConsequenceScales))
	_transport.GetWithQuery(group, "/consequences", httpEncoders.EndpointHandler(svc.GetBreachConsequences))
	_transport.GetWithQuery(group, "/harm", httpEncoders.EndpointHandler(svc.GetBreachPotentialHarms))
	_transport.GetWithQuery(group, "/attachments", httpEncoders.EndpointHandler(svc.GetBreachAttachmentsByTrackingNumber))
	_transport.GetWithQuery(group, "/harm-list", httpEncoders.EndpointHandler(svc.GetPotentialHarms))
	_transport.GetWithQuery(group, "/consequences-type-list", httpEncoders.EndpointHandler(svc.GetBreachConsequenceTypes))

	return group
}
