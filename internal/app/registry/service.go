package registry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"go.uber.org/zap"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type RegistryServiceImpl interface {
	GetRegistry(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetLicenses(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetEntityLicenseByID(ctx context.Context, request httpRequests.PagedRequest) (LicenseResponse, pkgError.Error)
	GetEntityCurrentLicense(ctx context.Context, request httpRequests.PagedRequest) (LicenseResponse, pkgError.Error)
	RenewLicense(ctx context.Context, request RenewLicenseRequest) (RenewLicenseResponse, pkgError.Error)
	GetUserRegistry(ctx context.Context, request httpRequests.PagedRequest) (RegistryResponse, pkgError.Error)
	GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) (utils.ChangesMade, pkgError.Error)
	LicenseChangeOfParticulars(ctx context.Context, request RenewLicenseRequest) (RenewLicenseResponse, pkgError.Error)
}

func NewRegistryServiceImpl(db *internalSql.SqlDB, config *config.Config, logger *zap.Logger,
	applicationService application.ApplicationServiceImpl) RegistryServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		logger:             logger,
		applicationService: applicationService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	applicationService application.ApplicationServiceImpl
	config             *config.Config
	logger             *zap.Logger
}

func (s service) LicenseChangeOfParticulars(ctx context.Context, request RenewLicenseRequest) (RenewLicenseResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return RenewLicenseResponse{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	licenseID := utils.StringToUUID(request.LicenseID)

	license, err := s.db.GetLicenseByID(ctx, licenseID)
	if err != nil {
		return RenewLicenseResponse{}, pkgError.NotFoundError[any](err, request)
	}

	app, err := s.applicationService.CreateApplication(ctx, user, utils.ApplicationTypeChangeOfParticulars, "COP")
	if err != nil {
		return RenewLicenseResponse{}, pkgError.InternalError[any](fmt.Errorf("application creation error: %w", err), nil)
	}
	return RenewLicenseResponse{
		TrackingNumber:    app.TrackingNumber,
		OldTrackingNumber: license.Trackingnumber,
	}, nil
}

func (s service) GetRegistry(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	pagination := httpRequests.Pagination{}

	limit := request.Limit
	page := request.Page
	if page < 1 {
		return pagination, pkgError.ValidationError[any](errors.New("Page should be 1 and above "), request)
	}

	if limit < 1 {
		return pagination, pkgError.ValidationError[any](errors.New("Limit should be 1 and above "), request)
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

	count, err := s.db.ListRegistryCount(ctx, db.ListRegistryCountParams{
		Column1: request.Search,
		Column2: request.Status,
		Column3: startDate,
		Column4: endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRegistry(ctx, db.ListRegistryParams{
		Column1: request.Search,
		Column2: request.Status,
		Column3: startDate,
		Column4: endDate,
		Column5: limit,
		Column6: (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]RegistryResponse, 0)

	for _, item := range data {

		categories, err := utils.JSONBToStringSlice(item.Category)
		if err != nil {
			return pagination, pkgError.ValidationError[any](err, nil)
		}

		res = append(res, RegistryResponse{
			ID:                 item.ID,
			UserID:             item.UserID.UUID,
			RegistrationNumber: item.RegistrationNumber,
			LicenseNumber:      item.PdpoRegistrationNumber,
			Name:               item.Name,
			Email:              item.Email,
			Phone:              item.Phone,
			ClassificationID:   item.ClassificationID,
			PrimaryRegulatorID: item.PrimaryRegulatorID.UUID,
			IsBanking:          item.IsBanking,
			VillageID:          item.VillageID,
			StreetAddress:      item.StreetAddress,
			Category:           categories,
			NatureOfBusinessID: item.NatureOfBusinessID,
			DateOfEffect:       item.DateOfEffect.Format(time.DateOnly),
			ApplicationID:      item.ApplicationID,
			Status:             string(item.Status),
			CommencementDate:   item.CommencementDate.Format(time.DateOnly),
			CreatedAt:          item.CreatedAt.Format(time.DateOnly),
			UpdatedAt:          item.UpdatedAt.Format(time.DateOnly),
			Type:               string(item.Type),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetLicenses(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	pagination := httpRequests.Pagination{}
	userID := utils.StringToUUID(request.UserId)
	limit := request.Limit
	page := request.Page
	if page < 1 {
		return pagination, pkgError.ValidationError[any](errors.New("Page should be 1 and above "), request)
	}

	if limit < 1 {
		return pagination, pkgError.ValidationError[any](errors.New("Limit should be 1 and above "), request)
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

	count, err := s.db.ListLicenseCount(ctx, db.ListLicenseCountParams{
		Search:    request.Search,
		StartDate: startDate,
		EndDate:   endDate,
		HasUserID: userID != uuid.Nil,
		UserID:    utils.NullUUID(userID),
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListLicense(ctx, db.ListLicenseParams{
		Search:    request.Search,
		StartDate: startDate,
		EndDate:   endDate,
		HasUserID: userID != uuid.Nil,
		UserID:    utils.NullUUID(userID),
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]LicenseResponse, 0)

	for _, item := range data {

		res = append(res, LicenseResponse{
			ID:                 item.ID,
			Name:               item.Name,
			RegistryID:         item.RegistryID,
			ApplicationID:      item.ApplicationID,
			UserID:             item.UserID.UUID,
			IsBanking:          item.IsBanking,
			IsActive:           item.ExpiryDate.After(time.Now()),
			IssueDate:          item.IssueDate.Format(time.DateOnly),
			ExpiryDate:         item.ExpiryDate.Format(time.DateOnly),
			CreatedAt:          item.CreatedAt.Format(time.DateTime),
			UpdatedAt:          item.UpdatedAt.Format(time.DateTime),
			LicenseNumber:      item.LicenseNumber.String,
			Filename:           item.Filename.String,
			RegistrationNumber: item.RegistrationNumber,
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetLicenseByID(ctx context.Context, request httpRequests.PagedRequest) (LicenseResponse, pkgError.Error) {
	licenseID := utils.StringToUUID(request.Query.(string))
	item, err := s.db.GetLicenseByID(ctx, licenseID)
	if err != nil {
		return LicenseResponse{}, pkgError.NotFoundError[any](err, "License for this query not found")
	}
	return LicenseResponse{
		ID:            item.ID,
		Name:          item.Name,
		RegistryID:    item.RegistryID,
		ApplicationID: item.ApplicationID,
		IsActive:      item.ExpiryDate.After(time.Now()),
		IssueDate:     item.IssueDate.Format(time.DateOnly),
		ExpiryDate:    item.ExpiryDate.Format(time.DateOnly),
		CreatedAt:     item.CreatedAt.Format(time.DateTime),
		UpdatedAt:     item.UpdatedAt.Format(time.DateTime),
		LicenseNumber: item.LicenseNumber.String,
		Filename:      item.Filename.String,
	}, nil
}

func (s service) GetEntityLicenseByID(ctx context.Context, request httpRequests.PagedRequest) (LicenseResponse, pkgError.Error) {
	licenseID := utils.StringToUUID(request.Query.(string))
	item, err := s.db.GetLicenseByID(ctx, licenseID)
	if err != nil {
		return LicenseResponse{}, pkgError.NotFoundError[any](err, "License for this query not found")
	}
	return LicenseResponse{
		ID:                 item.ID,
		Name:               item.Name,
		RegistryID:         item.RegistryID,
		ApplicationID:      item.ApplicationID,
		UserID:             item.UserID.UUID,
		IsActive:           item.ExpiryDate.After(time.Now()),
		IssueDate:          item.IssueDate.Format(time.DateOnly),
		ExpiryDate:         item.ExpiryDate.Format(time.DateOnly),
		CreatedAt:          item.CreatedAt.Format(time.DateTime),
		UpdatedAt:          item.UpdatedAt.Format(time.DateTime),
		LicenseNumber:      item.LicenseNumber.String,
		RegistrationNumber: item.RegistrationNumber,
		Filename:           item.Filename.String,
	}, nil
}

func (s service) GetEntityCurrentLicense(ctx context.Context, request httpRequests.PagedRequest) (LicenseResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return LicenseResponse{}, pkgError.AuthError[any](fmt.Errorf("user not authorized"), "Unauthorized")
	}
	item, err := s.db.GetLastLicenseByUserID(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return LicenseResponse{}, pkgError.NotFoundError[any](err, fmt.Sprintf("License for this query not found %s", user.ID().String()))
	}
	return LicenseResponse{
		ID:                 item.ID,
		Name:               item.Name,
		RegistryID:         item.RegistryID,
		ApplicationID:      item.ApplicationID,
		UserID:             item.UserID.UUID,
		IsBanking:          item.IsBanking,
		RegistrationDate:   item.RegistrationDate.Format(time.DateOnly),
		IsActive:           item.ExpiryDate.After(time.Now()),
		IssueDate:          item.IssueDate.Format(time.DateOnly),
		ExpiryDate:         item.ExpiryDate.Format(time.DateOnly),
		CreatedAt:          item.CreatedAt.Format(time.DateTime),
		UpdatedAt:          item.UpdatedAt.Format(time.DateTime),
		LicenseNumber:      item.LicenseNumber.String,
		RegistrationNumber: item.RegistrationNumber,
		Filename:           item.Filename.String,
	}, nil
}

func (s service) RenewLicense(ctx context.Context, request RenewLicenseRequest) (RenewLicenseResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return RenewLicenseResponse{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	licenseID := utils.StringToUUID(request.LicenseID)

	license, err := s.db.GetLicenseByID(ctx, licenseID)
	if err != nil {
		return RenewLicenseResponse{}, pkgError.NotFoundError[any](err, request)
	}

	//now := time.Now()
	// Check if the license was issued at least 12 months ago
	//renewalThreshold := license.IssueDate.AddDate(1, 0, 0) // 1 year after issue date
	//
	//if now.Before(renewalThreshold) {
	//	return RenewLicenseResponse{}, pkgError.ValidationError[any](
	//		fmt.Errorf("license can only be renewed 12 months after issue date"),
	//		request,
	//	)
	//}
	app, err := s.applicationService.CreateApplication(ctx, user, utils.ApplicationTypeRenewal, "RN")
	if err != nil {
		return RenewLicenseResponse{}, pkgError.InternalError[any](fmt.Errorf("application creation error: %w", err), nil)
	}
	return RenewLicenseResponse{
		TrackingNumber:    app.TrackingNumber,
		OldTrackingNumber: license.Trackingnumber,
	}, nil
}

func (s service) GetUserRegistry(ctx context.Context, request httpRequests.PagedRequest) (RegistryResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return RegistryResponse{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	item, err := s.db.GetRegistryEntityByUserId(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return RegistryResponse{}, pkgError.SQLError[any](err, request)
	}
	categories, err := utils.JSONBToStringSlice(item.Category)
	if err != nil {
		return RegistryResponse{}, pkgError.ValidationError[any](err, nil)
	}
	return RegistryResponse{
		ID:                 item.ID,
		UserID:             item.UserID.UUID,
		RegistrationNumber: item.RegistrationNumber,
		LicenseNumber:      item.PdpoRegistrationNumber,
		Name:               item.Name,
		Email:              item.Email,
		Phone:              item.Phone,
		ClassificationID:   item.ClassificationID,
		PrimaryRegulatorID: item.PrimaryRegulatorID.UUID,
		IsBanking:          item.IsBanking,
		VillageID:          item.VillageID,
		StreetAddress:      item.StreetAddress,
		Category:           categories,
		NatureOfBusinessID: item.NatureOfBusinessID,
		DateOfEffect:       item.DateOfEffect.Format(time.DateOnly),
		ApplicationID:      item.ApplicationID,
		Status:             string(item.Status),
		CommencementDate:   item.CommencementDate.Format(time.DateOnly),
		CreatedAt:          item.CreatedAt.Format(time.DateOnly),
		UpdatedAt:          item.UpdatedAt.Format(time.DateOnly),
		Type:               string(item.Type),
	}, nil
}

func (s service) GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) (utils.ChangesMade, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return utils.ChangesMade{}, pkgError.InternalError[any](fmt.Errorf("User making request not autenticated. "), nil)
	}
	registry, err := s.db.GetRegistryEntityByUserId(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return utils.ChangesMade{}, pkgError.SQLError[any](err, nil)
	}
	changes, err := s.db.GetChangesMadeByRegistryID(ctx, registry.ID)
	if err != nil {
		return utils.ChangesMade{}, pkgError.SQLError[any](err, nil)
	}
	data := make([]utils.ChangeMade, 0)
	for _, change := range changes {
		var changeMade utils.ChangeMade
		err := json.Unmarshal(change.Changes.Bytes, &changeMade)
		if err != nil {
			return utils.ChangesMade{}, nil
		}
		data = append(data, changeMade)
	}
	return utils.ChangesMade{
		Changes: data,
	}, nil
}
