package user

import (
	"log"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
)

type UserServiceImpl interface {
	CreateUser(request CreateUserRequest) (string, error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) CreateUser(request CreateUserRequest) (string, error) {
	log.Printf("Creating User %s\n", request.Username)
	return "", nil
}

func NewUserServiceImpl(db *sql.SqlDB, config *config.Config) UserServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}
