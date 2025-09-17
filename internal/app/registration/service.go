package registration

import (
	"context"
	"fmt"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/notifications"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
)

type RegistrationServiceImpl interface {
	RegisterEntity(ctx context.Context, request EntityRegistrationRequest) (ApiResponse, errors.Error)
	RegisterIndividual(ctx context.Context, request IndividualRegistrationRequest) (ApiResponse, errors.Error)
	Registrations(ctx context.Context, request httpRequests.PagedRequest) (ApiResponse, errors.Error)
}

type service struct {
	db       *sql.SqlDB
	config   *config.Config
	notifier notifications.NotificationServiceImpl
}

func (s service) RegisterIndividual(ctx context.Context, request IndividualRegistrationRequest) (ApiResponse, errors.Error) {
	return ApiResponse{
		Data: request,
	}, nil
}

func (s service) Registrations(ctx context.Context, request httpRequests.PagedRequest) (ApiResponse, errors.Error) {
	return ApiResponse{
		Data: request,
	}, nil
}

func (s service) RegisterEntity(ctx context.Context, request EntityRegistrationRequest) (ApiResponse, errors.Error) {
	fmt.Println(request.Email)
	return ApiResponse{}, nil
}

func NewRegistrationServiceImpl(db *sql.SqlDB, config *config.Config) RegistrationServiceImpl {
	return &service{
		db:       db,
		config:   config,
		notifier: notifications.NewNotificationServiceImpl(db, config),
	}
}
