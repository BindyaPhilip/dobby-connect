package application

import (
	"context"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
	"github.com/pkg/errors"
)

type ApplicationServiceImpl interface {
	CreateApplication(ctx context.Context, user auth.User, appType, prefix string) (db.Application, pkgError.Error)
	GetAllStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatisticsResponse, pkgError.Error)
	GetAllStatusStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatusStatisticsResponse, pkgError.Error)
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func NewApplicationServiceImpl(db *internalSql.SqlDB, config *config.Config) ApplicationServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}

func (s *service) GetAllStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatisticsResponse, pkgError.Error) {
	dbStats, err := s.db.GetApplicationStatistics(ctx)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	stats := make([]ApplicationStatisticsResponse, 0)
	for _, stat := range dbStats {
		stats = append(stats, ApplicationStatisticsResponse{
			Type:  stat.Type,
			Count: stat.Count,
		})
	}
	return stats, nil
}

func (s *service) GetAllStatusStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatusStatisticsResponse, pkgError.Error) {
	dbStats, err := s.db.GetApplicationStatisticsWithStatus(ctx)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	stats := make([]ApplicationStatusStatisticsResponse, 0)
	for _, stat := range dbStats {
		stats = append(stats, ApplicationStatusStatisticsResponse{
			Type:   stat.Type,
			Status: stat.Status,
			Count:  stat.Count,
		})
	}
	return stats, nil
}

func (s *service) CreateApplication(ctx context.Context, user auth.User, appType, prefix string) (db.Application, pkgError.Error) {

	app, err := s.db.GetApplicationByUserIdStatusAndType(ctx, db.GetApplicationByUserIdStatusAndTypeParams{
		UserID: utils.NullUUID(user.ID()),
		Status: utils.ApplicationStatusDraft,
		Type:   appType,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			app, err = s.db.CreateApplication(ctx, db.CreateApplicationParams{
				Prefix: prefix,
				Type:   appType,
				Status: utils.ApplicationStatusDraft,
				UserID: utils.NullUUID(user.ID()),
			})
			if err != nil {
				return db.Application{}, pkgError.SQLError[any](err, nil)
			}
		}
	}
	return app, nil
}
