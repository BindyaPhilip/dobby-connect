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
	_transport.Post(group, "/individual-details", httpEncoders.EndpointHandler(svc.SaveIndividualOrganizationDetails))
	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.Registrations))
	_transport.Post(group, "/dpo-details", httpEncoders.EndpointHandler(svc.SaveDpoDetails))
	_transport.Post(group, "/data-categories", httpEncoders.EndpointHandler(svc.SaveDataCategories))
	_transport.Post(group, "/children-data", httpEncoders.EndpointHandler(svc.SaveChildrenDataCollection))
	_transport.Post(group, "/data-collection-purpose", httpEncoders.EndpointHandler(svc.SaveDataCollectionPurpose))
	_transport.Post(group, "/data-disclosure", httpEncoders.EndpointHandler(svc.SaveDataDisclosure))
	_transport.Post(group, "/security-measures", httpEncoders.EndpointHandler(svc.SaveSecurityMeasures))
	_transport.GetWithQuery(group, "/data-collection-purpose", httpEncoders.EndpointHandler(svc.DataCollectionPurpose))
	return group
}
