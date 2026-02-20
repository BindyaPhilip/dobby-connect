package registry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v4"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"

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
	GetCertificates(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetEntityCertificateByID(ctx context.Context, request httpRequests.PagedRequest) (*CertificateResponse, pkgError.Error)
	GetEntityCurrentCertificate(ctx context.Context, request httpRequests.PagedRequest) (*CertificateResponse, pkgError.Error)
	GetUserRegistry(ctx context.Context, request httpRequests.PagedRequest) (*RegistryResponse, pkgError.Error)
	GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) ([]ChangeResponse, pkgError.Error)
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

	sortOrder := request.SortOrder
	if sortOrder != "desc" {
		sortOrder = "asc"
	}

	data, err := s.db.ListRegistry(ctx, db.ListRegistryParams{
		Column1:    request.Search,
		Column2:    request.Status,
		Column3:    startDate,
		Column4:    endDate,
		Column5:    limit,
		Column6:    (page - 1) * limit,
		SortColumn: request.SortColumn,
		SortOrder:  sortOrder,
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
			UserID:             item.UserID,
			RegistrationNumber: item.RegistrationNumber,
			Name:               item.Name,
			Email:              item.Email,
			Phone:              item.Phone,
			ClassificationID:   item.ClassificationID,
			PrimaryRegulatorID: item.PrimaryRegulatorID,
			IsBanking:          item.IsBanking,
			VillageID:          item.VillageID,
			StreetAddress:      item.StreetAddress,
			Category:           categories,
			NatureOfBusinessID: item.NatureOfBusinessID,
			DateOfEffect:       item.DateOfEffect.Format(time.DateOnly),
			ApplicationID:      item.ApplicationID,
			Status:             string(item.Status),
			CertificateStatus:  item.CertificateStatus,
			CommencementDate:   item.CommencementDate.Format(time.DateOnly),
			CreatedAt:          item.CreatedAt.Format(time.DateOnly),
			UpdatedAt:          item.UpdatedAt.Format(time.DateOnly),
			Type:               string(item.Type),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetCertificates(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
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

	count, err := s.db.ListCertificateCount(ctx, db.ListCertificateCountParams{
		Search:    request.Search,
		StartDate: startDate,
		EndDate:   endDate,
		HasUserID: userID != uuid.Nil,
		UserID:    userID,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListCertificate(ctx, db.ListCertificateParams{
		Search:    request.Search,
		StartDate: startDate,
		EndDate:   endDate,
		HasUserID: userID != uuid.Nil,
		UserID:    userID,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]CertificateResponse, 0)

	for _, item := range data {

		res = append(res, CertificateResponse{
			ID:                 item.ID,
			Name:               item.Name,
			RegistryID:         item.RegistryID,
			ApplicationID:      item.ApplicationID,
			UserID:             item.UserID,
			IsBanking:          item.IsBanking,
			IsActive:           item.ExpiryDate.After(time.Now()),
			IssueDate:          item.IssueDate.Format(time.DateOnly),
			ExpiryDate:         item.ExpiryDate.Format(time.DateOnly),
			CreatedAt:          item.CreatedAt.Format(time.DateTime),
			UpdatedAt:          item.UpdatedAt.Format(time.DateTime),
			Filename:           item.Filename.String,
			RegistrationNumber: item.RegistrationNumber,
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetCertificateByID(ctx context.Context, request httpRequests.PagedRequest) (CertificateResponse, pkgError.Error) {
	licenseID := utils.StringToUUID(request.Query.(string))
	item, err := s.db.GetCertificateByID(ctx, licenseID)
	if err != nil {
		return CertificateResponse{}, pkgError.NotFoundError[any](err, "Certificate for this query not found")
	}
	return CertificateResponse{
		ID:                 item.ID,
		Name:               item.Name,
		RegistryID:         item.RegistryID,
		ApplicationID:      item.ApplicationID,
		IsActive:           item.ExpiryDate.After(time.Now()),
		IssueDate:          item.IssueDate.Format(time.DateOnly),
		ExpiryDate:         item.ExpiryDate.Format(time.DateOnly),
		CreatedAt:          item.CreatedAt.Format(time.DateTime),
		UpdatedAt:          item.UpdatedAt.Format(time.DateTime),
		RegistrationNumber: item.RegistrationNumber,
		Filename:           item.Filename.String,
	}, nil
}

func (s service) GetEntityCertificateByID(ctx context.Context, request httpRequests.PagedRequest) (*CertificateResponse, pkgError.Error) {
	licenseID := utils.StringToUUID(request.Query.(string))
	item, err := s.db.GetCertificateByID(ctx, licenseID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return &CertificateResponse{}, pkgError.NotFoundError[any](err, "Certificate for this query not found")
	}
	return &CertificateResponse{
		ID:                 item.ID,
		Name:               item.Name,
		RegistryID:         item.RegistryID,
		ApplicationID:      item.ApplicationID,
		UserID:             item.UserID,
		IsActive:           item.ExpiryDate.After(time.Now()),
		IssueDate:          item.IssueDate.Format(time.DateOnly),
		ExpiryDate:         item.ExpiryDate.Format(time.DateOnly),
		CreatedAt:          item.CreatedAt.Format(time.DateTime),
		UpdatedAt:          item.UpdatedAt.Format(time.DateTime),
		RegistrationNumber: item.RegistrationNumber,
		Filename:           item.Filename.String,
	}, nil
}

func (s service) GetEntityCurrentCertificate(ctx context.Context, request httpRequests.PagedRequest) (*CertificateResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return nil, pkgError.AuthError[any](fmt.Errorf("user not authorized"), "Unauthorized")
	}
	item, err := s.db.GetLastCertificateByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return &CertificateResponse{}, pkgError.NotFoundError[any](err, fmt.Sprintf("Certificate for this query not found %s", user.ID().String()))
	}
	return &CertificateResponse{
		ID:                 item.ID,
		Name:               item.Name,
		RegistryID:         item.RegistryID,
		ApplicationID:      item.ApplicationID,
		UserID:             item.UserID,
		IsBanking:          item.IsBanking,
		RegistrationDate:   item.RegistrationDate.Format(time.DateOnly),
		IsActive:           item.ExpiryDate.After(time.Now()),
		IssueDate:          item.IssueDate.Format(time.DateOnly),
		ExpiryDate:         item.ExpiryDate.Format(time.DateOnly),
		CreatedAt:          item.CreatedAt.Format(time.DateTime),
		UpdatedAt:          item.UpdatedAt.Format(time.DateTime),
		RegistrationNumber: item.RegistrationNumber,
		Filename:           item.Filename.String,
	}, nil
}

func (s service) GetUserRegistry(ctx context.Context, request httpRequests.PagedRequest) (*RegistryResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return nil, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	item, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, pkgError.SQLError[any](err, request)
	}
	categories, err := utils.JSONBToStringSlice(item.Category)
	if err != nil {
		return nil, pkgError.ValidationError[any](err, nil)
	}
	return &RegistryResponse{
		ID:                 item.ID,
		UserID:             item.UserID,
		RegistrationNumber: item.RegistrationNumber,
		Name:               item.Name,
		Email:              item.Email,
		Phone:              item.Phone,
		ClassificationID:   item.ClassificationID,
		PrimaryRegulatorID: item.PrimaryRegulatorID,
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

func (s service) GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) ([]ChangeResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return nil, pkgError.InternalError[any](fmt.Errorf("User making request not autenticated. "), nil)
	}
	registry, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
	if err != nil {
		return nil, pkgError.ValidationError[any](fmt.Errorf("user has no registered entity"), nil)
	}
	changes, err := s.db.GetChangesMadeByRegistryIDAndApplicationId(ctx, db.GetChangesMadeByRegistryIDAndApplicationIdParams{
		RegistryID:    registry.ID,
		ApplicationID: registry.ApplicationID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, pkgError.SQLError[any](err, request)
	}

	resp := make([]ChangeResponse, len(changes))
	for i, ch := range changes {
		chm := utils.ChangeMade{}
		err = json.Unmarshal(ch.Changes.Bytes, &chm)
		if err != nil {
			return nil, pkgError.ValidationError[any](err, request)
		}
		resp[i] = ChangeResponse{
			Section:   ch.Section,
			FieldName: ch.FieldName,
			Changes:   chm,
		}
	}
	return resp, nil
}
