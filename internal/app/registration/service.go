package registration

import (
	"context"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/notifications"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
)

type RegistrationServiceImpl interface {
	EntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, errors.Error)
	IndividualOrganizationDetails(ctx context.Context, request IndividualRegistrationRequest) (ApiResponse, errors.Error)
	Registrations(ctx context.Context, request httpRequests.PagedRequest) (ApiResponse, errors.Error)
}

type service struct {
	db       *sql.SqlDB
	config   *config.Config
	notifier notifications.NotificationServiceImpl
}

func (s service) IndividualOrganizationDetails(ctx context.Context, request IndividualRegistrationRequest) (ApiResponse, errors.Error) {
	return ApiResponse{
		Data: request,
	}, nil
}

func (s service) Registrations(ctx context.Context, request httpRequests.PagedRequest) (ApiResponse, errors.Error) {
	return ApiResponse{
		Data: request,
	}, nil
}

func (s service) EntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, errors.Error) {
	application, err := s.createApplication(ctx, "REGISTRATION", "RG")
	if err != nil {
		return "", errors.SQLError[any](err, nil)
	}

	return application.TrackingNumber, nil
}

func (s service) createApplication(ctx context.Context, appType, prefix string) (db.Application, error) {

	app, err := s.db.CreateApplication(ctx, db.CreateApplicationParams{
		Prefix: prefix,
		Type:   appType,
		Status: "ACTIVE",
	})

	if err != nil {
		return db.Application{}, errors.SQLError[any](err, nil)
	}

	return app, nil
}

func NewRegistrationServiceImpl(db *sql.SqlDB, config *config.Config) RegistrationServiceImpl {
	return &service{
		db:       db,
		config:   config,
		notifier: notifications.NewNotificationServiceImpl(db, config),
	}
}
