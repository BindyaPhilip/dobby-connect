package application

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ApplicationServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/applications").Subrouter()
	
	return group
}
