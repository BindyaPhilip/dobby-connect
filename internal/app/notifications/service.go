package notifications

import (
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
)

type NotificationServiceImpl interface {
	SendVerificationEmail(code string) (string, error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) SendVerificationEmail(code string) (string, error) {
	return "", nil
}

func NewNotificationServiceImpl(db *sql.SqlDB, config *config.Config) NotificationServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}
