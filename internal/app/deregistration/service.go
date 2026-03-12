package deregistration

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

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
)

type DeRegistrationServiceImpl interface {
	SubmitDeRegistration(ctx context.Context, request SubmitDeRegistrationRequest) (string, pkgError.Error)
	SaveDeRegistration(ctx context.Context, request DeRegistrationRequest) (string, pkgError.Error)
	GetUserDeRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetDeRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetDeRegistration(ctx context.Context, request httpRequests.PagedRequest) (DeRegistrationResponse, pkgError.Error)
}

func NewDeRegistrationServiceImpl(db *internalSql.SqlDB, config *config.Config, applicationService application.ApplicationServiceImpl, docfyService external.DocfyService, notificationClient external.NotificationClient) DeRegistrationServiceImpl {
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

func (s service) SaveDeRegistration(ctx context.Context, request DeRegistrationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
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
		app, err = s.applicationService.CreateApplication(ctx, utils.NullUUID(user.ID()), db.ApplicationTypeDEREGISTRATION, "DR")

	} else {
		app, err = qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	}
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}

	registry, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	// Upsert main trainingAwareness record
	_, txErr = qtx.UpsertDeRegistration(ctx, db.UpsertDeRegistrationParams{
		ApplicationID:      app.ID,
		RegistryID:         registry.ID,
		ApplicantName:      request.ApplicantName,
		ApplicantEmail:     request.ApplicantEmail,
		ApplicantPhone:     request.ApplicantPhone,
		ApplicantTitle:     request.ApplicantTitle,
		Reason:             request.Reason,
		DeletionPlan:       request.DeletionPlan,
		AdditionalComments: utils.StringToNullString(request.AdditionalComments),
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

func (s service) GetDeRegistration(ctx context.Context, request httpRequests.PagedRequest) (DeRegistrationResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return DeRegistrationResponse{}, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}
	item, err := s.db.GetDeRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DeRegistrationResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	return DeRegistrationResponse{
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
		ApplicantTitle:     item.ApplicantTitle,
		Reason:             item.Reason,
		DeletionPlan:       item.DeletionPlan,
		AdditionalComments: utils.SQLNullStringToString(item.AdditionalComments),
		CreatedAt:          item.ApplicationCreatedAt.Format(time.DateOnly),
		UpdatedAt:          item.ApplicationUpdatedAt.Format(time.DateOnly),
	}, nil
}

func (s service) GetUserDeRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

	return s.FilterDeRegistrations(ctx, true, request)
}

func (s service) GetDeRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterDeRegistrations(ctx, false, request)
}
func (s service) FilterDeRegistrations(ctx context.Context, hasUser bool, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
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

	count, err := s.db.ListDeRegistrationsCount(ctx, db.ListDeRegistrationsCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: hasUser,
		UserID:    utils.NullUUID(user.ID()),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListDeRegistrations(ctx, db.ListDeRegistrationsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		HasUserID: hasUser,
		UserID:    utils.NullUUID(user.ID()),
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]DeRegistrationResponse, 0)

	for _, item := range data {
		res = append(res, DeRegistrationResponse{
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
			ApplicantTitle:     item.ApplicantTitle,
			Handlers:           item.Handlers,
			Reason:             item.Reason,
			DeletionPlan:       item.DeletionPlan,
			AdditionalComments: utils.SQLNullStringToString(item.AdditionalComments),
			CreatedAt:          item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:          item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SubmitDeRegistration(ctx context.Context, request SubmitDeRegistrationRequest) (string, pkgError.Error) {
	user, err := utils.ResolveUser(ctx)
	if err != nil {
		return "", pkgError.ValidationError[SubmitDeRegistrationRequest](err, request)
	}

	rap, err := s.db.GetDeRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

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
		UserID:        utils.NullUUID(user.ID()),
		Data:          data,
		Type:          "USER",
		Level:         1,
		Description:   utils.StringToNullString("Application submitted"),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	batchResults := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: rap.ApplicationID, UserType: "COMPLIANCE", ApprovalLevel: 1},
		{ApplicationID: rap.ApplicationID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: rap.ApplicationID, UserType: "LEGAL", ApprovalLevel: 1},
	})

	// Check for errors during batch execution
	var hasError bool
	batchResults.Query(func(i int, actions []db.PendingAction, err error) {
		if err != nil {
			hasError = true
		}
	})

	// Close and check for close errors
	if err := batchResults.Close(); err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if hasError {
		return "", pkgError.SQLError[any](err, request)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	notificationPayload := external.NotificationPayload{
		Template:  external.TemplateApplicationSubmitted,
		MessageID: nil,
		Recipients: []external.Recipient{{
			Email: user.Email,
			Phone: utils.FormatUgandanNumber(user.GetPhone()),
			Name:  user.GetFullName(),
		}},
		Data: map[string]any{
			"name":           user.GetFullName(),
			"trackingNumber": request.TrackingNumber,
		},
	}

	s.notificationClient.AttemptSendingLater(notificationPayload)

	return request.TrackingNumber, nil
}
