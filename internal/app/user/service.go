package user

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
)

type UserServiceImpl interface {
	CreateUser(request CreateUserRequest) (string, error)
	NewSignature(context context.Context, request SignatureRequest) (SignatureResponse, pkgError.Error)
	GetSignature(context context.Context, request httpRequests.PagedRequest) (SignatureResponse, pkgError.Error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) GetSignature(context context.Context, request httpRequests.PagedRequest) (SignatureResponse, pkgError.Error) {
	userIdStr := request.Query.(string)
	if userIdStr == "" {
		return SignatureResponse{}, pkgError.ValidationError[any](errors.New("userId is required"), request)
	}

	_, err := uuid.Parse(userIdStr)
	if err != nil {
		return SignatureResponse{}, pkgError.ValidationError[any](err, request)
	}

	return SignatureResponse{
		UserId: userIdStr,
	}, nil
}

func (s service) NewSignature(context context.Context, request SignatureRequest) (SignatureResponse, pkgError.Error) {
	return SignatureResponse{
		UserId:    request.UserId,
		FileName:  request.FileName,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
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
