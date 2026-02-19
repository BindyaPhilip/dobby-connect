package attachments

import (
	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
	"net/http"
)

func InitializeRoutes(router *mux.Router, svc AttachmentServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/attachments").Subrouter()
	_transport.Post(group, "", authorize(httpEncoders.EndpointHandler(svc.SaveAttachments)))
	_transport.GetWithQuery(group, "", authorize(httpEncoders.EndpointHandler(svc.GetAttachments)))
	return group
}
