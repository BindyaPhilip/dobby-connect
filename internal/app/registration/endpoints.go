package registration

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc RegistrationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/registration").Subrouter()
	_transport.Post(group, "/entity-details", httpEncoders.EndpointHandler(svc.SaveEntityOrganizationDetails))
	_transport.Post(group, "/individual-details", httpEncoders.EndpointHandler(svc.SaveIndividualDetails))
	_transport.Post(group, "/dpo-details", httpEncoders.EndpointHandler(svc.SaveDpoDetails))
	_transport.Post(group, "/data-categories", httpEncoders.EndpointHandler(svc.SaveDataCategories))
	_transport.Post(group, "/children-data", httpEncoders.EndpointHandler(svc.SaveChildrenDataCollection))
	_transport.Post(group, "/data-collection-purpose", httpEncoders.EndpointHandler(svc.SaveDataCollectionPurpose))
	_transport.Post(group, "/data-disclosure", httpEncoders.EndpointHandler(svc.SaveDataDisclosure))
	_transport.Post(group, "/security-measures", httpEncoders.EndpointHandler(svc.SaveSecurityMeasures))
	_transport.Post(group, "/attachments", httpEncoders.EndpointHandler(svc.SaveAttachments))
	_transport.Post(group, "/submit", httpEncoders.EndpointHandler(svc.SubmitApplication))
	_transport.Post(group, "/approve-legal", authorize(httpEncoders.EndpointHandler(svc.LegalApproveApplication)))
	_transport.Post(group, "/approve-technical", httpEncoders.EndpointHandler(svc.TechnicalApproveApplication))
	_transport.Post(group, "/approve-director", httpEncoders.EndpointHandler(svc.DirectorApproveApplication))

	// NEW: Get individual details by tracking number
	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.GetRegistrations))
	_transport.GetWithQuery(group, "/details", httpEncoders.EndpointHandler(svc.GetRegistrationResponse))
	_transport.GetWithQuery(group, "/entity-details", httpEncoders.EndpointHandler(svc.GetEntityDetails))
	_transport.GetWithQuery(group, "/individual-details", httpEncoders.EndpointHandler(svc.GetIndividualDetails))
	_transport.GetWithQuery(group, "/dpo-details", httpEncoders.EndpointHandler(svc.GetDPODetails))
	_transport.GetWithQuery(group, "/data-categories", httpEncoders.EndpointHandler(svc.GetDataCategories))
	_transport.GetWithQuery(group, "/children-data", httpEncoders.EndpointHandler(svc.GetChildrenData))
	_transport.GetWithQuery(group, "/data-collection-purpose", httpEncoders.EndpointHandler(svc.GetDataCollectionPurpose))
	_transport.GetWithQuery(group, "/data-disclosure", httpEncoders.EndpointHandler(svc.GetDataDisclosure))
	_transport.GetWithQuery(group, "/security-measures", httpEncoders.EndpointHandler(svc.GetSecurityMeasures))
	_transport.GetWithQuery(group, "/attachments", httpEncoders.EndpointHandler(svc.GetAttachments))
	return group
}
