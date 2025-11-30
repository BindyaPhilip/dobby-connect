package accounts

import (
	"context"
	"fmt"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/adminunitcache"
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
		return AccountResponse{}, pkgError.SQLError[any](fmt.Errorf("account not found"), err)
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
	application, err := s.db.CreateApplication(ctx, db.CreateApplicationParams{
		Prefix: "RG",
		Type:   utils.ApplicationTypeRegistration,
		Status: utils.ApplicationStatusDraft,
		UserID: utils.NullUUID(utils.StringToUUID(data.Data.Id)),
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	classification, err := s.db.ListClassifications(ctx, db.ListClassificationsParams{
		Status: utils.StatusActive,
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	natures, err := s.db.ListNatureOfBusinesses(ctx)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	villageId := utils.StringToUUID("5570b313-3e32-4ee9-b166-1ac55b1bcab7")
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, villageId)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	reg, err := s.db.CreateRegistration(ctx, db.CreateRegistrationParams{
		ApplicationID:      application.ID,
		Type:               request.Type,
		Email:              request.Email,
		Phone:              request.Phone,
		Category:           utils.StringSliceToJsonB([]string{"DATA_PROCESSOR"}),
		ClassificationID:   classification[0].ID,
		NatureOfBusinessID: natures[0].ID,
		VillageID:          villageId,
		StreetAddress:      "",
	})

	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	if request.Type == db.RegistrationTypeINDIVIDUAL {
		_, err := s.db.CreateIndividualBasicDetails(ctx, db.CreateIndividualBasicDetailsParams{
			FirstName:      request.FirstName,
			LastName:       request.LastName,
			RegistrationID: reg.ID,
			IDType:         "",
			IDNumber:       "",
		})
		if err != nil {
			return "", nil
		}
	} else {
		_, err = s.db.UpsertEntityBasicDetail(ctx, db.UpsertEntityBasicDetailParams{
			EntityType:         "",
			RegistrationNumber: "",
			OrganisationName:   request.Name,
			RegistrationID:     reg.ID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	}

	_, err = s.db.CreateAccount(ctx, db.CreateAccountParams{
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
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	return application.TrackingNumber, nil

}
