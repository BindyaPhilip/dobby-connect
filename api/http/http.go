package http

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/go-kit/kit/auth/jwt"
	transport "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/dobby-connect/dobby-connect/api/http/handlers"
	"github.com/dobby-connect/dobby-connect/config"
	"github.com/dobby-connect/dobby-connect/pkg/httpEncoders"
	"go.uber.org/zap"
)

func NewServer(ctx context.Context, db *sql.DB, logger *zap.Logger, config *config.Config) http.Handler {
	options := []transport.ServerOption{
		transport.ServerBefore(jwt.HTTPToContext(), transport.PopulateRequestContext),
	}
	_transport := httpEncoders.NewTransport(config, options...)
	router := mux.NewRouter()
	router.Use(mux.CORSMethodMiddleware(router))
	router.Use(commonMiddleware)

	// Setup Swagger - pass logger for debugging
	setupSwaggerRoutes(router, logger)

	handlers.NewHandler(ctx, db, logger, config, router, _transport)
	return router
}


func commonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		headers := w.Header()

		headers.Set("Access-Control-Allow-Origin", "*")
		headers.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		headers.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		headers.Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
