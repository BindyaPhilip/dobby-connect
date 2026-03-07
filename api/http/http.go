package http

import (
	"context"
	"net/http"
	"os"

	"github.com/go-kit/kit/auth/jwt"
	transport "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/handlers"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"

	_ "github.com/govnet-pdpo/pdpo-core-api/docs" // Import generated docs
)

func NewServer(ctx context.Context, db *sql.SqlDB, logger *zap.Logger, config *config.Config) http.Handler {
	options := []transport.ServerOption{
		transport.ServerBefore(jwt.HTTPToContext(), transport.PopulateRequestContext),
	}
	_transport := httpEncoders.NewTransport(config, options...)
	router := mux.NewRouter()
	router.Use(mux.CORSMethodMiddleware(router))
	router.Use(commonMiddleware)

	// Setup Swagger - pass logger for debugging
	setupSwaggerRoutes(router, logger)

	authClient := auth.Http(nil)

	handlers.NewHandler(ctx, db, logger, config, router, _transport, authClient.Middleware)
	return router
}

func setupSwaggerRoutes(router *mux.Router, logger *zap.Logger) {
	// Check if swagger.json exists
	if _, err := os.Stat("./docs/swagger.json"); os.IsNotExist(err) {
		logger.Warn("swagger.json not found - run 'swag init' first")
	}

	// Swagger UI handler
	swaggerHandler := httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
		httpSwagger.DocExpansion("none"),
	)

	// Serve Swagger UI
	router.PathPrefix("/swagger/").Handler(swaggerHandler)

	// Serve swagger.json file directly
	router.HandleFunc("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "./docs/swagger.json")
	})

	logger.Info("Swagger routes registered")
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
