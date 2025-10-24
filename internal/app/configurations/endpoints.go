package configurations

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ServiceImp, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/configurations").Subrouter()
	_transport.GetWithQuery(group, "/classifications", httpEncoders.EndpointHandler(svc.Classifications))
	_transport.GetWithQuery(group, "/regulators", httpEncoders.EndpointHandler(svc.Regulators))
	_transport.GetWithQuery(group, "/nature-of-business", httpEncoders.EndpointHandler(svc.NatureOfBusiness))
	_transport.GetWithQuery(group, "/dpo-titles", httpEncoders.EndpointHandler(svc.DpoTitles))
	_transport.GetWithQuery(group, "/professional-qualifications", httpEncoders.EndpointHandler(svc.ProfessionalQualifications))
	_transport.GetWithQuery(group, "/professional-certifications", httpEncoders.EndpointHandler(svc.ProfessionalCertifications))
	_transport.GetWithQuery(group, "/professional-membership", httpEncoders.EndpointHandler(svc.ProfessionalMemberships))

	_transport.GetWithQuery(group, "/data-to-be-collected", httpEncoders.EndpointHandler[DataCollectionFilter, []DataToBeCollectedResponse](svc.DataCollections))
	_transport.GetWithQuery(group, "/data-disclosure-bodies", httpEncoders.EndpointHandler(svc.DataDisclosurePersonBodies))
	_transport.GetWithQuery(group, "/data-disclosure-purposes", httpEncoders.EndpointHandler(svc.DataDisclosurePurposes))
	_transport.GetWithQuery(group, "/laws-for-data-collection", httpEncoders.EndpointHandler(svc.LawsForDataCollection))

	_transport.Post(group, "/classifications", httpEncoders.EndpointHandler(svc.AddClassifications))
	_transport.Post(group, "/regulators", httpEncoders.EndpointHandler(svc.AddRegulators))
	_transport.Post(group, "/nature-of-business", httpEncoders.EndpointHandler(svc.AddNatureOfBusiness))
	_transport.Post(group, "/dpo-titles", httpEncoders.EndpointHandler(svc.AddDpoTitles))
	_transport.Post(group, "/professional-qualifications", httpEncoders.EndpointHandler(svc.AddProfessionalQualifications))
	_transport.Post(group, "/professional-certifications", httpEncoders.EndpointHandler(svc.AddProfessionalCertifications))
	_transport.Post(group, "/professional-membership", httpEncoders.EndpointHandler(svc.AddProfessionalMemberships))
	_transport.Post(group, "/data-to-be-collected", httpEncoders.EndpointHandler(svc.AddDataCollections))
	_transport.Post(group, "/data-disclosure-bodies", httpEncoders.EndpointHandler(svc.AddDataDisclosurePersonBodies))
	_transport.Post(group, "/data-disclosure-purposes", httpEncoders.EndpointHandler(svc.AddDataDisclosurePurposes))
	_transport.Post(group, "/laws-for-data-collection", httpEncoders.EndpointHandler(svc.AddLawsForDataCollection))

	_transport.Delete(group, "/data-to-be-collected/{query}", httpEncoders.EndpointHandler(svc.DeleteDataToBeCollected))
	return group

}
