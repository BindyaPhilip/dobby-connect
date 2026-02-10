package registration

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc RegistrationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/registration").Subrouter()
	_transport.Post(group, "/entity-details", authorize(httpEncoders.EndpointHandler(svc.SaveEntityOrganizationDetails)))
	_transport.Post(group, "/individual-details", authorize(httpEncoders.EndpointHandler(svc.SaveIndividualDetails)))
	_transport.Post(group, "/dpo-details", authorize(httpEncoders.EndpointHandler(svc.SaveDpoDetails)))
	_transport.Post(group, "/data-categories", authorize(httpEncoders.EndpointHandler(svc.SaveDataCategories)))
	_transport.Post(group, "/children-data", authorize(httpEncoders.EndpointHandler(svc.SaveChildrenDataCollection)))
	_transport.Post(group, "/data-collection-purpose", authorize(httpEncoders.EndpointHandler(svc.SaveDataCollectionPurpose)))
	_transport.Post(group, "/data-disclosure", authorize(httpEncoders.EndpointHandler(svc.SaveDataDisclosure)))
	_transport.Post(group, "/security-measures", authorize(httpEncoders.EndpointHandler(svc.SaveSecurityMeasures)))
	_transport.Post(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.SaveAttachments)))
	_transport.Post(group, "/submit", authorize(httpEncoders.EndpointHandler(svc.Submit)))

	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetRegistrations)))
	_transport.GetWithQuery(group, "/renew", authorize(httpEncoders.EndpointHandler(svc.StartRenewal)))
	_transport.GetWithQuery(group, "/change-particulars", authorize(httpEncoders.EndpointHandler(svc.StartChangeOfParticulars)))
	_transport.GetWithQuery(group, "/preview", httpEncoders.EndpointHandler(svc.GetPreview))
	_transport.GetWithQuery(group, "/form3", authorize(httpEncoders.EndpointHandler(svc.GetForm3)))
	_transport.GetWithQuery(group, "/user", authorize(httpEncoders.EndpointHandler(svc.GetUserRegistrations)))
	_transport.GetWithQuery(group, "/fees", authorize(httpEncoders.EndpointHandler(svc.GetFees)))
	_transport.GetWithQuery(group, "/changes", authorize(httpEncoders.EndpointHandler(svc.GetChangesMade)))
	_transport.GetWithQuery(group, "/name-changed", authorize(httpEncoders.EndpointHandler(svc.CheckNameChanged)))

	_transport.GetWithQuery(group, "/details", authorize(httpEncoders.EndpointHandler(svc.GetRegistrationResponse)))
	_transport.GetWithQuery(group, "/entity-details", authorize(httpEncoders.EndpointHandler(svc.GetEntityDetails)))
	_transport.GetWithQuery(group, "/individual-details", authorize(httpEncoders.EndpointHandler(svc.GetIndividualDetails)))
	_transport.GetWithQuery(group, "/dpo-details", authorize(httpEncoders.EndpointHandler(svc.GetDPODetails)))
	_transport.GetWithQuery(group, "/data-categories", authorize(httpEncoders.EndpointHandler(svc.GetDataCategories)))
	_transport.GetWithQuery(group, "/children-data", authorize(httpEncoders.EndpointHandler(svc.GetChildrenData)))
	_transport.GetWithQuery(group, "/data-collection-purpose", authorize(httpEncoders.EndpointHandler(svc.GetDataCollectionPurpose)))
	_transport.GetWithQuery(group, "/data-disclosure", authorize(httpEncoders.EndpointHandler(svc.GetDataDisclosure)))
	_transport.GetWithQuery(group, "/security-measures", authorize(httpEncoders.EndpointHandler(svc.GetSecurityMeasures)))
	_transport.GetWithQuery(group, "/attachments", authorize(httpEncoders.EndpointHandler(svc.GetAttachments)))
	return group
}
