package certification

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"

	"github.com/jackc/pgtype"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/pkg/errors"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
)

type CertificationServiceImpl interface {
	SubmitCertification(ctx context.Context, request SubmitCertificationRequest) (string, pkgError.Error)
	SaveCertification(ctx context.Context, request CertificationRequest) (string, pkgError.Error)
	SaveCertificationAnonymous(ctx context.Context, request CertificationRequest) (string, pkgError.Error)
	GetUserCertifications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetCertifications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetCertification(ctx context.Context, request httpRequests.PagedRequest) (CertificationResponse, pkgError.Error)
	GetCertificationFees(ctx context.Context, request httpRequests.PagedRequest) (FeesResponse, pkgError.Error)
}

func NewCertificationServiceImpl(db *internalSql.SqlDB, config *config.Config, applicationService application.ApplicationServiceImpl, docfyService external.DocfyService, notificationClient external.NotificationClient) CertificationServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		notificationClient: notificationClient,
		applicationService: applicationService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
	applicationService application.ApplicationServiceImpl
}

func (s service) SaveCertificationAnonymous(ctx context.Context, request CertificationRequest) (string, pkgError.Error) {
	registry, err := s.db.GetRegistryByDateAndRegistrationNumber(ctx, db.GetRegistryByDateAndRegistrationNumberParams{
		Column1: utils.StringToTime(request.RegistrationDate),
		Btrim:   request.RegistrationNumber,
	})
	if err != nil {
		return "", pkgError.NotFoundError[any](errors.New("Organization not found"), request)
	}

	return s.DoSaveCertification(ctx, registry.ID, request)
}

func (s service) SaveCertification(ctx context.Context, request CertificationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	registry, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
	if err != nil {
		return "", pkgError.NotFoundError[any](errors.New("Organization not found"), request)
	}

	return s.DoSaveCertification(ctx, registry.ID, request)
}

func (s service) DoSaveCertification(ctx context.Context, registryId uuid.UUID, request CertificationRequest) (string, pkgError.Error) {
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	var app db.Application
	qtx := s.db.WithTx(tx)

	if request.TrackingNumber == "" {
		app, err = s.applicationService.CreateApplication(ctx, utils.NullUUID(uuid.Nil), db.ApplicationTypeDOCUMENTCERTIFICATION, "DC")

	} else {
		app, err = qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	}
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}

	// Upsert main trainingAwareness record
	_, txErr = qtx.UpsertCertification(ctx, db.UpsertCertificationParams{
		ApplicationID:     app.ID,
		CertificationType: request.CertificationType,
		Purpose:           request.Purpose,
		Sections:          utils.StringSliceToJsonB(request.Sections),
		RegistryID:        registryId,
		ApplicantName:     request.ApplicantName,
		ApplicantEmail:    request.ApplicantEmail,
		ApplicantPhone:    request.ApplicantPhone,
		ApplicantPlace:    request.ApplicantPlace,
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	return app.TrackingNumber, nil
}

func (s service) GetCertification(ctx context.Context, request httpRequests.PagedRequest) (CertificationResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return CertificationResponse{}, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}
	item, err := s.db.GetCertificationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CertificationResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}
	sections, err := utils.JSONBToStringSlice(item.Sections)
	if err != nil {
		sections = []string{}
	}

	return CertificationResponse{
		ID:                 item.ID,
		ApplicationID:      item.ApplicationID,
		RegistryID:         item.RegistryID,
		Name:               item.Name,
		Email:              item.Email,
		Phone:              item.Phone,
		TrackingNumber:     item.TrackingNumber,
		Status:             item.ApplicationStatus,
		ApplicantName:      item.ApplicantName,
		ApplicantEmail:     item.ApplicantEmail,
		ApplicantPhone:     item.ApplicantPhone,
		ApplicantPlace:     item.ApplicantPlace,
		CertificationType:  item.CertificationType,
		RegistrationDate:   item.DateOfEffect.Format(time.DateOnly),
		RegistrationNumber: item.RegistrationNumber,
		Sections:           sections,
		Purpose:            item.Purpose,
		FileName:           utils.SQLNullStringToString(item.FileName),
		CreatedAt:          item.ApplicationCreatedAt.Format(time.DateTime),
		UpdatedAt:          item.ApplicationUpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetUserCertifications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterCertifications(ctx, user.ID().String(), request)
}

func (s service) GetCertifications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterCertifications(ctx, "", request)
}
func (s service) FilterCertifications(ctx context.Context, userId string, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.ListCertificationCount(ctx, db.ListCertificationCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != "",
		UserID:    utils.StringToUUID(userId),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListCertifications(ctx, db.ListCertificationsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != "",
		UserID:    utils.StringToUUID(userId),
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]CertificationResponse, 0)

	for _, item := range data {
		sections, err := utils.JSONBToStringSlice(item.Sections)
		if err != nil {
			sections = []string{}
		}
		res = append(res, CertificationResponse{
			ID:                item.ID,
			ApplicationID:     item.ApplicationID,
			RegistryID:        item.RegistryID,
			Name:              item.Name,
			Email:             item.Email,
			Phone:             item.Phone,
			TrackingNumber:    item.TrackingNumber,
			Status:            item.ApplicationStatus,
			ApplicantName:     item.ApplicantName,
			ApplicantEmail:    item.ApplicantEmail,
			ApplicantPhone:    item.ApplicantPhone,
			ApplicantPlace:    item.ApplicantPlace,
			CertificationType: item.CertificationType,
			Sections:          sections,
			FileName:          utils.SQLNullStringToString(item.FileName),
			Purpose:           item.Purpose,
			Handlers:          item.Handlers,
			CreatedAt:         item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:         item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SubmitCertification(ctx context.Context, request SubmitCertificationRequest) (string, pkgError.Error) {

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to start transaction "), request)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			fmt.Println("Rolling back transaction:", err)
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)
	rap, err := qtx.GetCertificationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     rap.ApplicationID,
		Status: utils.ApplicationStatusSubmitted,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	var data pgtype.JSONB
	data.Set(nil)
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: rap.ApplicationID,
		Status:        utils.ApplicationStatusSubmitted,
		Data:          data,
		Type:          "USER",
		UserID:        utils.NullUUID(uuid.Nil),
		Level:         1,
		Description:   utils.StringToNullString("Application submitted"),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	batchResults := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: rap.ApplicationID, UserType: "LEGAL", ApprovalLevel: 2},
	})

	// Check for errors during batch execution
	hasError := false
	batchResults.Query(func(i int, actions []db.PendingAction, err error) {
		if err != nil {
			hasError = true
		}
	})

	if hasError {
		return "", pkgError.SQLError[any](err, request)
	}

	// Close and check for close errors
	if err := batchResults.Close(); err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetCertificationFees(ctx context.Context, request httpRequests.PagedRequest) (FeesResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return FeesResponse{}, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}
	pricing, err := s.db.GetApplicationPricingByApplicationType(ctx, db.ApplicationTypeDOCUMENTCERTIFICATION)
	fees := utils.NumericToFloat(pricing)
	item, err := s.db.GetCertificationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FeesResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}
	if item.CertificationType == db.CertificationTypeCERTIFICATEOFREGISTRATION {
		return FeesResponse{
			Amount: fees,
		}, nil
	}

	sections, err := utils.JSONBToStringSlice(utils.ByteArrayToJsonB(item.Sections.Bytes))
	if err != nil {
		sections = []string{}
	}
	sectionNumbers := len(sections)
	return FeesResponse{
		Amount: float64(sectionNumbers) * fees,
	}, nil
}
