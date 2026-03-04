package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	sqlDb "database/sql"

	htp "github.com/govnet-pdpo/pdpo-core-api/api/http"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/logger"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
)

// @title			PDPO API
// @version		1.0
// @description	API For PDPO
// @termsOfService	http://swagger.io/terms/
func main() {
	

	// read the config yaml
	cfg, err := config.LoadFile("config.yaml")
	log.Printf("using dsn: %s", cfg.Storage.DSN)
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

	err = runMigration(cfg.Storage.DSN)
	if err != nil {
		log.Printf("Failed to run migration")
		//log.Fatal(err, "error running migrations: "+err.Error())
	}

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

func runMigration(dsn string) error {
	db_, err := sqlDb.Open("postgres", dsn)
	if err != nil {
		return errors.New("error occurred while connecting to the database " + err.Error())
	}
	defer func(db *sqlDb.DB) {
		err := db.Close()
		if err != nil {
			fmt.Println("error closing database connection: " + err.Error())
			return
		}
	}(db_)

	if err := goose.Up(db_, "./internal/store/sql/migrations"); err != nil {
		return errors.New("error occurred during migration: " + err.Error())
	}

	return nil
}
