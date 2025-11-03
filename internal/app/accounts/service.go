package accounts

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/pkg/errors"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type AccountServiceImpl interface {
	SaveAccount(ctx context.Context, request AccountRequest) (string, pkgError.Error)
	GetAccount(ctx context.Context, request httpRequests.PagedRequest) (AccountResponse, pkgError.Error)
}

func NewAccountServiceImpl(db *internalSql.SqlDB, config *config.Config) AccountServiceImpl {
	if err := initBusinessAccount(db.Queries, context.TODO()); err != nil {
		log.Fatal(err)
	}
	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) GetAccount(ctx context.Context, request httpRequests.PagedRequest) (AccountResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return AccountResponse{}, pkgError.InternalError[any](fmt.Errorf("user not autenticated"), nil)
	}
	account, err := s.db.GetAccountByUserID(ctx, user.ID())
	if err != nil {
		return AccountResponse{}, pkgError.ValidationError[any](fmt.Errorf("account not found"), err)
	}
	return AccountResponse{
		ID:             account.ID,
		UserID:         account.UserID,
		TrackingNumber: account.TrackingNumber,
		ApplicationID:  account.ApplicationID,
		Type:           account.Type,
		Name:           utils.SQLNullStringToString(account.Name),
		FirstName:      utils.SQLNullStringToString(account.FirstName),
		LastName:       utils.SQLNullStringToString(account.LastName),
		IsUgandan:      account.IsUgandan,
		Email:          account.Email,
		Phone:          account.Phone,
		CreatedAt:      account.CreatedAt.Format(time.DateTime),
		UpdatedAt:      account.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) createApplication(ctx context.Context, appType, prefix string) (db.Application, error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return db.Application{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	app, err := s.db.CreateApplication(ctx, db.CreateApplicationParams{
		Prefix: prefix,
		Type:   appType,
		Status: utils.ApplicationStatusDraft,
		UserID: utils.NullUUID(user.ID()),
	})

	if err != nil {
		return db.Application{}, pkgError.SQLError[any](err, nil)
	}

	return app, nil
}

func (s service) SaveAccount(ctx context.Context, request AccountRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	newUserArgs := auth.RegisterUserRequest{
		AccountID: BUSINESS_ACCOUNT_ID,
		Username:  request.Email,
		Phone:     request.Phone,
	}

	if request.Type == db.RegistrationTypeINDIVIDUAL {
		newUserArgs.Profile = &auth.ProfileRequest{FirstName: request.FirstName, LastName: request.LastName}

	} else {
		newUserArgs.Profile = &auth.ProfileRequest{FirstName: request.Name, LastName: ""}
	}

	if newUserArgs.Profile == nil {
		return "", pkgError.SQLError[any](errors.New("Profile data not set for the registration type"), request)
	}

	data, err := auth.Http(nil).RegisterUser(ctx, newUserArgs)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	fmt.Println(data)
	fmt.Println("Now creating an application")
	application, err := s.createApplication(ctx, utils.ApplicationTypeRegistration, "RG")
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	fmt.Println("Application created")
	acc, err := s.db.CreateAccount(ctx, db.CreateAccountParams{
		ApplicationID: application.ID,
		UserID:        utils.StringToUUID(data.Data.Id),
		Type:          request.Type,
		Name:          utils.StringToNullString(request.Name),
		FirstName:     utils.StringToNullString(request.FirstName),
		LastName:      utils.StringToNullString(request.LastName),
		IsUgandan:     request.IsUgandan,
		Email:         request.Email,
		Phone:         request.Phone,
	})
	fmt.Println(acc)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	return application.TrackingNumber, nil

}
