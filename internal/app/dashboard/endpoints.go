package dashboard

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc DashboardServiceImp, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/dashboard").Subrouter()
	_transport.GetWithQuery(group, "/review-progress", httpEncoders.EndpointHandler(svc.GetReviewProgress))
	_transport.GetWithQuery(group, "/application-kpis", httpEncoders.EndpointHandler(svc.GetApplicationKpis))
	_transport.GetWithQuery(group, "/application-by-status", httpEncoders.EndpointHandler(svc.GetApplicationByStatus))
	_transport.GetWithQuery(group, "/service-trends", httpEncoders.EndpointHandler(svc.GetServiceTrends))
	_transport.GetWithQuery(group, "/queried-applications", httpEncoders.EndpointHandler(svc.GetQueriedApplicationsByType))
	_transport.GetWithQuery(group, "/certificate-stats", httpEncoders.EndpointHandler(svc.GetCertificateStats))
	_transport.GetWithQuery(group, "/revenue-totals", httpEncoders.EndpointHandler(svc.GetRevenueTotals))
	_transport.GetWithQuery(group, "/revenue-by-service", httpEncoders.EndpointHandler(svc.GetRevenueByService))
	_transport.GetWithQuery(group, "/review-progress-breakdown", httpEncoders.EndpointHandler(svc.GetReviewProgressBreakdown))
	_transport.GetWithQuery(group, "/application-age-analysis", httpEncoders.EndpointHandler(svc.GetApplicationAgeAnalysis))
	_transport.GetWithQuery(group, "/certificates-expiring-soon", httpEncoders.EndpointHandler(svc.GetCertificatesExpiringSoon))
	return group

}
