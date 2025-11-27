package remedial_action

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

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

type RemedialActionPlanServiceImpl interface {
	SubmitRemedialActionPlan(ctx context.Context, request SubmitRemedialActionPlanRequest) (string, pkgError.Error)
	SaveRemedialActionPlan(ctx context.Context, request RemedialActionPlanRequest) (string, pkgError.Error)
	ApproveRemedialActionPlan(ctx context.Context, request ApproveRemedialActionPlanRequest) (string, pkgError.Error)
	QueryRemedialActionPlan(ctx context.Context, request QueryRemedialActionPlanRequest) (string, pkgError.Error)
	GetUserRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRemedialActionPlan(ctx context.Context, request httpRequests.PagedRequest) (RemedialActionPlanResponse, pkgError.Error)
}

func NewRemedialActionPlanServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient) RemedialActionPlanServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		notificationClient: notificationClient,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
}

func (s service) createApplication(ctx context.Context, appType, prefix string) (db.Application, error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return db.Application{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	app, err := s.db.GetApplicationByUserIdStatusAndType(ctx, db.GetApplicationByUserIdStatusAndTypeParams{
		UserID: utils.NullUUID(user.ID()),
		Status: utils.ApplicationStatusDraft,
		Type:   appType,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			app, err = s.db.CreateApplication(ctx, db.CreateApplicationParams{
				Prefix: prefix,
				Type:   appType,
				Status: utils.ApplicationStatusDraft,
				UserID: utils.NullUUID(user.ID()),
			})
			if err != nil {
				return db.Application{}, pkgError.SQLError[any](err, nil)
			}
		}
	}
	return app, nil
}

func (s service) SaveRemedialActionPlan(ctx context.Context, request RemedialActionPlanRequest) (string, pkgError.Error) {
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
		app, err = s.createApplication(ctx, utils.ApplicationTypeRemedialActionPlan, "RAP")

	} else {
		app, err = qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	}
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	compliance, err := qtx.GetComplainceByID(ctx, utils.StringToUUID(request.ComplianceId))
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	// Upsert main trainingAwareness record
	_, txErr = qtx.UpsertRemedialActionPlan(ctx, db.UpsertRemedialActionPlanParams{
		ComplianceID:  compliance.ID,
		RegistryID:    utils.NullUUID(compliance.RegistryID),
		ApplicationID: app.ID,
		Description:   request.Description,
		FileName:      request.Filename,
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
		ID:                       item.ID,
		TrackingNumber:           item.TrackingNumber,
		ComplianceTrackingNumber: item.ComplianceTrackingNumber,
		ApplicationId:            item.ApplicationID,
		ComplianceId:             item.ComplianceID,
		Description:              item.Description,
		Status:                   item.ApplicationStatus,
		Filename:                 item.FileName,
		CreatedAt:                item.ApplicationCreatedAt.Format(time.DateOnly),
		UpdatedAt:                item.ApplicationUpdatedAt.Format(time.DateOnly),
	}, nil
}

func (s service) QueryRemedialActionPlan(ctx context.Context, request QueryRemedialActionPlanRequest) (string, pkgError.Error) {
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}

	// Use a named return value for proper rollback handling
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskId))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if task.ToUserID.UUID != user.ID() {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task does not belong to user"), nil)
	}
	if task.Status != db.ApplicationTaskQueueStatusASSIGNED {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task is not ASSIGNED"), nil)
	}
	exists, err := qtx.ExistsApplicationStatusByTaskID(ctx, db.ExistsApplicationStatusByTaskIDParams{
		TaskID: task.ID,
		Status: utils.ApplicationStatusApproved,
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if exists {
		return "", pkgError.ValidationError[any](fmt.Errorf("task already approved"), request)
	}
	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusQueried,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusQUERIED,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	data, err := json.Marshal(request.Data)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusQueried,
		Type:          string(task.Type),
		Data:          utils.ByteArrayToJsonB(data),
		UserID:        task.ToUserID.UUID,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to update task status "), request)
	}
	registration, err := qtx.GetRegistrationByApplicationID(ctx, app.ID)

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateRemedialActionPlanQueried,
		Recipients: []external.Recipient{{
			Email: registration.Email,
			Phone: utils.FormatUgandanNumber(registration.Phone),
		}},
		Data: map[string]any{
			"trackingNo": registration.TrackingNumber,
		},
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, "Failed to send notification")
	}

	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to commit transaction: %w", err), request)
	}
	return app.TrackingNumber, nil
}

func (s service) ApproveRemedialActionPlan(ctx context.Context, request ApproveRemedialActionPlanRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authenticated"), nil)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}

	// Use a named return value for proper rollback handling
	var resultErr pkgError.Error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if resultErr != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskID))
	if err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("find application task queue by id: %w", err), request)
		return "", resultErr
	}

	if task.ToUserID.UUID != user.ID() {
		resultErr = pkgError.ValidationError[any](fmt.Errorf("task does not belong to user"), nil)
		return "", resultErr
	}

	exists, err := qtx.ExistsApplicationTaskQueueByTaskID(ctx, db.ExistsApplicationTaskQueueByTaskIDParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}
	if exists {
		resultErr = pkgError.ValidationError[any](fmt.Errorf("task already approved"), request)
		return "", resultErr
	}

	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	// Update task status first
	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to update task to approved: %w", err), request)
		return "", resultErr
	}

	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		resultErr = pkgError.ValidationError[any](err, request)
		return "", resultErr
	}

	// Create application status
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusApproved,
		Type:          string(task.Type),
		Data:          data,
		UserID:        task.ToUserID.UUID,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("unable to create application status: %w", err), request)
		return "", resultErr
	}

	if task.Type != db.ApplicationTaskQueueTypeDIRECTOR {
		// For non-director approvals
		_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			ID:     app.ID,
			Status: utils.ApplicationStatusUnderReview,
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to update application status to under review: %w", err), request)
			return "", resultErr
		}

		if task.ApprovalLevel == 1 {
			_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
				ApplicationID: task.ApplicationID,
				ApprovalLevel: task.ApprovalLevel + 1,
				UserType:      string(task.Type),
			})
			if err != nil {
				resultErr = pkgError.SQLError[any](fmt.Errorf("failed to create pending action: %w", err), request)
				return "", resultErr
			}
		}

		// Check if we need to create director pending action
		hasTasks, err := qtx.ExistsUnApprovedTasksForApplication(ctx, app.ID)
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to check unapproved tasks: %w", err), request)
			return "", resultErr
		}

		hasPendingActions, err := qtx.ExistsPendingActionsForApplication(ctx, app.ID)
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to check pending actions: %w", err), request)
			return "", resultErr
		}

		// Only create director pending action if no existing tasks or pending actions
		if !hasTasks && !hasPendingActions {
			_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
				ApplicationID: app.ID,
				ApprovalLevel: 1,
				UserType:      string(db.ApplicationTaskQueueTypeDIRECTOR),
			})
			if err != nil {
				resultErr = pkgError.SQLError[any](fmt.Errorf("failed to create director pending action: %w", err), request)
				return "", resultErr
			}
		}

	} else {
		// For director approval - final approval
		rap, err := s.db.GetRemedialActionPlanByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				resultErr = pkgError.ValidationError[any](errors.New("remedial action plan not found"), app.TrackingNumber)
				return "", resultErr
			}
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to get remedial action plan: %w", err), request)
			return "", resultErr
		}

		// Update application status to reviewed (final approval)
		_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			ID:     app.ID,
			Status: utils.ApplicationStatusReviewed,
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("unable to update application status to reviewed: %w", err), request)
			return "", resultErr
		}

		compliance, err := qtx.GetComplainceByID(ctx, rap.ComplianceID)
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to get compliance: %w", err), request)
			return "", resultErr
		}

		// Commit the transaction before sending notification
		if err := tx.Commit(ctx); err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
			return "", resultErr
		}

		// Send notification outside of transaction
		err = s.notificationClient.Send(ctx, external.NotificationPayload{
			Template: external.TemplateRemedialActionPlanReviewed,
			Recipients: []external.Recipient{{
				Name:  compliance.Name,
				Email: compliance.Email,
				Phone: utils.FormatUgandanNumber(compliance.Phone),
			}},
			Data: map[string]any{
				"name":           compliance.Name,
				"trackingNumber": app.TrackingNumber,
			},
		})
		if err != nil {
			// Log but don't fail the approval if notification fails
			fmt.Printf("Failed to send notification: %v\n", err)
		}

		return app.TrackingNumber, nil
	}

	// Commit transaction for non-director approvals
	if err := tx.Commit(ctx); err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
		return "", resultErr
	}

	return app.TrackingNumber, nil
}

func (s service) GetQueryResponse(ctx context.Context, request httpRequests.PagedRequest) ([]QueryResponse, pkgError.Error) {
	data, err := s.db.ListApplicationStatusByIDAndStatus(ctx, db.ListApplicationStatusByIDAndStatusParams{
		utils.StringToUUID(request.Query.(string)), utils.ApplicationStatusQueried,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]QueryResponse, 0), nil
		}

		return nil, pkgError.SQLError[any](err, nil)
	}

	response := make([]QueryResponse, 0)
	for _, d := range data {
		response = append(response, QueryResponse{
			ID:            d.ID,
			ApplicationID: d.ApplicationID,
			Status:        d.Status,
			UserID:        d.UserID,
			Type:          d.Type,
			Comment:       d.Description.String,
			CreatedAt:     d.CreatedAt.Format(time.DateOnly),
		})
	}

	return response, nil
}

func (s service) GetUserRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterRemedialAction(ctx, user.ID().String(), request)
}

func (s service) GetRemedialActionPlans(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterRemedialAction(ctx, "", request)
}
func (s service) FilterRemedialAction(ctx context.Context, userId string, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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
		HasUserID: userId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(userId)),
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
		HasUserID: userId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(userId)),
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]RemedialActionPlanResponse, 0)

	for _, item := range data {
		res = append(res, RemedialActionPlanResponse{
			ID:             item.ID,
			ApplicationId:  item.ApplicationID,
			ComplianceId:   item.ComplianceID,
			TrackingNumber: item.TrackingNumber,
			Name:           item.Name,
			Description:    item.Description,
			Email:          item.Email,
			Phone:          item.Phone,
			Filename:       item.FileName,
			Status:         item.ApplicationStatus,
			Handlers:       item.Handlers,
			CreatedAt:      item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:      item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SubmitRemedialActionPlan(ctx context.Context, request SubmitRemedialActionPlanRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("User making request not autenticated. "), nil)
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
		UserID:        user.ID(),
		Data:          data,
		Type:          "USER",
		Description:   utils.StringToNullString("Application submitted"),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	batchResults := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: rap.ApplicationID, UserType: "COMPLIANCE", ApprovalLevel: 1},
		{ApplicationID: rap.ApplicationID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: rap.ApplicationID, UserType: "DIRECTOR", ApprovalLevel: 1},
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

	return request.TrackingNumber, nil
}
