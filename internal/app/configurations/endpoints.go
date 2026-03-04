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
	_transport.GetWithQuery(group, "/classification-regulators", httpEncoders.EndpointHandler(svc.ClassificationsRegulators))
	_transport.GetWithQuery(group, "/nature-of-business", httpEncoders.EndpointHandler(svc.NatureOfBusiness))
	_transport.GetWithQuery(group, "/dpo-titles", httpEncoders.EndpointHandler(svc.DpoTitles))
	_transport.GetWithQuery(group, "/education-qualifications", httpEncoders.EndpointHandler(svc.EducationQualifications))
	_transport.GetWithQuery(group, "/professional-certifications", httpEncoders.EndpointHandler(svc.ProfessionalCertifications))
	_transport.GetWithQuery(group, "/professional-membership", httpEncoders.EndpointHandler(svc.ProfessionalMemberships))
	_transport.GetWithQuery(group, "/data-to-be-collected", httpEncoders.EndpointHandler[DataCollectionFilter, []DataToBeCollectedResponse](svc.DataCollections))
	_transport.GetWithQuery(group, "/data-disclosure-bodies", httpEncoders.EndpointHandler(svc.DataDisclosureBodies))
	_transport.GetWithQuery(group, "/data-disclosure-purposes", httpEncoders.EndpointHandler(svc.DataDisclosurePurposes))
	_transport.GetWithQuery(group, "/data-disclosure-body-purposes", httpEncoders.EndpointHandler(svc.DataDisclosureBodyPurposes))
	_transport.GetWithQuery(group, "/laws-for-data-collection", httpEncoders.EndpointHandler(svc.LawsForDataCollection))
	_transport.GetWithQuery(group, "/breach-types", httpEncoders.EndpointHandler(svc.BreachTypes))
	_transport.GetWithQuery(group, "/dpia-risks", httpEncoders.EndpointHandler(svc.DpiaRisks))
	_transport.GetWithQuery(group, "/adequacy-assessment-sections", httpEncoders.EndpointHandler(svc.AdequacyAssessmentSections))
	_transport.GetWithQuery(group, "/complaint-types", httpEncoders.EndpointHandler(svc.ComplaintTypes))
	_transport.GetWithQuery(group, "/tax-heads", httpEncoders.EndpointHandler(svc.GetTaxHeads))
	_transport.GetWithQuery(group, "/application-tax-heads", httpEncoders.EndpointHandler(svc.GetApplicationTaxHeads))
	_transport.GetWithQuery(group, "/service-costs", httpEncoders.EndpointHandler(svc.GetServiceCosts))
	_transport.GetWithQuery(group, "/billable-services", httpEncoders.EndpointHandler[BillableServiceFilter, []BillableServiceResponse](svc.GetBillableServices))
	_transport.GetWithQuery(group, "/nature-of-complaints", httpEncoders.EndpointHandler(svc.NatureOfComplaints))
	_transport.GetWithQuery(group, "/settings", httpEncoders.EndpointHandler(svc.GetSettings))
	_transport.GetWithQuery(group, "/stamp", httpEncoders.EndpointHandler(svc.GetStamp))

	_transport.Post(group, "/classifications", httpEncoders.EndpointHandler(svc.AddClassifications))
	_transport.Post(group, "/regulators", httpEncoders.EndpointHandler(svc.AddRegulators))
	_transport.Post(group, "/classification-regulators", httpEncoders.EndpointHandler(svc.AddClassificationRegulator))
	_transport.Post(group, "/nature-of-business", httpEncoders.EndpointHandler(svc.AddNatureOfBusiness))
	_transport.Post(group, "/dpo-titles", httpEncoders.EndpointHandler(svc.AddDpoTitles))
	_transport.Post(group, "/education-qualifications", httpEncoders.EndpointHandler(svc.AddEducationQualifications))
	_transport.Post(group, "/professional-certifications", httpEncoders.EndpointHandler(svc.AddProfessionalCertifications))
	_transport.Post(group, "/professional-membership", httpEncoders.EndpointHandler(svc.AddProfessionalMemberships))
	_transport.Post(group, "/data-to-be-collected", httpEncoders.EndpointHandler(svc.AddDataCollections))
	_transport.Post(group, "/data-disclosure-bodies", httpEncoders.EndpointHandler(svc.AddDisclosureBody))
	_transport.Post(group, "/data-disclosure-purposes", httpEncoders.EndpointHandler(svc.AddDisclosurePurpose))
	_transport.Post(group, "/data-disclosure-body-purposes", httpEncoders.EndpointHandler(svc.AddDisclosureBodyPurpose))
	_transport.Post(group, "/laws-for-data-collection", httpEncoders.EndpointHandler(svc.AddLawsForDataCollection))
	_transport.Post(group, "/tax-heads", httpEncoders.EndpointHandler(svc.AddTaxHead))
	_transport.Post(group, "/application-tax-heads", httpEncoders.EndpointHandler(svc.AddApplicationTaxHead))
	_transport.Post(group, "/breach-types", httpEncoders.EndpointHandler(svc.AddBreachType))
	_transport.Post(group, "/stamp", httpEncoders.EndpointHandler(svc.AddStamp))
	_transport.Post(group, "/service-costs", httpEncoders.EndpointHandler(svc.AddServiceCost))
	_transport.Post(group, "/billable-services", httpEncoders.EndpointHandler(svc.AddBillableService))
	_transport.Post(group, "/settings", httpEncoders.EndpointHandler(svc.SaveSettings))

	_transport.Delete(group, "/data-to-be-collected/{query}", httpEncoders.EndpointHandler(svc.DeleteDataToBeCollected))
	_transport.Delete(group, "/classifications/{query}", httpEncoders.EndpointHandler(svc.DeleteClassifications))
	_transport.Delete(group, "/regulators/{query}", httpEncoders.EndpointHandler(svc.DeleteRegulators))
	_transport.Delete(group, "/nature-of-business/{query}", httpEncoders.EndpointHandler(svc.DeleteNatureOfBusiness))
	_transport.Delete(group, "/dpo-titles/{query}", httpEncoders.EndpointHandler(svc.DeleteDpoTitles))
	_transport.Delete(group, "/education-qualifications/{query}", httpEncoders.EndpointHandler(svc.DeleteEducationQualifications))
	_transport.Delete(group, "/professional-certifications/{query}", httpEncoders.EndpointHandler(svc.DeleteProfessionalCertifications))
	_transport.Delete(group, "/professional-membership/{query}", httpEncoders.EndpointHandler(svc.DeleteProfessionalMemberships))
	_transport.Delete(group, "/data-disclosure-bodies/{query}", httpEncoders.EndpointHandler(svc.DeleteDataDisclosurePersonBodies))
	_transport.Delete(group, "/data-disclosure-purposes/{query}", httpEncoders.EndpointHandler(svc.DeleteDisclosurePurposes))
	_transport.Delete(group, "/laws-for-data-collection/{query}", httpEncoders.EndpointHandler(svc.DeleteLawsForDataCollection))
	_transport.Delete(group, "/breach-types/{query}", httpEncoders.EndpointHandler(svc.DeleteBreachType))
	_transport.Delete(group, "/service-costs/{query}", httpEncoders.EndpointHandler(svc.DeleteServiceCost))
	_transport.Delete(group, "/billable-services/{query}", httpEncoders.EndpointHandler(svc.DeleteBillableService))
	return group

}
