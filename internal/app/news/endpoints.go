package news

import (
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
)

func InitializeRoutes(router *mux.Router, svc ServiceImp, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) http.Handler {
	group := router.PathPrefix("/news").Subrouter()
	_transport.GetWithQuery(group, "/categories", httpEncoders.EndpointHandler(svc.GetCategories))
	_transport.Post(group, "/categories", httpEncoders.EndpointHandler(svc.SaveCategory))
	_transport.Delete(group, "/categories/{query}", httpEncoders.EndpointHandler(svc.DeleteCategory))
	_transport.Delete(group, "/articles/{query}", httpEncoders.EndpointHandler(svc.DeleteArticle))
	_transport.Post(group, "/articles", authorize(httpEncoders.EndpointHandler(svc.SaveArticle)))
	_transport.GetWithQuery(group, "/articles", authorize(httpEncoders.EndpointHandler[ArticlePagedRequest, httpRequests.Pagination](svc.GetArticles)))
	_transport.GetWithQuery(group, "/articles/public", httpEncoders.EndpointHandler[ArticlePagedRequest, httpRequests.Pagination](svc.GetPublicArticles))
	_transport.Post(group, "/articles/publication", authorize(httpEncoders.EndpointHandler(svc.SetArticlePublication)))
	return group
}
