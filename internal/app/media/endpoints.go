package media

import (
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ServiceImp, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/media").Subrouter()

	_transport.Post(group, "/collections", authorize(httpEncoders.EndpointHandler(svc.SaveCollection)))
	_transport.Delete(group, "/collections/{query}", authorize(httpEncoders.EndpointHandler(svc.DeleteCollection)))
	_transport.GetWithQuery(group, "/collections/{query}", httpEncoders.EndpointHandler(svc.GetCollection))
	_transport.GetWithQuery(group, "/collections", httpEncoders.EndpointHandler[httpRequests.PagedRequest, httpRequests.Pagination](svc.GetCollections))
	return group
}
