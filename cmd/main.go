package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	htp "github.com/govnet-pdpo/pdpo-core-api/api/http"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	// read the config yaml
	cfg, err := config.LoadFile("config.yaml")
	if err != nil {
		log.Printf("error occurred while reading config file %s", err.Error())
		os.Exit(1)
	}
	// initialize logger file
	if !cfg.Logging.Enabled {
		log.Printf("You need to enable logging")
		os.Exit(1)
	}
	newLogger, err := logger.NewLogger(cfg.Logging.File)
	if err != nil {
		log.Printf("error occurred while initializing logger %s", err.Error())
		os.Exit(1)
	}
	defer func(newLogger *zap.Logger) {
		err := newLogger.Sync()
		if err != nil {
			fmt.Printf("error occurred while syncing logger %s", err.Error())
		}
	}(newLogger)
	// connect to the db and init the repository
	ctx := context.Background()
	db, err := sql.InitSQL(ctx, cfg, newLogger)
	if err != nil {
		log.Printf("Failed to connect to the database with error %v, trying again", err.Error())
		os.Exit(1)
	}
	errorType := make(chan error)
	go func() {
		c := make(chan os.Signal)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errorType <- fmt.Errorf("%s", <-c)
	}()

	go func() {
		log.Printf("Http Server Started at %s:%s", cfg.Server.Host, cfg.Server.Port)
		newLogger.Info("Http Server Started",
			zap.String("transport", "HTTP"),
			zap.String("port", cfg.Server.Port),
			zap.String("started at", time.Now().String()))
		handler := htp.NewServer(context.Background(), db, newLogger, cfg)
		errorType <- http.ListenAndServe(fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port), handler)
	}()
	newLogger.Info("terminated",
		zap.String("time", time.Now().String()),
		zap.Error(<-errorType))
}
