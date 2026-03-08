package user

import (
	"context"
	"errors"
	"log"
	"time"
	"fmt"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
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
	userIdStr := request.UserId
	fmt.Println(`userIdStr := request.UserId`)
	if userIdStr == "" {
		return SignatureResponse{}, pkgError.ValidationError[any](errors.New("userId is required"), request)
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		return SignatureResponse{}, pkgError.ValidationError[any](err, request)
	}

	signature, err := s.db.FindUserSignatureByUserId(context, userId)
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return SignatureResponse{}, pkgError.ValidationError[any](errors.New("User has no active signature set up "), request)
		}

		return SignatureResponse{}, pkgError.ValidationError[any](err, request)
	}

	return SignatureResponse{
		UserId:    userIdStr,
		FileName:  signature.FileName,
		CreatedAt: signature.CreatedAt.Time.Format(time.DateTime),
	}, nil
}

func (s service) NewSignature(context context.Context, request SignatureRequest) (SignatureResponse, pkgError.Error) {

	signature, err := s.db.CreateUserSignature(context, db.CreateUserSignatureParams{
		UserID:   utils.StringToUUID(request.UserId),
		FileName: request.FileName,
	})

	if err != nil {
		return SignatureResponse{}, pkgError.ValidationError[any](err, request)
	}

	return SignatureResponse{
		UserId:    signature.UserID.String(),
		FileName:  signature.FileName,
		CreatedAt: signature.CreatedAt.Time.Format(time.DateTime),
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
