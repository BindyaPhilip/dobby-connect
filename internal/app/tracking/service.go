package tracking

import (
	"context"
	"fmt"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"go.uber.org/zap"
)

type TrackingServiceImpl interface {
	GetTracking(ctx context.Context, request httpRequests.PagedRequest) ([]TrackingResponse, pkgError.Error)
}

func NewTrackingServiceImpl(db *internalSql.SqlDB, config *config.Config, logger *zap.Logger) TrackingServiceImpl {
	return &service{
		db:     db,
		config: config,
		logger: logger,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
	logger *zap.Logger
}

func (s service) GetTracking(ctx context.Context, request httpRequests.PagedRequest) ([]TrackingResponse, pkgError.Error) {
	statuses, err := s.db.ListApplicationStatusByTrackingNumber(ctx, request.TrackingNumber)
	fmt.Println(statuses)
	fmt.Println(s.db.ListApplicationStatuses(ctx))
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	trackingResponses := make([]TrackingResponse, 0)
	for _, status := range statuses {
		trackingResponses = append(trackingResponses, TrackingResponse{
			Status:      status.Status,
			UserID:      status.UserID,
			Type:        status.Type,
			Description: utils.SQLNullStringToString(status.Description),
			CreatedAt:   status.CreatedAt.Format(time.DateTime),
			Level:       status.Level,
		})
	}
	return trackingResponses, nil
}
