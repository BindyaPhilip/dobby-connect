package registration

import (
	"context"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/notifications"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
)

type RegistrationServiceImpl interface {
	Register(ctx context.Context, request CreateApplicationRequest) (interface{}, errors.Error)
	Registrations(ctx context.Context) (interface{}, errors.Error)
}

type service struct {
	db       *sql.SqlDB
	config   *config.Config
	notifier notifications.NotificationServiceImpl
}

func (s service) Registrations(ctx context.Context) (interface{}, errors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) Register(ctx context.Context, request CreateApplicationRequest) (interface{}, errors.Error) {
	return nil, nil
}

func NewRegistrationServiceImpl(db *sql.SqlDB, config *config.Config) RegistrationServiceImpl {
	return &service{
		db:       db,
		config:   config,
		notifier: notifications.NewNotificationServiceImpl(db, config),
	}
}
