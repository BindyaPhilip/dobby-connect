package applicationqueue

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
	"github.com/pkg/errors"
)

type ApplicationQueueServiceImpl interface {
	AutoAssignApplication(ctx context.Context, request AutoAssignmentRequest) (ApplicationResponse, pkgError.Error)
	ManualAssignApplication(ctx context.Context, request ManualAssignmentRequest) (ApplicationResponse, pkgError.Error)
	GetAllTasks(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationResponse, pkgError.Error)
}

func NewApplicationQueueServiceServiceImpl(db *internalSql.SqlDB, config *config.Config) ApplicationQueueServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) GetAllTasks(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return nil, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	dbTasks, err := s.db.ListApplicationTaskQueueByTrackingNumber(ctx, strings.TrimSpace(trackingNumber))
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	tasks := make([]ApplicationResponse, 0)
	for _, task := range dbTasks {
		tasks = append(tasks, ApplicationResponse{
			ID:             task.ApplicationID,
			TaskID:         task.ID,
			TrackingNumber: request.TrackingNumber,
			ApprovalLevel:  task.ApprovalLevel,
			Type:           string(task.Type),
			Status:         string(task.Status),
			UserID:         task.ToUserID.UUID,
			FromUserID:     task.FromUserID.UUID,
			CreatedAt:      task.CreatedAt.Format(time.DateTime),
			UpdatedAt:      task.UpdatedAt.Format(time.DateTime),
		})
	}
	return tasks, nil
}

func (s service) AutoAssignApplication(ctx context.Context, request AutoAssignmentRequest) (ApplicationResponse, pkgError.Error) {
	// Validation
	if request.ApplicationType == "" {
		return ApplicationResponse{}, pkgError.ValidationError[any](errors.New("application type is required"), request)
	}
	if request.ApprovalLevel == "" {
		return ApplicationResponse{}, pkgError.ValidationError[any](errors.New("approval level is required"), request)
	}
	if request.UserType == "" {
		return ApplicationResponse{}, pkgError.ValidationError[any](errors.New("user type is required"), request)
	}

	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return ApplicationResponse{}, pkgError.InternalError[any](fmt.Errorf("user not authenticated"), nil)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return ApplicationResponse{}, pkgError.InternalError[any](fmt.Errorf("failed to start transaction"), request)
	}

	// Use named returns for proper error handling
	var result ApplicationResponse
	var resultErr pkgError.Error

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			fmt.Printf("Panic in AutoAssignApplication: %v\n", r)
			resultErr = pkgError.InternalError[any](fmt.Errorf("panic occurred: %v", r), nil)
		} else if resultErr != nil {
			_ = tx.Rollback(ctx)
		} else {
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Printf("Failed to commit transaction: %v\n", commitErr)
				resultErr = pkgError.SQLError[any](fmt.Errorf("failed to commit transaction: %w", commitErr), request)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Check if user already has an assigned task of this type
	task, err := qtx.FindApplicationTaskQueueByUserTypeAndStatus(ctx, db.FindApplicationTaskQueueByUserTypeAndStatusParams{
		ToUserID: utils.NullUUID(user.ID()),
		Type:     db.ApplicationTaskQueueType(request.UserType),
		Type_2:   request.ApplicationType,
		Status:   db.ApplicationTaskQueueStatusASSIGNED,
	})

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to find existing task: %w", err), request)
		return result, resultErr
	}

	// If user already has an assigned task, return it
	if err == nil {
		app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("couldn't find application for task %s: %w", task.ID.String(), err), request)
			return result, resultErr
		}

		result = ApplicationResponse{
			ID:             task.ApplicationID,
			TaskID:         task.ID,
			TrackingNumber: app.TrackingNumber,
			FromUserID:     task.FromUserID.UUID,
			UserID:         task.ToUserID.UUID,
			ApprovalLevel:  task.ApprovalLevel,
			Type:           string(task.Type),
			Status:         string(task.Status),
			CreatedAt:      task.CreatedAt.Format(time.DateTime),
			UpdatedAt:      task.UpdatedAt.Format(time.DateTime),
		}
		return result, resultErr
	}

	// Parse approval level
	approvalLevel, err := strconv.ParseInt(request.ApprovalLevel, 10, 64)
	if err != nil {
		resultErr = pkgError.ValidationError[any](fmt.Errorf("invalid approval level, integer expected: %w", err), request)
		return result, resultErr
	}

	// Get earliest pending action
	pendingAction, err := qtx.GetEarliestPendingActions(ctx, db.GetEarliestPendingActionsParams{
		Type:          request.ApplicationType,
		ApprovalLevel: approvalLevel,
		UserType:      request.UserType,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			resultErr = pkgError.NotFoundError[AutoAssignmentRequest](errors.New("no tasks available in queue"), request)
			return result, resultErr
		}
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to get pending actions: %w", err), request)
		return result, resultErr
	}

	// Create new task
	newTask, err := qtx.CreateApplicationTaskQueue(ctx, db.CreateApplicationTaskQueueParams{
		ToUserID:      utils.NullUUID(user.ID()),
		Type:          db.ApplicationTaskQueueType(request.UserType),
		ApprovalLevel: approvalLevel,
		Status:        db.ApplicationTaskQueueStatusASSIGNED,
		ApplicationID: pendingAction.ApplicationID,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to create task: %w", err), request)
		return result, resultErr
	}

	// Delete the pending action
	err = qtx.DeletePendingActionsById(ctx, pendingAction.ID)
	if err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to delete pending action: %w", err), request)
		return result, resultErr
	}

	// Get application details
	app, err := qtx.FindApplicationByID(ctx, newTask.ApplicationID)
	if err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to find application: %w", err), request)
		return result, resultErr
	}

	// Build response
	result = ApplicationResponse{
		ID:             newTask.ApplicationID,
		TaskID:         newTask.ID,
		TrackingNumber: app.TrackingNumber,
		Type:           string(newTask.Type),
		ApprovalLevel:  newTask.ApprovalLevel,
		Status:         string(newTask.Status),
		UserID:         newTask.ToUserID.UUID,
		FromUserID:     newTask.FromUserID.UUID,
		CreatedAt:      newTask.CreatedAt.Format(time.DateTime),
		UpdatedAt:      newTask.UpdatedAt.Format(time.DateTime),
	}

	return result, resultErr
}

func (s service) ManualAssignApplication(ctx context.Context, request ManualAssignmentRequest) (ApplicationResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}
