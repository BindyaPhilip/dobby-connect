package applicationqueue

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ApplicationQueueServiceImpl, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/application-queue").Subrouter()
	_transport.GetWithQuery(group, "", httpEncoders.EndpointHandler(svc.GetAllTasks))
	_transport.GetWithQuery(group, "/next", authorize(httpEncoders.EndpointHandler[AutoAssignmentRequest, *TaskResponse](svc.AutoAssignApplication)))
	_transport.GetWithQuery(group, "/decision", authorize(httpEncoders.EndpointHandler(svc.GetDecision)))
	_transport.GetWithQuery(group, "/adequacy-assessment-letter", authorize(httpEncoders.EndpointHandler(svc.GetAdequacyAssessmentLetter)))
	_transport.GetWithQuery(group, "/recommendations", authorize(httpEncoders.EndpointHandler(svc.GetRecommendations)))
	_transport.GetWithQuery(group, "/queries", httpEncoders.EndpointHandler(svc.GetQueryResponse))
	_transport.GetWithQuery(group, "/queries/latest", authorize(httpEncoders.EndpointHandler(svc.GetLatestQueryResponse)))
	_transport.GetWithQuery(group, "/pending-actions", authorize(httpEncoders.EndpointHandler(svc.GetPendingTasks)))
	_transport.GetWithQuery(group, "/tasks", authorize(httpEncoders.EndpointHandler(svc.GetTasks)))
	_transport.GetWithQuery(group, "/queries/chat", authorize(httpEncoders.EndpointHandler(svc.GetQueryConversation)))
	_transport.Post(group, "/assign", authorize(httpEncoders.EndpointHandler(svc.ManualAssignApplication)))
	_transport.Post(group, "/reassign", authorize(httpEncoders.EndpointHandler(svc.ReAssignApplication)))
	_transport.Post(group, "/approve", authorize(httpEncoders.EndpointHandler(svc.ApproveTask)))
	_transport.Post(group, "/query", authorize(httpEncoders.EndpointHandler(svc.QueryApplication)))
	_transport.Post(group, "/respond-query", authorize(httpEncoders.EndpointHandler(svc.RespondQuery)))
	_transport.Post(group, "/respond-query-anonymous", httpEncoders.EndpointHandler(svc.RespondQueryAnonymous))

	return group
}
