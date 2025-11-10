package information_centers

import (
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ServiceImp, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/information_center").Subrouter()
	_transport.GetWithQuery(group, "/categories", httpEncoders.EndpointHandler(svc.GetCategories))
	_transport.GetWithQuery(group, "/resources", authorize(httpEncoders.EndpointHandler[ResourcePagedRequest, httpRequests.Pagination](svc.GetResources)))
	_transport.GetWithQuery(group, "/resources/public", httpEncoders.EndpointHandler[ResourcePagedRequest, httpRequests.Pagination](svc.GetPublicResources))
	_transport.Post(group, "/categories", httpEncoders.EndpointHandler(svc.SaveCategory))
	_transport.Post(group, "/resources", httpEncoders.EndpointHandler(svc.SaveResource))
	return group

}
