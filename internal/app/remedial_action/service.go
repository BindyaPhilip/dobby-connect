package remedial_action

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v4"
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
)

type RemedialActionPlanServiceImpl interface {
	SubmitRemedialActionPlan(ctx context.Context, request SubmitRemedialActionPlanRequest) (string, pkgError.Error)
	SaveComplianceRemedialActionPlan(ctx context.Context, request ComplianceRemedialActionPlanRequest) (string, pkgError.Error)
	SaveDpiaRemedialActionPlan(ctx context.Context, request DpiaRemedialActionPlanRequest) (string, pkgError.Error)
	GetUserComplianceRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetComplianceRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserDpiaRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetDpiaRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRemedialActionPlan(ctx context.Context, request httpRequests.PagedRequest) (RemedialActionPlanResponse, pkgError.Error)
}

func NewRemedialActionPlanServiceImpl(db *internalSql.SqlDB, config *config.Config, applicationService application.ApplicationServiceImpl, docfyService external.DocfyService, notificationClient external.NotificationClient) RemedialActionPlanServiceImpl {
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

func (s service) SaveComplianceRemedialActionPlan(ctx context.Context, request ComplianceRemedialActionPlanRequest) (string, pkgError.Error) {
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
		app, err = s.applicationService.CreateApplication(ctx, utils.NullUUID(user.ID()), db.ApplicationTypeREMEDIALACTIONPLAN, "RAP")

	} else {
		app, err = qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	}
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	compliance, err := qtx.GetComplianceByID(ctx, utils.StringToUUID(request.ComplianceId))
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	// Upsert main trainingAwareness record
	rap, txErr := qtx.UpsertRemedialActionPlan(ctx, db.UpsertRemedialActionPlanParams{
		ApplicationID:   app.ID,
		ApplicationType: db.ApplicationTypeCOMPLIANCE,
		Description:     request.Description,
		RegistryID:      compliance.RegistryID,
		FileName:        request.Filename,
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	_, txErr = qtx.UpsertComplianceRemedialActionPlan(ctx, db.UpsertComplianceRemedialActionPlanParams{
		RemedialActionPlanID: rap.ID,
		ComplianceID:         compliance.ID,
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
func (s service) SaveDpiaRemedialActionPlan(ctx context.Context, request DpiaRemedialActionPlanRequest) (string, pkgError.Error) {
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
		app, err = s.applicationService.CreateApplication(ctx, utils.NullUUID(user.ID()), db.ApplicationTypeREMEDIALACTIONPLAN, "RAP")

	} else {
		app, err = qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	}
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	dpia, err := qtx.GetDpiaByID(ctx, utils.StringToUUID(request.DpiaId))
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	// Upsert main trainingAwareness record
	rap, txErr := qtx.UpsertRemedialActionPlan(ctx, db.UpsertRemedialActionPlanParams{
		ApplicationID:   app.ID,
		ApplicationType: db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT,
		RegistryID:      dpia.RegistryID,
		Description:     request.Description,
		FileName:        request.Filename,
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	_, txErr = qtx.UpsertDpiaRemedialActionPlan(ctx, db.UpsertDpiaRemedialActionPlanParams{
		RemedialActionPlanID: rap.ID,
		DpiaID:               dpia.ID,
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

func (s service) GetRemedialActionPlan(ctx context.Context, request httpRequests.PagedRequest) (RemedialActionPlanResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return RemedialActionPlanResponse{}, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}
	item, err := s.db.GetRemedialActionPlanByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RemedialActionPlanResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	return RemedialActionPlanResponse{
		ID:                item.ID,
		ApplicationID:     item.ApplicationID,
		ApplicationType:   item.ApplicationType,
		FileName:          item.FileName,
		Description:       item.Description,
		TrackingNumber:    item.TrackingNumber,
		ApplicationStatus: item.ApplicationStatus,
		CreatedAt:         item.ApplicationCreatedAt.Format(time.DateTime),
		UpdatedAt:         item.ApplicationUpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetUserComplianceRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterComplianceRemedialAction(ctx, user.ID().String(), request)
}

func (s service) GetComplianceRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterComplianceRemedialAction(ctx, "", request)
}
func (s service) FilterComplianceRemedialAction(ctx context.Context, userId string, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.ListComplianceRemedialActionPlansCount(ctx, db.ListComplianceRemedialActionPlansCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(userId)),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListComplianceRemedialActionPlans(ctx, db.ListComplianceRemedialActionPlansParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		HasUserID: userId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(userId)),
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]ComplianceRemedialPlanRowResponse, 0)

	for _, item := range data {
		res = append(res, ComplianceRemedialPlanRowResponse{
			ID:                item.ID,
			TrackingNumber:    item.TrackingNumber,
			ApplicationID:     item.ApplicationID,
			ApplicationStatus: item.ApplicationStatus,
			Name:              item.Name,
			Email:             item.Email,
			Phone:             item.Phone,
			FileName:          item.FileName,
			Description:       item.Description,
			ComplianceID:      item.ComplianceID,
			Overview:          item.Overview,
			ReportMonth:       item.ReportMonth,
			ReportYear:        item.ReportYear,
			Handlers:          item.Handlers,
			CreatedAt:         item.CreatedAt.Format(time.DateTime),
			UpdatedAt:         item.UpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetUserDpiaRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterDpiaRemedialAction(ctx, user.ID().String(), request)
}

func (s service) GetDpiaRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterDpiaRemedialAction(ctx, "", request)
}
func (s service) FilterDpiaRemedialAction(ctx context.Context, userId string, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.ListDpiaRemedialActionPlansCount(ctx, db.ListDpiaRemedialActionPlansCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(userId)),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListDpiaRemedialActionPlans(ctx, db.ListDpiaRemedialActionPlansParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		HasUserID: userId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(userId)),
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]DpiaRemedialPlanRowResponse, 0)

	for _, item := range data {
		res = append(res, DpiaRemedialPlanRowResponse{
			ID:                            item.ID,
			TrackingNumber:                item.TrackingNumber,
			ApplicationID:                 item.ApplicationID,
			ApplicationStatus:             item.ApplicationStatus,
			Name:                          item.Name,
			Email:                         item.Email,
			Phone:                         item.Phone,
			FileName:                      item.FileName,
			Description:                   item.Description,
			CompanyProcessingBenefits:     item.CompanyProcessingBenefits,
			DataCollectedSecondaryPurpose: item.DataCollectedSecondaryPurpose,
			FunctionCreepPrevention:       item.FunctionCreepPrevention,
			ProcessingActivityDescription: item.ProcessingActivityDescription,
			ProcessingActivityLegalBasis:  item.ProcessingActivityLegalBasis,
			SecondaryProcessingLegalBasis: item.SecondaryProcessingLegalBasis,
			Handlers:                      item.Handlers,
			CreatedAt:                     item.CreatedAt.Format(time.DateTime),
			UpdatedAt:                     item.UpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SubmitRemedialActionPlan(ctx context.Context, request SubmitRemedialActionPlanRequest) (string, pkgError.Error) {

	user, err := utils.ResolveUser(ctx)
	if err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf(err.Error()), request)
	}

	rap, err := s.db.GetRemedialActionPlanByTrackingNumber(ctx, request.TrackingNumber)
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
	pendingActions := []db.CreatePendingActionsBatchParams{
		{ApplicationID: rap.ApplicationID, UserType: "COMPLIANCE", ApprovalLevel: 1},
		{ApplicationID: rap.ApplicationID, UserType: "TECHNICAL", ApprovalLevel: 1},
	}

	if rap.ApplicationType == db.ApplicationTypeCOMPLIANCE {
		pendingActions = append(pendingActions, db.CreatePendingActionsBatchParams{ApplicationID: rap.ApplicationID, UserType: "LEGAL", ApprovalLevel: 1})
	}

	batchResults := qtx.CreatePendingActionsBatch(ctx, pendingActions)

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

func (s service) GetRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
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

	count, err := s.db.ListRemedialActionPlansCount(ctx, db.ListRemedialActionPlansCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRemedialActionPlans(ctx, db.ListRemedialActionPlansParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]RemedialActionPlanRowResponse, 0)

	for _, item := range data {
		res = append(res, RemedialActionPlanRowResponse{
			ID:                item.ID,
			TrackingNumber:    item.TrackingNumber,
			ApplicationStatus: item.ApplicationStatus,
			ApplicationID:     item.ApplicationID,
			ApplicationType:   item.ApplicationType,
			FileName:          item.FileName,
			Description:       item.Description,
			Handlers:          item.Handlers,
			CreatedAt:         item.CreatedAt.Format(time.DateTime),
			UpdatedAt:         item.UpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}
