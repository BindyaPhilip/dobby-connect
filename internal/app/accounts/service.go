package accounts

import (
	"context"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/pkg/errors"
	"log"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type AccountServiceImpl interface {
	SaveAccount(ctx context.Context, request AccountRequest) (string, pkgError.Error)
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
		UserID: utils.NullUUID(utils.StringToUUID(data.Data.Profile.UserId)),
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	reg, err := s.db.CreateRegistration(ctx, db.CreateRegistrationParams{
		ApplicationID: application.ID,
		Type:          request.Type,
		Email:         request.Email,
		Phone:         request.Phone,
		Category:      utils.StringSliceToJsonB([]string{"DATA_PROCESSOR", "DATA_COLLECTOR"}),
		StreetAddress: "",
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
	return application.TrackingNumber, nil

}
