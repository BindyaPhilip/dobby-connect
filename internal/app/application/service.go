package application

import (
	"context"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
)

type ApplicationServiceImpl interface {
	GetAllStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatisticsResponse, pkgError.Error)
	GetAllStatusStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatusStatisticsResponse, pkgError.Error)
}

func NewApplicationServiceImpl(db *internalSql.SqlDB, config *config.Config) ApplicationServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) GetAllStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatisticsResponse, pkgError.Error) {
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

func (s service) GetAllStatusStatistics(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationStatusStatisticsResponse, pkgError.Error) {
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
