package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/dobby-connect/dobby-connect/config"
	"github.com/dobby-connect/dobby-connect/pkg/httpEncoders"
	"go.uber.org/zap"
)

type Handler struct {
	db        *sql.DB
	logger    *zap.Logger
	cfg       *config.Config
	router    *mux.Router
	transport httpEncoders.Transporter
}

func NewHandler(
	ctx context.Context,
	db *sql.DB,
	logger *zap.Logger,
	cfg *config.Config,
	router *mux.Router,
	transport httpEncoders.Transporter,
) {
	h := &Handler{
		db:        db,
		logger:    logger,
		cfg:       cfg,
		router:    router,
		transport: transport,
	}

	_ = ctx // reserved for future domain bootstrap
	h.initRoutes()
}

func (h *Handler) initRoutes() {
	// Minimal bootstrap route so the service responds while business logic is built out.
	h.router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}).Methods(http.MethodGet)
}

func (h *Handler) _initRoutines() {


}
