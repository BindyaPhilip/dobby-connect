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
	// safety rollback in case of panic or manual return
	defer func(tx pgx.Tx, ctx context.Context) {
		err := tx.Rollback(ctx)
		if err != nil {

		}
	}(tx, ctx)

	qtx := s.db.WithTx(tx)

	// Check if user already has an assigned task
	task, err := qtx.FindApplicationTaskQueueByUserTypeAndStatus(ctx, db.FindApplicationTaskQueueByUserTypeAndStatusParams{
		ToUserID: utils.NullUUID(user.ID()),
		Type:     db.ApplicationTaskQueueType(request.UserType),
		Type_2:   request.ApplicationType,
		Status:   db.ApplicationTaskQueueStatusASSIGNED,
	})

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ApplicationResponse{}, pkgError.SQLError[any](errors.Wrapf(err, "Failed to find queue"), request)
	}

	if err == nil {
		app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
		if err != nil {
			return ApplicationResponse{}, pkgError.SQLError[any](errors.Wrapf(err, "Couldn't find application for task:%s", task.ID.String()), request)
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

	ApprovalLevel, err := strconv.ParseInt(request.ApprovalLevel, 10, 64)
	if err != nil {
		return ApplicationResponse{}, pkgError.ValidationError[any](errors.New("Invalid approval level an integer is expected"), request)
	}

	pendingAction, err := qtx.GetEarliestPendingActions(ctx, db.GetEarliestPendingActionsParams{
		Type:          request.ApplicationType,
		ApprovalLevel: ApprovalLevel,
		UserType:      request.UserType,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ApplicationResponse{}, pkgError.NotFoundError[AutoAssignmentRequest](errors.New("No tasks in queue"), request)
		}
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	newTask, err := qtx.CreateApplicationTaskQueue(ctx, db.CreateApplicationTaskQueueParams{
		ToUserID:      utils.NullUUID(user.ID()),
		Type:          db.ApplicationTaskQueueType(request.UserType),
		ApprovalLevel: ApprovalLevel,
		Status:        db.ApplicationTaskQueueStatusASSIGNED,
		ApplicationID: pendingAction.ApplicationID,
	})
	if err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	err = qtx.DeletePendingActionsById(ctx, pendingAction.ID)
	if err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}
	app, err := qtx.FindApplicationByID(ctx, newTask.ApplicationID)
	if err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	if err = tx.Commit(ctx); err != nil {
		return ApplicationResponse{}, pkgError.SQLError[any](err, request)
	}

	return ApplicationResponse{
		ID:             pendingAction.ApplicationID,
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
