package http

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/auth/jwt"
	transport "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/handlers"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
	"go.uber.org/zap"
)

func NewServer(ctx context.Context, db *sql.SqlDB, logger *zap.Logger, config *config.Config) http.Handler {
	options := []transport.ServerOption{
		transport.ServerBefore(jwt.HTTPToContext(), transport.PopulateRequestContext),
	}
	_transport := httpEncoders.NewTransport(config, options...)
	router := mux.NewRouter()
	router.Use(mux.CORSMethodMiddleware(router))
	router.Use(commonMiddleware)

	authClient := auth.Http(nil)

	handlers.NewHandler(db, logger, config, router, _transport, authClient.Middleware)
	return router
}

func commonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Requested-With, X-Forwarded-For")
		if r.Method == http.MethodOptions {
			return
		}
		next.ServeHTTP(w, r)
	})
}
