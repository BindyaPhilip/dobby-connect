package registration

import (
	"context"
	"encoding/json"
	errors2 "errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/notifications"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
)

type RegistrationServiceImpl interface {
	EntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, errors.Error)
	IndividualOrganizationDetails(ctx context.Context, request IndividualRegistrationRequest) (ApiResponse, errors.Error)
	Registrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, errors.Error)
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

func (s service) Registrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, errors.Error) {

	pagination := httpRequests.Pagination{}

	limit := request.Limit
	page := request.Page
	if page < 1 {
		return pagination, errors.ValidationError[any](errors2.New("Page should be 1 and above "), request)
	}

	if limit < 1 {
		return pagination, errors.ValidationError[any](errors2.New("Limit should be 1 and above "), request)
	}

	pagination.Page = int(page)
	pagination.Limit = int(limit)

	startDate_ := request.StartDate
	endDate_ := request.EndDate

	var startDate, endDate time.Time
	if startDate_ != "" {
		startDate = utils.StringToTime(startDate_)
	}

	if endDate_ != "" {
		endDate = utils.StringToTime(endDate_)
	}

	count, err := s.db.ListRegistrationsCount(ctx, db.ListRegistrationsCountParams{
		Column1: request.Search,
		Column2: startDate,
		Column3: endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRegistrations(ctx, db.ListRegistrationsParams{
		Column1: request.Search,
		Column2: startDate,
		Column3: endDate,
		Column4: limit,
		Column5: (page - 1) * limit,
	})

	if err != nil {
		return pagination, errors.SQLError[any](err, nil)
	}

	res := make([]RegistrationResponse, 0)

	for _, item := range data {

		var r *uuid.UUID
		if item.PrimaryRegulatorID.Valid {
			r = &item.PrimaryRegulatorID.UUID
		}

		res = append(res, RegistrationResponse{
			Email:              item.Email,
			Phone:              item.Phone,
			Category:           item.Category,
			Type:               item.ApplicationType,
			CreatedAt:          item.ApplicationCreatedAt.Format(time.DateOnly),
			UpdatedAt:          item.BusinessUpdatedAt.Format(time.DateOnly),
			Status:             item.ApplicationStatus,
			StreetAddress:      item.StreetAddress,
			ClassificationId:   item.ClassificationID,
			NatureOfBusinessId: item.NatureOfBusinessID,
			PrimaryRegulatorId: r,
			VillageId:          item.VillageID,
			IsBanking:          item.IsBanking,
			TrackingNumber:     item.TrackingNumber,
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) EntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, errors.Error) {

	villageId := utils.StringToUUID(request.VillageId)
	villageId_, err := s.processVillageId(ctx, villageId)
	if err != nil {
		return "", errors.SQLError[any](err, nil)
	}

	classificationId := utils.StringToUUID(request.ClassificationId)
	natureOfBusinessId := utils.StringToUUID(request.NatureOfBusinessId)
	primaryRegulatorId := utils.StringToUUID(request.PrimaryRegulatorId)

	application, err := s.createApplication(ctx, "REGISTRATION", "RG")
	if err != nil {
		return "", errors.SQLError[any](err, nil)
	}

	_, err = s.createRegistration(ctx, db.CreateRegistrationParams{
		ApplicationID:      application.ID,
		Email:              request.Email,
		Phone:              request.Phone,
		ClassificationID:   classificationId,
		NatureOfBusinessID: natureOfBusinessId,
		VillageID:          villageId_,
		IsBanking:          request.IsBanking,
		StreetAddress:      request.StreetAddress,
		Category:           request.Category,
		PrimaryRegulatorID: uuid.NullUUID{UUID: primaryRegulatorId, Valid: len(request.PrimaryRegulatorId) > 6},
	})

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

func (s service) createRegistration(ctx context.Context, createRegistrationParams db.CreateRegistrationParams) (db.Registration, error) {
	data, err := s.db.CreateRegistration(ctx, createRegistrationParams)
	if err != nil {
		return db.Registration{}, errors.SQLError[any](err, nil)
	}

	return db.Registration{
		ApplicationID:      data.ApplicationID,
		VillageID:          data.VillageID,
		ClassificationID:   data.ClassificationID,
		NatureOfBusinessID: data.NatureOfBusinessID,
		IsBanking:          data.IsBanking,
		StreetAddress:      data.StreetAddress,
		Category:           data.Category,
		ID:                 data.ID,
		UpdatedAt:          data.UpdatedAt,
		Phone:              data.Phone,
		Email:              data.Email,
		PrimaryRegulatorID: data.PrimaryRegulatorID,
	}, nil
}

func (s service) processVillageId(ctx context.Context, villageId uuid.UUID) (uuid.UUID, error) {
	data, err := s.db.GetAdminUnitByID(ctx, villageId)
	if err != nil {
		return s.createAdminUnit(ctx, villageId)
	}

	return data.ID, nil
}

func (s service) createAdminUnit(ctx context.Context, villageId uuid.UUID) (uuid.UUID, error) {

	marshal, _ := json.Marshal(villageId)

	fmt.Println("Creating Admin Unit", villageId)

	data, err := s.db.CreateAdminUnit(ctx, db.CreateAdminUnitParams{
		ID:   villageId,
		Name: "Admin Unit " + villageId.String(),
		Type: "VILLAGE",
		Data: pgtype.JSONB{
			Status: pgtype.Present,
			Bytes:  marshal,
		},
	})

	if err != nil {
		return uuid.UUID{}, err
	}

	return data.ID, nil
}

func NewRegistrationServiceImpl(db *sql.SqlDB, config *config.Config) RegistrationServiceImpl {
	return &service{
		db:       db,
		config:   config,
		notifier: notifications.NewNotificationServiceImpl(db, config),
	}
}
