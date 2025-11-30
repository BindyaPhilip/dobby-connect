package tracking

import (
	"context"
	"encoding/json"
	"fmt"
	applicationqueue "github.com/govnet-pdpo/pdpo-core-api/internal/app/application_queue"
	"time"

	"github.com/pkg/errors"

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
	if request.TrackingNumber == "" {
		return nil, pkgError.ValidationError[any](errors.New("tracking number is required"), request)
	}

	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return nil, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Checking tracking number ('%s') error: %s", request.TrackingNumber, err.Error())), request)
	}

	statuses, err := s.db.ListApplicationStatusApplicationId(ctx, app.ID)
	if err != nil {
		return nil, pkgError.SQLError[any](errors.New(fmt.Sprintf("Listing status by application ID (%s) error: %s", app.ID.String(), err.Error())), request)
	}

	if len(statuses) == 0 {
		return nil, pkgError.ValidationError[any](errors.New("No tracking data for: "+request.TrackingNumber), request)
	}

	trackingResponses := make([]TrackingResponse, 0)
	for _, status := range statuses {
		var data applicationqueue.QueryData
		if err := json.Unmarshal(status.Data.Bytes, &data); err != nil {
			fmt.Println(fmt.Sprintf("Error '%s' unmarshalling tracking data: '%v'", err.Error(), status.Data))
		}

		trackingResponses = append(trackingResponses, TrackingResponse{
			Status:      status.Status,
			UserID:      status.UserID,
			Type:        status.Type,
			Data:        data,
			Description: utils.SQLNullStringToString(status.Description),
			CreatedAt:   status.CreatedAt.Format(time.DateTime),
			Level:       status.Level,
		})
	}
	return trackingResponses, nil
}
