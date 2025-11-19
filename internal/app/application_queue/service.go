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
	// --- validate inputs ---
	if request.ApplicationType == "" || request.ApprovalLevel == "" || request.UserType == "" {
		return ApplicationResponse{}, pkgError.ValidationError[any](errors.New("missing required fields"), request)
	}

	// --- load user ---
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return ApplicationResponse{}, pkgError.InternalError[any](fmt.Errorf("user not authenticated"), nil)
	}

	// --- begin tx ---
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return ApplicationResponse{}, pkgError.InternalError[any](fmt.Errorf("failed to start transaction"), request)
	}

	qtx := s.db.WithTx(tx)

	// rollback on error
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	// --- parse level ---
	approvalLevel, convErr := strconv.ParseInt(request.ApprovalLevel, 10, 64)
	if convErr != nil {
		err = convErr
		return ApplicationResponse{}, pkgError.ValidationError[any](fmt.Errorf("approval level must be integer"), request)
	}

	// --- existing assigned task ---
	task, err := qtx.FindApplicationTaskQueueByUserTypeAndStatus(ctx, db.FindApplicationTaskQueueByUserTypeAndStatusParams{
		ToUserID: utils.NullUUID(user.ID()),
		Type:     db.ApplicationTaskQueueType(request.UserType),
		Type_2:   request.ApplicationType,
		Status:   db.ApplicationTaskQueueStatusASSIGNED,
	})

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ApplicationResponse{}, pkgError.SQLError[any](fmt.Errorf("failed to query tasks: %w", err), request)
	}

	if err == nil {
		// --- already assigned ---
		app, err2 := qtx.FindApplicationByID(ctx, task.ApplicationID)
		if err2 != nil {
			err = err2
			return ApplicationResponse{}, pkgError.SQLError[any](fmt.Errorf("failed to load application"), request)
		}

		// COMMIT here
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return ApplicationResponse{}, pkgError.SQLError[any](commitErr, request)
		}

		return ApplicationResponse{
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
		}, nil
	}

	// --- get next pending action ---
	pending, err := qtx.GetEarliestPendingActions(ctx, db.GetEarliestPendingActionsParams{
		Type:          request.ApplicationType,
		ApprovalLevel: approvalLevel,
		UserType:      request.UserType,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ApplicationResponse{}, pkgError.NotFoundError[any](errors.New("no pending tasks"), request)
		}
		return ApplicationResponse{}, pkgError.SQLError[any](fmt.Errorf("failed to load pending actions: %w", err), request)
	}

	// --- create task ---
	newTask, err := qtx.CreateApplicationTaskQueue(ctx, db.CreateApplicationTaskQueueParams{
		ToUserID:      utils.NullUUID(user.ID()),
		Type:          db.ApplicationTaskQueueType(request.UserType),
		ApprovalLevel: approvalLevel,
		Status:        db.ApplicationTaskQueueStatusASSIGNED,
		ApplicationID: pending.ApplicationID,
	})
	if err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	// --- delete pending action ---
	if err = qtx.DeletePendingActionsById(ctx, pending.ID); err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	// --- load application ---
	app, err := qtx.FindApplicationByID(ctx, newTask.ApplicationID)
	if err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	// COMMIT HERE
	if err = tx.Commit(ctx); err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	return ApplicationResponse{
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
	}, nil
}
func (s service) ManualAssignApplication(ctx context.Context, request ManualAssignmentRequest) (ApplicationResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}
