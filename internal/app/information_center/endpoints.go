package configurations

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ServiceImp, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/information_center").Subrouter()
	_transport.GetWithQuery(group, "/classifications", httpEncoders.EndpointHandler(svc.Classifications))
	_transport.GetWithQuery(group, "/regulators", httpEncoders.EndpointHandler(svc.Regulators))
	_transport.GetWithQuery(group, "/nature-of-business", httpEncoders.EndpointHandler(svc.NatureOfBusiness))
	_transport.GetWithQuery(group, "/dpo-titles", httpEncoders.EndpointHandler(svc.DpoTitles))
	_transport.GetWithQuery(group, "/professional-qualifications", httpEncoders.EndpointHandler(svc.ProfessionalQualifications))
	_transport.GetWithQuery(group, "/professional-certifications", httpEncoders.EndpointHandler(svc.ProfessionalCertifications))
	_transport.GetWithQuery(group, "/professional-membership", httpEncoders.EndpointHandler(svc.ProfessionalMemberships))
	_transport.GetWithQuery(group, "/data-to-be-collected", httpEncoders.EndpointHandler(svc.DataCollections))
	_transport.GetWithQuery(group, "/data-disclosure-bodies", httpEncoders.EndpointHandler(svc.DataDisclosurePersonBodies))
	_transport.GetWithQuery(group, "/data-disclosure-purposes", httpEncoders.EndpointHandler(svc.DataDisclosurePurposes))
	_transport.GetWithQuery(group, "/laws-for-data-collection", httpEncoders.EndpointHandler(svc.LawsForDataCollection))

	return group

}
