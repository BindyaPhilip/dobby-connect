package applicationqueue

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v4"

	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/jackc/pgtype"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"

	"github.com/pkg/errors"
)

const (
	ComplaintCopyToList = "Attorney General, Minister of ICT and National Guidance, Deputy Attorney General, Solicitor General, Permanent Secretary, Ministry of ICT and National Guidance, Chairperson Board of Directors, NITA–U, Executive Director, NITA–U, Complainants"

	ComplaintAppealRights = `Any party aggrieved by this decision may appeal to the Minister of ICT and National Guidance within thirty (30) days from the date of the notice of this decision, as stipulated in Regulation 46 of the Data Protection and Privacy Regulations.`
)

type ApplicationQueueServiceImpl interface {
	AutoAssignApplication(ctx context.Context, request AutoAssignmentRequest) (*TaskResponse, pkgError.Error)
	ManualAssignApplication(ctx context.Context, request ManualAssignmentRequest) (*TaskResponse, pkgError.Error)
	QueryApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error)
	GetAllTasks(ctx context.Context, request httpRequests.PagedRequest) ([]TaskResponse, pkgError.Error)
	ApproveTask(ctx context.Context, request ApprovalRequest) (string, pkgError.Error)
	GetRecommendations(ctx context.Context, request httpRequests.PagedRequest) ([]Recommendation, pkgError.Error)
	GetDecision(ctx context.Context, request httpRequests.PagedRequest) (Decision, pkgError.Error)
	GetQueryResponse(ctx context.Context, request httpRequests.PagedRequest) ([]QueryResponse, pkgError.Error)
	GetLatestQueryResponse(ctx context.Context, request httpRequests.PagedRequest) (QueryResponse, pkgError.Error)
	RespondQuery(ctx context.Context, request QueryResponseRequest) (string, pkgError.Error)
	RespondQueryAnonymous(ctx context.Context, request QueryResponseRequest) (string, pkgError.Error)
	GetPendingTasks(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetTasks(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
}

func NewApplicationQueueServiceServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient) ApplicationQueueServiceImpl {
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

func (s service) GetTasks(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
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

	count, err := s.db.CountTasks(ctx, db.CountTasksParams{
		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasStatus:          request.Status != "",
		Status:             db.ApplicationTaskQueueStatus(request.Status),
		HasApplicationType: request.ApplicationType != "",
		ApplicationType:    db.ApplicationType(request.ApplicationType),
		StartDate:          startDate,
		EndDate:            endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListTasks(ctx, db.ListTasksParams{

		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasStatus:          request.Status != "",
		Status:             db.ApplicationTaskQueueStatus(request.Status),
		HasApplicationType: request.ApplicationType != "",
		ApplicationType:    db.ApplicationType(request.ApplicationType),
		Limit:              limit,
		Offset:             (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}
	pagination.Rows = data

	return pagination, nil
}

func (s service) GetPendingTasks(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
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

	count, err := s.db.CountPendingActions(ctx, db.CountPendingActionsParams{
		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasStatus:          request.Status != "",
		Status:             request.Status,
		HasApplicationType: request.ApplicationType != "",
		ApplicationType:    db.ApplicationType(request.ApplicationType),
		StartDate:          startDate,
		EndDate:            endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListPendingActions(ctx, db.ListPendingActionsParams{
		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasStatus:          request.Status != "",
		Status:             request.Status,
		HasApplicationType: request.ApplicationType != "",
		ApplicationType:    db.ApplicationType(request.ApplicationType),
		StartDate:          startDate,
		EndDate:            endDate,
		Limit:              limit,
		Offset:             (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]PendingActionResponse, 0)

	for _, c := range data {
		res = append(res, PendingActionResponse{
			ID:                c.ID,
			ApplicationID:     c.ApplicationID,
			ApplicationStatus: c.ApplicationStatus,
			TrackingNumber:    c.TrackingNumber,
			ApprovalLevel:     c.ApprovalLevel,
			UserType:          c.UserType,
		})
	}

	pagination.Rows = res

	return pagination, nil
}

//func (s service) GetAssignedTasks(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
//	pagination := httpRequests.Pagination{}
//
//	limit := request.Limit
//	page := request.Page
//	if page < 1 {
//		return pagination, pkgError.ValidationError[any](errors.New("Page should be 1 and above "), request)
//	}
//
//	if limit < 1 {
//		return pagination, pkgError.ValidationError[any](errors.New("Limit should be 1 and above "), request)
//	}
//
//	pagination.Page = int(page)
//	pagination.Limit = int(limit)
//
//	startDate_ := request.StartDate
//	endDate_ := request.EndDate
//
//	var startDate, endDate time.Time
//	if startDate_ != "" {
//		startDate = utils.StringToTime(startDate_)
//	}
//
//	if endDate_ != "" {
//		endDate = utils.StringToTime(endDate_)
//	}
//
//	count, err := s.db.CountPendingActions(ctx, db.CountPendingActionsParams{
//		HasSearch:          request.Search != "",
//		Search:             request.Search,
//		HasStatus:          request.Status != "",
//		Status:             request.Status,
//		HasApplicationType: request.ApplicationType != "",
//		ApplicationType:    db.ApplicationType(request.ApplicationType),
//		StartDate:          startDate,
//		EndDate:            endDate,
//	})
//
//	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
//	pagination.TotalRows = count
//
//	data, err := s.db.ListAssignedTasks(ctx, db.ListAssignedTasksParams{
//		HasSearch:          request.Search != "",
//		Search:             request.Search,
//		HasStatus:          request.Status != "",
//		Status:             request.Status,
//		HasApplicationType: request.ApplicationType != "",
//		ApplicationType:    db.ApplicationType(request.ApplicationType),
//		StartDate:          startDate,
//		EndDate:            endDate,
//		Limit:              limit,
//		Offset:             (page - 1) * limit,
//	})
//
//	if err != nil {
//		return pagination, pkgError.SQLError[any](err, nil)
//	}
//
//	res := make([]TaskResponse, 0)
//
//	for _, c := range data {
//		res = append(res, TaskResponse{
//			ID:c.ID,
//			TaskID         uuid.UUID `json:"taskId"`
//			ApplicationID  uuid.UUID `json:"applicationId"`
//			TrackingNumber string    `json:"trackingNumber"`
//			ApprovalLevel  int64     `json:"approvalLevel"`
//			FromUserID     uuid.UUID `json:"fromUserId"`
//			UserID         uuid.UUID `json:"userId"`
//			Type           string    `json:"type"`
//			Status         string    `json:"status"`
//			CreatedAt      string    `json:"createdAt"`
//			UpdatedAt      string    `json:"updatedAt"`
//		})
//	}
//
//	pagination.Rows = res
//
//	return pagination, nil
//}

func (s service) GetDecision(ctx context.Context, request httpRequests.PagedRequest) (Decision, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return Decision{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}
	complaints, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return Decision{}, pkgError.ValidationError[any](err, nil)
	}
	var decision Decision
	err = json.Unmarshal(complaints.Decision.Bytes, &decision)
	if err != nil {
		return Decision{}, pkgError.ValidationError[any](err, nil)
	}
	return decision, nil
}

func (s service) GetAllTasks(ctx context.Context, request httpRequests.PagedRequest) ([]TaskResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return nil, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	dbTasks, err := s.db.ListApplicationTaskQueueByTrackingNumber(ctx, strings.TrimSpace(trackingNumber))
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	tasks := make([]TaskResponse, 0)
	for _, task := range dbTasks {
		tasks = append(tasks, TaskResponse{
			ID:             task.ID,
			TaskID:         task.ID,
			ApplicationID:  task.ApplicationID,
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
func (s service) AutoAssignApplication(ctx context.Context, request AutoAssignmentRequest) (*TaskResponse, pkgError.Error) {
	// --- validate inputs ---
	if request.ApplicationType == "" || request.ApprovalLevel == "" || request.UserType == "" {
		return nil, pkgError.ValidationError[any](errors.New("missing required fields"), request)
	}

	// --- load user ---
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return nil, pkgError.InternalError[any](fmt.Errorf("user not authenticated"), nil)
	}

	// --- begin tx ---
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return nil, pkgError.InternalError[any](fmt.Errorf("failed to start transaction"), request)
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
		return nil, pkgError.ValidationError[any](fmt.Errorf("approval level must be integer"), request)
	}

	// --- existing assigned task ---
	task, err := qtx.FindApplicationTaskQueueByUserTypeAndStatus(ctx, db.FindApplicationTaskQueueByUserTypeAndStatusParams{
		ToUserID: utils.NullUUID(user.ID()),
		Type:     request.UserType,
		Type_2:   request.ApplicationType,
		Status:   db.ApplicationTaskQueueStatusASSIGNED,
	})

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err == nil {
		// --- already assigned ---
		app, err2 := qtx.FindApplicationByID(ctx, task.ApplicationID)
		if err2 != nil {
			err = err2
			return nil, pkgError.SQLError[any](fmt.Errorf("failed to load application"), request)
		}

		// COMMIT here
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return nil, pkgError.SQLError[any](commitErr, request)
		}

		return &TaskResponse{
			ID:             task.ID,
			TaskID:         task.ID,
			ApplicationID:  task.ApplicationID,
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
		UserType:      string(request.UserType),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to load pending actions: %w", err), request)
	}

	// --- create task ---
	newTask, err := qtx.CreateApplicationTaskQueue(ctx, db.CreateApplicationTaskQueueParams{
		ToUserID:      utils.NullUUID(user.ID()),
		Type:          request.UserType,
		ApprovalLevel: approvalLevel,
		Status:        db.ApplicationTaskQueueStatusASSIGNED,
		ApplicationID: pending.ApplicationID,
	})
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	// --- delete pending action ---
	if err = qtx.DeletePendingActionsById(ctx, pending.ID); err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	// --- load application ---
	app, err := qtx.FindApplicationByID(ctx, newTask.ApplicationID)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	// COMMIT HERE
	if err = tx.Commit(ctx); err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	return &TaskResponse{
		ID:             newTask.ID,
		TaskID:         newTask.ID,
		ApplicationID:  newTask.ApplicationID,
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
func (s service) ManualAssignApplication(ctx context.Context, request ManualAssignmentRequest) (*TaskResponse, pkgError.Error) {
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return nil, pkgError.InternalError[any](fmt.Errorf("failed to start transaction"), request)
	}

	qtx := s.db.WithTx(tx)

	// rollback on error
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	actionId := utils.StringToUUID(request.ActionId)

	pendingAction, err := qtx.GetPendingActionByID(ctx, actionId)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	userId := utils.StringToUUID(request.UserId)
	newTask, err := qtx.CreateApplicationTaskQueue(ctx, db.CreateApplicationTaskQueueParams{
		ToUserID:      utils.NullUUID(userId),
		Type:          db.ApplicationTaskQueueType(pendingAction.UserType),
		ApprovalLevel: pendingAction.ApprovalLevel,
		Status:        db.ApplicationTaskQueueStatusASSIGNED,
		ApplicationID: pendingAction.ApplicationID,
	})
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	// --- delete pending action ---
	if err = qtx.DeletePendingActionsById(ctx, pendingAction.ID); err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	// --- load application ---
	app, err := qtx.FindApplicationByID(ctx, newTask.ApplicationID)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	// COMMIT HERE
	if err = tx.Commit(ctx); err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	return &TaskResponse{
		ID:             newTask.ID,
		TaskID:         newTask.ID,
		ApplicationID:  newTask.ApplicationID,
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

func (s service) ApproveTask(ctx context.Context, request ApprovalRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authenticated"), nil)
	}
	var resultErr pkgError.Error
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		} else if resultErr != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	//fetch task
	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskID))
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("task not found"), request)
	}
	if task.ToUserID.UUID != user.ID() {
		return "", pkgError.ValidationError[any](fmt.Errorf("task does not belong to user"), nil)
	}

	//check if already approved
	exists, err := qtx.ExistsApplicationTaskQueueByTaskID(ctx, db.ExistsApplicationTaskQueueByTaskIDParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if exists {
		return "", pkgError.ValidationError[any](fmt.Errorf("task already approved"), request)
	}

	// fetch application
	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	//update status under review
	if app.Status == utils.ApplicationStatusSubmitted {
		_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			ID:     app.ID,
			Status: utils.ApplicationStatusUnderReview,
		})
	}
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to update application status"), request)
	}

	//mark task as approved
	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to update task"), request)
	}

	var data pgtype.JSONB
	_ = data.Set(nil)
	if app.Type == db.ApplicationTypeCOMPLIANCE || app.Type == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT {
		var applicationId uuid.UUID
		if app.Type == db.ApplicationTypeCOMPLIANCE {
			compliance, err := qtx.GetComplianceByTrackingNumber(ctx, app.TrackingNumber)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return "", pkgError.ValidationError[any](errors.New("application with tracking number not found"), app.TrackingNumber)
				}
				return "", pkgError.SQLError[any](err, request)
			}
			applicationId = compliance.ApplicationID
		} else {
			dpia, err := qtx.GetDpiaByTrackingNumber(ctx, app.TrackingNumber)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return "", pkgError.ValidationError[any](errors.New("application with tracking number not found"), app.TrackingNumber)
				}
				return "", pkgError.SQLError[any](err, request)
			}
			applicationId = dpia.ApplicationID
		}
		for _, recommendation := range request.Recommendations {
			_, err := qtx.UpsertRecommendation(ctx, db.UpsertRecommendationParams{
				ApplicationID:  applicationId,
				Section:        recommendation.Section,
				Recommendation: recommendation.Recommendation,
				Position:       recommendation.Position,
			})
			if err != nil {
				return "", pkgError.SQLError[any](fmt.Errorf("failed to create recommendation: %w", err), nil)
			}
		}
	} else if app.Type == db.ApplicationTypeCOMPLAINT && !request.EscalateDpp {
		complaint, err := qtx.GetComplaintByApplicationID(ctx, app.ID)
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("complaint not found"), request)
		}
		decisionData, _ := json.Marshal(request.Decision)
		err = qtx.UpdateComplaintDecision(ctx, db.UpdateComplaintDecisionParams{
			ID:       complaint.ID,
			Decision: utils.ByteArrayToJsonB(decisionData),
		})
		if err != nil {
			return "", pkgError.ValidationError[ApprovalRequest](errors.New("Letter content is required for complaint approval"), request)
		}
	}
	if !request.EscalateDpp {
		_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
			ApplicationID: app.ID,
			Status:        utils.ApplicationStatusApproved,
			Type:          string(task.Type),
			Level:         task.ApprovalLevel,
			Data:          data,
			UserID:        utils.NullUUID(user.ID()),
			Description:   utils.StringToNullString(request.Comment),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to create status history"), request)
		}
	}
	if task.Type != db.ApplicationTaskQueueTypeDIRECTOR {
		if task.ApprovalLevel == 1 {
			_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
				ApplicationID: task.ApplicationID,
				ApprovalLevel: task.ApprovalLevel + 1,
				UserType:      string(task.Type),
			})
			if err != nil {
				return "", pkgError.SQLError[any](fmt.Errorf("failed to create director pending action"), request)
			}
		}
		approvedTasksCount, err := qtx.CountTasksApprovedAtLevel(ctx, db.CountTasksApprovedAtLevelParams{
			ApplicationID: app.ID,
			ApprovalLevel: 2,
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to count manager approved tasks: %w", err), request)
		}

		// Only create director pending action if all managers have approved
		if approvedTasksCount == s.getRequiredManagerApprovalCount(app.Type) {
			_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
				ApplicationID: app.ID,
				ApprovalLevel: 1,
				UserType:      string(db.ApplicationTaskQueueTypeDIRECTOR),
			})
			if err != nil {
				return "", pkgError.SQLError[any](fmt.Errorf("failed to create director task %w", err), request)
			}
		}
		err = tx.Commit(ctx)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		return app.TrackingNumber, nil
	}

	if app.Type == db.ApplicationTypeCOMPLIANCE {
		resultErr = s.approveCompliance(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeCOMPLAINT {
		resultErr = s.approveComplaint(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeBREACH {
		resultErr = s.approveBreach(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeREGISTRATION || app.Type == db.ApplicationTypeRENEWAL || app.Type == db.ApplicationTypeCHANGEOFPARTICULARS {
		resultErr = s.approveRegistration(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeREMEDIALACTIONPLAN {
		resultErr = s.approveRemedialActionPlan(ctx, qtx, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeDEREGISTRATION {
		resultErr = s.approveDeRegistration(ctx, qtx, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT {
		resultErr = s.approveDpia(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeDOCUMENTCERTIFICATION {
		resultErr = s.approveDocumentCertification(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeADEQUACYASSESSMENT {
		resultErr = s.approveAdequacyAssessment(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeAUDITS {
		resultErr = s.approveAudit(ctx, qtx, user, app, request)
		if resultErr != nil {
			return "", resultErr
		}
	} else {
		return "", pkgError.ValidationError[ApprovalRequest](fmt.Errorf("unknown application type %s", app.Type), request)
	}
	err = tx.Commit(ctx)
	fmt.Println("COMMITTING TRANSACTION")
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return app.TrackingNumber, nil

}

func (s service) QueryApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error) {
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

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskID))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if task.ToUserID.UUID != user.ID() {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task does not belong to user"), nil)
	}
	if task.Status != db.ApplicationTaskQueueStatusASSIGNED {
		return "", pkgError.ValidationError[any](fmt.Errorf("task is not ASSIGNED"), nil)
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

	data, err := json.Marshal(request.Sections)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusQueried,
		Type:          string(task.Type),
		Data:          utils.ByteArrayToJsonB(data),
		UserID:        task.ToUserID,
		Level:         task.ApprovalLevel,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	var email, phone, notificationTemplate string

	if app.Type == db.ApplicationTypeREGISTRATION || app.Type == db.ApplicationTypeRENEWAL || app.Type == db.ApplicationTypeCHANGEOFPARTICULARS {
		registration, err := qtx.GetRegistrationByApplicationID(ctx, app.ID)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		email = registration.Email
		phone = registration.Phone
		notificationTemplate = external.TemplateRegistrationQueried
	} else if app.Type == db.ApplicationTypeCOMPLIANCE {
		compliance, err := qtx.GetComplianceByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		notificationTemplate = external.TemplateComplianceQueried
		email = compliance.Email
		phone = compliance.Phone
	} else if app.Type == db.ApplicationTypeBREACH {
		breach, err := qtx.GetBreachByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		notificationTemplate = external.TemplateBreachQueried
		email = breach.Email
		phone = breach.Phone
	} else if app.Type == db.ApplicationTypeREMEDIALACTIONPLAN {
		rap, err := qtx.GetRemedialActionPlanByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		notificationTemplate = external.TemplateRemedialActionPlanQueried
		email = rap.Email
		phone = rap.Phone
	} else if app.Type == db.ApplicationTypeCOMPLAINT {
		complaint, err := qtx.GetComplaintByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		person, err := qtx.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("unable to load complainant details"), request)
		}
		notificationTemplate = external.TemplateComplaintQueried
		email = person.EmailAddress
		phone = person.PhoneNumber
	} else if app.Type == db.ApplicationTypeDEREGISTRATION {
		dr, err := qtx.GetDeRegistrationByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		notificationTemplate = external.TemplateDeRegistrationQueried
		email = dr.ApplicantEmail
		phone = dr.ApplicantPhone

	} else if app.Type == db.ApplicationTypeDOCUMENTCERTIFICATION {
		dr, err := qtx.GetCertificationByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		notificationTemplate = external.TemplateCertificationQueried
		email = dr.ApplicantEmail
		phone = dr.ApplicantPhone

	} else if app.Type == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT {
		dr, err := qtx.GetDpiaFullByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		notificationTemplate = external.TemplateDpiaQueried
		email = dr.Email
		phone = dr.Phone

	} else if app.Type == db.ApplicationTypeADEQUACYASSESSMENT {
		dr, err := qtx.GetAdequacyAssessmentFullByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		notificationTemplate = external.TemplateAdequacyAssessmentQueried
		email = dr.Email
		phone = dr.Phone

	} else {
		return "", pkgError.ValidationError[any](fmt.Errorf("unknown application type %s", app.Type), request)
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: notificationTemplate,
		Recipients: []external.Recipient{{
			Email: email,
			Phone: utils.FormatUgandanNumber(phone),
		}},
		Data: map[string]any{
			"trackingNo": app.TrackingNumber,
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

func (s service) GetQueryResponse(ctx context.Context, request httpRequests.PagedRequest) ([]QueryResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return []QueryResponse{}, pkgError.ValidationError[any](errors.New("No tracking number provided"), request)
	}
	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return []QueryResponse{}, pkgError.SQLError[any](err, request)
	}
	var data []db.ApplicationStatus
	data, err = s.db.ListApplicationStatusByIDAndStatus(ctx, db.ListApplicationStatusByIDAndStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusQueried,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]QueryResponse, 0), nil
		}

		return nil, pkgError.SQLError[any](err, nil)
	}

	response := make([]QueryResponse, 0)
	for _, d := range data {
		var data []Section
		if err := json.Unmarshal(d.Data.Bytes, &data); err != nil {
			return nil, pkgError.ValidationError[any](err, "Failed to convert data")
		}
		response = append(response, QueryResponse{
			ID:            d.ID,
			ApplicationID: d.ApplicationID,
			Status:        d.Status,
			UserID:        d.UserID,
			Type:          d.Type,
			Comment:       d.Description.String,
			Sections:      data,
			CreatedAt:     d.CreatedAt.Format(time.DateOnly),
		})
	}

	return response, nil
}

func (s service) GetLatestQueryResponse(ctx context.Context, request httpRequests.PagedRequest) (QueryResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return QueryResponse{}, pkgError.ValidationError[any](errors.New("No tracking number provided"), request)
	}
	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return QueryResponse{}, pkgError.SQLError[any](err, request)
	}

	d, err := s.db.GetLastEntryByApplicationId(ctx, app.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return QueryResponse{}, nil
		}

		return QueryResponse{}, pkgError.SQLError[any](err, nil)
	}
	var data []Section
	if err := json.Unmarshal(d.Data.Bytes, &data); err != nil {
		return QueryResponse{}, pkgError.ValidationError[any](err, "Failed to convert data")
	}

	return QueryResponse{
		ID:            d.ID,
		ApplicationID: d.ApplicationID,
		Status:        d.Status,
		UserID:        d.UserID,
		Type:          d.Type,
		Comment:       d.Description.String,
		Sections:      data,
		CreatedAt:     d.CreatedAt.Format(time.DateOnly),
	}, nil
}

func (s service) approveBreach(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	if request.EscalateDpp {
		return s.escalateToDpp(ctx, qtx, app, request)
	}
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("missing director signature"), request)
	}

	breach, err := s.db.GetBreachByApplicationID(ctx, app.ID)
	if err != nil {
		return pkgError.SQLError[any](errors.New("breach not found"), request)
	}

	//details, err := s.db.GetBreachDetailsByBreachID(ctx, breach.ID)
	//if err != nil {
	//	return pkgError.SQLError[any](errors.New("breach details not found"), request)
	//}

	registry, err := s.db.GetRegistryEntityById(ctx, breach.RegistryID)
	if err != nil {
		return pkgError.SQLError[any](errors.New("registry not found"), request)
	}
	approvedAt := time.Now()

	//{
	//	"Organization": {
	//	"Name": "National Social Security Fund (NSSF)",
	//		"Type": "quasi-government agency.",
	//		"SectorOfBusiness": "responsible for the collection, safekeeping, responsible investment, and distribution of retirement funds from employees of the private sector in Uganda who are not covered by the Government Retirement Scheme.",
	//		"RegulatorName": "National Social Security Fund Act (As Amended)",
	//		"RegistrationNumber": "PDPO-202111-0001"
	//},
	//	"ReportDate": "March 22, 2024",
	//	"Breach": {
	//	"Date": "5th May 2024",
	//		"Description": "a weekly large cash return report for Financial Intelligence Authority was mistakenly sent to UAP Old Mutual via their customer service email (clientrelationssufs@uap-group.com)",
	//		"AffectedSubjectsCount": "391",
	//		"DataExposed": "customer name, NSSF number, benefit amount paid and voluntary amount paid by the customer for all payouts above Twenty (20) million Ugandan shillings"
	//},
	//	"Investigation": {
	//	"Summary": "A representative from NSSF contacted PDPO to officially report a data security breach they had discovered. According to Regulation 33(2) of the Data Protection and Privacy Regulations 2021, the notification of data security breaches must be submitted using Form 7. Following our guidance, they completed Form 7 to provide additional details about the incident and sent it to breachreport@pdpo.go.ug. The form serves as a comprehensive method to document and communicate specific details of the breach."
	//},
	//	"ImpactAssessment": {
	//	"Intro": "Following the receipt of the data security breach notification, the Personal Data Protection decided to carry out an impact assessment of the reported breach on the affected data subjects.",
	//		"Risk": {
	//		"Level": "maximum",
	//			"Reason": "it’s extremely easy to identify people using the exposed data and the data contains financial information which is a special category of personal data",
	//			"Description": "The disclosure posed a maximum risk to the data subjects since its extremely easy to identify people using the exposed data and the data contains financial information which is a special category of personal data."
	//	},
	//	"Harm": {
	//		"Level": "negligible",
	//			"Mitigation": "promptly initiated a recall of the personal data copies that were sent to an unauthorized individual at UAP Old Mutual"
	//	},
	//	"Consequences": "No potential consequences are anticipated as both the email and the leaked records have been deleted from the UAP database and email systems."
	//},
	//	"Findings": {
	//	"BreachDetails": "As a result of the data security breach, sensitive/special personal data of data subjects was exposed to an unauthorized party. The disclosed information includes customer names, NSSF numbers, and financial details such as the benefits paid amount and voluntary amount paid by the customer. This breach compromises the privacy and confidentiality of the affected individuals' personal information.",
	//		"Cause": "It was determined that an employee of NSSF accidentally sent an email containing sensitive/special personal data to two unauthorized recipients at UAP Old Mutual instead of the intended recipient at Financial Intelligence Authority.",
	//		"ActionsIntro": "Two successful actions were executed by the NSSF team:",
	//		"ActionsTaken": [
	//"Firstly, they initiated the recall of the email sent to one of the recipients, thereby preventing access to the email's contents.",
	//"Secondly, they held a meeting with the Head of the IT department at UAP Old Mutual to ensure the permanent deletion of the email from the server containing the email database. A confirmation of this action was subsequently sent to them via email."
	//],
	//"DataSubjectNotification": "The affected data subjects were not informed because swift measures were taken to delete the data from UAP Old Mutual’s computer systems. The prompt action ensured that the data was removed before any unauthorized access or dissemination could occur, thus mitigating potential risks to the affected individuals."
	//},
	//"Conclusion": {
	//"Text": "In light of these findings, PDPO intends not to pursue any enforcement action since the data security breach happened as a result of human error. NSSF as the data controller and Data Collector reported the data security breach within regulatory time and promptly initiated a recall of the personal data copies that were sent to an unauthorized individual at UAP Old Mutual to remedy the situation. NSSF further worked with the IT Department at UAP Old Mutual to ensure that any copies of the data are deleted from the IT systems at UAP Old Mutual. The PDPO prioritizes data protection and expects organizations to implement robust safeguards for personal data. We will continue to monitor National Social Security Fund's compliance with the Data Protection and Privacy Act and its Regulations."
	//},
	//"Recommendations": [
	//"Initiate communication with UAP Old Mutual Limited and formally request access to their system logs to verify whether the files were erased.",
	//"Adopt a policy of password protecting all documents containing personal data prior to dissemination to recipients external to the organization. This measure serves to enhance data security and confidentiality, mitigating the risk of unauthorized access or breaches. The password and data files should be shared using different communication channels to create a layer of added security.",
	//"Enhance employee awareness on data protection and privacy by conducting regular training sessions. These sessions can cover topics such as the importance of safeguarding personal data, the risks associated with data security breaches, and the legal implications of mishandling sensitive information.",
	//"Integrate the systems of NSSF and FIA to establish a centralized repository for secure data storage and access. This will reduce the risk of errors associated with manual transfers."
	//]
	//}

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx,
		"BREACH_INVESTIGATION_REPORT",
		app.TrackingNumber,
		map[string]any{
			"ApprovedAt": approvedAt.Format(time.DateTime),
			"ReportDate": approvedAt.Format(time.DateOnly),
			"Organization": map[string]string{
				"Name":               utils.SQLNullStringToString(breach.Name),
				"Phone":              utils.SQLNullStringToString(breach.Phone),
				"Email":              utils.SQLNullStringToString(breach.Email),
				"Type":               registry.Name,
				"RegulatorName":      registry.RegulatorName,
				"SectorOfBusiness":   registry.Classification,
				"RegistrationNumber": registry.RegistrationNumber,
			},

			"SignatorySignature": fmt.Sprintf(
				"%s/storage/preview?fileName=%s",
				s.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)
	if err != nil {
		return pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request)
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateBreachReviewed,
		Recipients: []external.Recipient{{
			Name:  utils.SQLNullStringToString(breach.Name),
			Email: utils.SQLNullStringToString(breach.Email),
			Phone: utils.FormatUgandanNumber(utils.SQLNullStringToString(breach.Phone)),
		}},
		Data: map[string]any{
			"name": utils.SQLNullStringToString(breach.Name),
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName),
		},
	})
	if err != nil {
		return pkgError.InternalError[any](err, request)
	}
	return nil
}

func (s service) escalateToDpp(ctx context.Context, qtx *db.Queries, app db.Application, request ApprovalRequest) pkgError.Error {
	_, err := qtx.CreateInvestigation(ctx, db.CreateInvestigationParams{
		ApplicationID: app.ID,
		Comment:       utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to create investigation"), request)
	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusEscalatedToDpp,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request)
	}
	return nil
}
func (s service) approveComplaint(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	// Load signature
	if request.EscalateDpp {
		return s.escalateToDpp(ctx, qtx, app, request)
	}
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("missing director signature"), request)
	}

	// Fetch complaint
	complaint, err := qtx.GetComplaintByApplicationID(ctx, app.ID)
	if err != nil {
		return pkgError.SQLError[any](errors.New("complaint not found"), request)
	}

	// Fetch person making complaint
	person, err := qtx.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to load complainant details"), request)
	}

	approvalTime := time.Now()
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx,
		"COMPLAINTS_DECISION",
		app.TrackingNumber,
		map[string]any{
			"Cover": map[string]string{
				"Ref":            app.TrackingNumber,
				"Date":           approvalTime.Format("2nd January 2006"),
				"Recipient":      complaint.OrganizationName,
				"AddressLine1":   utils.SQLNullStringToString(complaint.OrganizationAddress),
				"AddressLine2":   utils.SQLNullStringToString(complaint.OrganizationAddress),
				"Complainant":    fmt.Sprintf("%s %s", person.FirstName, person.LastName),
				"Respondent":     complaint.OrganizationName,
				"SignatoryName":  user.FirstName,
				"SignatoryTitle": "National Director",
				"CopyTo":         ComplaintCopyToList,
			},
			"Decision": map[string]any{
				"ComplaintNumber":   app.TrackingNumber,
				"Complainants":      []string{fmt.Sprintf("%s %s", person.FirstName, person.LastName)},
				"ComplainantsCount": "one",
				"Respondent":        complaint.OrganizationName,
				"ComplaintDate":     complaint.CreatedAt,
				"BackgroundFacts":   request.Decision.BackgroundFacts,
				"Issues":            request.Decision.Issues,
				"ResolvedIssues":    request.Decision.ResolvedIssues,
				"Declarations":      request.Decision.Declarations,
				"Orders":            request.Decision.Orders,
				"AppealRights":      ComplaintAppealRights,
				"DecisionDate":      approvalTime.Format("2"),
				"DecisionMonth":     approvalTime.Format("January"),
				"DecisionYear":      approvalTime.Format("2006"),
				"SignatoryName":     user.FirstName,
				"SignatoryTitle":    "National Director",
			},
			"SignatorySignature": fmt.Sprintf(
				"%s/storage/preview?fileName=%s",
				s.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)

	if err != nil {
		return pkgError.ValidationError[any](err, request)
	}

	err = qtx.UpdateComplaintDecisionFileName(ctx, db.UpdateComplaintDecisionFileNameParams{
		ID:               complaint.ID,
		DecisionFilename: utils.StringToNullString(fileName),
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to update complaint decision file"), request)
	}
	decision, err := json.Marshal(request.Decision)
	if err != nil {
		return pkgError.ValidationError[any](err, request)
	}

	err = qtx.UpdateComplaintDecision(ctx, db.UpdateComplaintDecisionParams{
		ID:       complaint.ID,
		Decision: utils.ByteArrayToJsonB(decision),
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to update complaint decision"), request)
	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request)
	}

	_ = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplaintReviewed,
		Recipients: []external.Recipient{{
			Name:  fmt.Sprintf("%s %s", person.FirstName, person.LastName),
			Email: person.EmailAddress,
			Phone: utils.FormatUgandanNumber(person.PhoneNumber),
		}},
		Data: map[string]any{
			"name": fmt.Sprintf("%s %s", person.FirstName, person.LastName),
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName),
		},
	})

	return nil
}

func (s service) approveCompliance(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("no signature configured for you"), nil)
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil)
	}

	// Get compliance data
	compliance, err := qtx.GetComplianceByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("compliance with tracking number not found"), app.TrackingNumber)
		}
		return pkgError.SQLError[any](err, request)
	}

	dbRecommendations, err := s.db.ListRecommendations(ctx, compliance.ID)
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}
	recommendations := make([]Recommendation, 0)
	for _, recommendation := range dbRecommendations {
		recommendations = append(recommendations, Recommendation{
			ID:             recommendation.ID.String(),
			Section:        recommendation.Section,
			Recommendation: recommendation.Recommendation,
			Position:       recommendation.Position,
		})
	}
	sort.SliceStable(recommendations, func(i, j int) bool {
		return recommendations[i].Position < recommendations[j].Position
	})

	// Generate document
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "COMPLIANCE_REPORT", app.TrackingNumber, map[string]interface{}{
		"Cover": map[string]interface{}{
			"Address":     compliance.StreetAddress,
			"CompanyName": compliance.Name,
			"Date":        compliance.ApplicationCreatedAt.Format(time.DateOnly),
			"Ref":         compliance.RegistrationNumber,
		},
		"FinancialYear":      compliance.ReportYear,
		"OrganizationName":   compliance.Name,
		"Sections":           recommendations,
		"SignatoryName":      user.FirstName,
		"SignatorySignature": fmt.Sprintf("%s/storage/preview?fileName=%s", s.config.App.Docfy.BaseUrl, signature.FileName),
	})

	if err != nil {
		return pkgError.ValidationError[any](fmt.Errorf("failed to generate document: %w", err), request)
	}

	// Update compliance with generated file
	_, err = qtx.UpdateComplianceFileName(ctx, db.UpdateComplianceFileNameParams{
		ID:       compliance.ID,
		Filename: utils.StringToNullString(fileName),
	})
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}

	// Final approval status update
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     compliance.ApplicationID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status: %w", err), request)
	}

	err = s.notificationClient.Send(context.Background(), external.NotificationPayload{
		Template: external.TemplateComplianceReviewed,
		Recipients: []external.Recipient{{
			Name:  compliance.Name,
			Email: compliance.Email,
			Phone: utils.FormatUgandanNumber(compliance.Phone),
		}},
		Data: map[string]any{
			"name": compliance.Name,
		},
		Attachments: []string{fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName)},
	})
	if err != nil {
		return pkgError.InternalError[any](err, request)
	}

	return nil
}

func (s service) approveDpia(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("no signature configured for you"), nil)
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil)
	}

	dpia, err := qtx.GetDpiaFullByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("dpia with tracking number not found"), app.TrackingNumber)
		}
		return pkgError.SQLError[any](err, request)
	}

	dbRecommendations, err := s.db.ListRecommendations(ctx, dpia.ApplicationID)
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}
	recommendations := make([]Recommendation, 0)
	for _, recommendation := range dbRecommendations {
		recommendations = append(recommendations, Recommendation{
			ID:             recommendation.ID.String(),
			Section:        recommendation.Section,
			Recommendation: recommendation.Recommendation,
			Position:       recommendation.Position,
		})
	}
	sort.SliceStable(recommendations, func(i, j int) bool {
		return recommendations[i].Position < recommendations[j].Position
	})

	// Generate document
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "DATA_PROTECTION_AND_IMPACT_ASSESSMENT_REPORT", app.TrackingNumber, map[string]interface{}{
		"Cover": map[string]interface{}{
			"Address":     dpia.StreetAddress,
			"CompanyName": dpia.Name,
			"Date":        dpia.ApplicationCreatedAt.Format(time.DateOnly),
			"Ref":         dpia.RegistrationNumber,
		},
		"OrganizationName":   dpia.Name,
		"Sections":           recommendations,
		"SignatoryName":      user.FirstName,
		"SignatorySignature": fmt.Sprintf("%s/storage/preview?fileName=%s", s.config.App.Docfy.BaseUrl, signature.FileName),
	})
	if err != nil {
		return pkgError.ValidationError[any](fmt.Errorf("failed to generate document: %w", err), request)
	}

	// Final approval status update
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     dpia.ApplicationID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status: %w", err), request)
	}

	err = s.notificationClient.Send(context.Background(), external.NotificationPayload{
		Template: external.TemplateDpiaReviewed,
		Recipients: []external.Recipient{{
			Name:  dpia.Name,
			Email: dpia.Email,
			Phone: utils.FormatUgandanNumber(dpia.Phone),
		}},
		Data: map[string]any{
			"name":       dpia.Name,
			"trackingNo": dpia.TrackingNumber,
		},
		Attachments: []string{fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName)},
	})
	if err != nil {
		return pkgError.InternalError[any](err, request)
	}

	return nil
}

func (s service) approveDeRegistration(ctx context.Context, qtx *db.Queries, app db.Application, request ApprovalRequest) pkgError.Error {
	dr, err := s.db.GetDeRegistrationByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("DeRegistration not found"), app.TrackingNumber)
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get DeRegistration: %w", err), request)
	}

	// Update application status to reviewed (final approval)
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusApproved,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status to approved: %w", err), request)
	}

	_, err = qtx.UpdateRegistryStatus(ctx, db.UpdateRegistryStatusParams{
		ID:     dr.RegistryID,
		Status: db.RegistryStatusDEREGISTERED,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to deregister registry: %w", err), request)
	}
	// Send notification outside of transaction
	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateDeRegistrationApproved,
		Recipients: []external.Recipient{{
			Name:  dr.Name,
			Email: dr.Email,
			Phone: utils.FormatUgandanNumber(dr.Phone),
		}},
		Data: map[string]any{
			"name":           dr.Name,
			"trackingNumber": app.TrackingNumber,
		},
	})
	if err != nil {
		// Log but don't fail the approval if notification fails
		fmt.Printf("Failed to send notification: %v\n", err)
	}

	return nil

}

func (s service) approveRegistration(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("No signature configured for you! "), nil)
		}

		return pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil)
	}

	// Get registration first and check for errors

	registration, err := s.db.GetRegistrationByApplicationID(ctx, app.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.Errorf("registration with %s not found", app.ID.String()), request)
		}
		return pkgError.SQLError[any](err, request)
	}

	startDate := time.Now()

	var (
		registryID         uuid.UUID
		userID             uuid.UUID
		RegistrationNumber string
	)
	name := registration.Name.(string)

	notificationTemplate := external.TemplateRegistrationApproved

	if app.Type == db.ApplicationTypeREGISTRATION {
		account, err := qtx.GetAccountByApplicationID(ctx, registration.ApplicationID)
		if err != nil {
			return pkgError.SQLError[any](err, request) // ADD ERROR HANDLING
		}
		registry, err := qtx.CreateRegistry(ctx, db.CreateRegistryParams{
			ApplicationID:        registration.ApplicationID,
			UserID:               account.UserID,
			Type:                 registration.Type,
			Status:               db.RegistryStatusREGISTERED,
			Name:                 name,
			Email:                registration.Email,
			Phone:                utils.FormatUgandanNumber(registration.Phone),
			ClassificationID:     registration.ClassificationID.UUID,
			PrimaryRegulatorID:   registration.PrimaryRegulatorID.UUID,
			SecondaryRegulatorID: registration.SecondaryRegulatorID,
			NationalityID:        registration.NationalityID,
			IsBanking:            registration.IsBanking,
			VillageID:            registration.VillageID.UUID,
			StreetAddress:        registration.StreetAddress,
			Category:             registration.Category,
			NatureOfBusinessID:   registration.NatureOfBusinessID,
			CommencementDate:     startDate,
			DateOfEffect:         startDate,
		})
		registryID = registry.ID
		userID = registry.UserID
		RegistrationNumber = registry.RegistrationNumber

		if err != nil {
			return pkgError.SQLError[any](err, request)
		}

	} else {
		if app.Type == db.ApplicationTypeCHANGEOFPARTICULARS {
			notificationTemplate = external.TemplateChangeOfParticularsApproved

		} else {
			notificationTemplate = external.TemplateRenewalApproved
		}
		dbRegistry, err := qtx.GetRegistryEntityByUserId(ctx, app.UserID.UUID)
		if err != nil {
			return pkgError.SQLError[any](errors.New("Failed to find registry by user id"), request)
		}
		last, err := qtx.GetLastCertificateByRegistryID(ctx, dbRegistry.ID)
		if err != nil {
			return pkgError.SQLError[any](err, request)
		}

		changes, err := s.GetChangesMade(ctx, qtx, last, registration)
		if err != nil {
			return pkgError.SQLError[any](err, request)
		}

		changesJson, err := json.Marshal(changes)
		if err != nil {
			return pkgError.ValidationError[any](err, request)
		}
		_, err = qtx.CreateChangeMade(ctx, db.CreateChangeMadeParams{
			RegistryID:    dbRegistry.ID,
			ApplicationID: app.ID,
			Changes:       utils.ByteArrayToJsonB(changesJson),
		})
		if err != nil {
			return pkgError.SQLError[any](err, request)
		}

		registry, err := qtx.UpdateRegistryByID(ctx, db.UpdateRegistryByIDParams{
			ApplicationID:        app.ID,
			Status:               db.RegistryStatusREGISTERED,
			Name:                 name,
			Email:                registration.Email,
			Phone:                utils.FormatUgandanNumber(registration.Phone),
			ClassificationID:     registration.ClassificationID.UUID,
			PrimaryRegulatorID:   registration.PrimaryRegulatorID.UUID,
			SecondaryRegulatorID: registration.SecondaryRegulatorID,
			NationalityID:        registration.NationalityID,
			IsBanking:            registration.IsBanking,
			VillageID:            registration.VillageID.UUID,
			StreetAddress:        registration.StreetAddress,
			Category:             registration.Category,
			NatureOfBusinessID:   registration.NatureOfBusinessID,
			ID:                   dbRegistry.ID,
		})
		registryID = registry.ID
		userID = registry.UserID
		RegistrationNumber = registry.RegistrationNumber

		if err != nil {
			return pkgError.SQLError[any](err, request)
		}
		startDate = last.ExpiryDate
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusApproved,
	})
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}
	// Create license record
	license, err := qtx.CreateCertificate(ctx, db.CreateCertificateParams{
		ApplicationID: app.ID,
		UserID:        userID,
		RegistryID:    registryID,
		IssueDate:     startDate,
		ExpiryDate:    startDate.AddDate(1, 0, -1),
	})

	if err != nil {
		return pkgError.SQLError[any](err, request)
	}
	categories, err := utils.JSONBToStringSlice(registration.Category)
	if err != nil {
		return pkgError.ValidationError[any](err, request)
	}

	// Generate certificate with dynamic data
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "CERTIFICATE_OF_REGISTRATION", RegistrationNumber, map[string]interface{}{
		"data": map[string]interface{}{
			"img":         fmt.Sprintf("%s/storage/preview?fileName=%s", s.config.App.Docfy.BaseUrl, signature.FileName),
			"actName":     "Data Protection and Privacy Act, 2019",
			"companyName": registration.Name,
			"issueDate": map[string]interface{}{
				"day":     fmt.Sprintf("%d", startDate.Day()),
				"month":   startDate.Month().String(),
				"ordinal": utils.GetDayOrdinal(startDate.Day()),
				"year":    fmt.Sprintf("%d", startDate.Year()),
			},

			"registrationNumber": RegistrationNumber,
			"registrationType":   strings.Join(categories, " / "),
			"signatoryTitle":     "National Personal Data Protection Director",
			"validityPeriod":     "twelve months",
		},
		"description": fmt.Sprintf("Data Protection and Privacy Act Certificate for %s", name),
		"folderName":  fmt.Sprintf("PDPO-%s-%d", startDate.Month().String(), startDate.Year()),
		"formNo":      "4",
		"meta": map[string]interface{}{
			"certificateType": "Data Protection Registration",
			"year":            fmt.Sprintf("%d", startDate.Year()),
		},
		"regulationNo": "19(2)",
		"trackingNo":   app.TrackingNumber,
	})
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}

	newFileName := fmt.Sprintf("signed_%s", fileName)
	fileName, err = s.docfyService.SignDocument(ctx, external.SignDocumentRequest{
		FileKey:      fileName,
		FileName:     newFileName,
		ResponseType: "json",
		PropertyItems: []external.PropertyItem{
			{
				Type:        "qr",
				PropertyKey: fmt.Sprintf("%s/storage/preview/%s", s.config.App.Docfy.BaseUrl, newFileName),
				Position:    "TopRight",
				Size:        5},
		}})
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}

	_, err = qtx.UpdateCertificateFileName(ctx, db.UpdateCertificateFileNameParams{
		Filename: utils.StringToNullString(newFileName),
		ID:       license.ID,
	})
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: notificationTemplate,
		Recipients: []external.Recipient{{
			Name:  name,
			Email: registration.Email,
			Phone: utils.FormatUgandanNumber(registration.Phone),
		}},
		Data: map[string]any{
			"name":               name,
			"registrationNumber": RegistrationNumber,
		},
		Attachments: []string{fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName)},
	})
	if err != nil {
		return pkgError.SQLError[any](err, request)
	}
	return nil
}

func (s service) approveRemedialActionPlan(ctx context.Context, qtx *db.Queries, app db.Application, request ApprovalRequest) pkgError.Error {
	rap, err := s.db.GetRemedialActionPlanByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("remedial action plan not found"), app.TrackingNumber)

		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get remedial action plan: %w", err), request)
	}

	// Update application status to reviewed (final approval)
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status to reviewed: %w", err), request)
	}

	// Send notification outside of transaction
	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateRemedialActionPlanReviewed,
		Recipients: []external.Recipient{{
			Name:  rap.Name,
			Email: rap.Email,
			Phone: utils.FormatUgandanNumber(rap.Phone),
		}},
		Data: map[string]any{
			"name":           rap.Name,
			"trackingNumber": app.TrackingNumber,
		},
	})
	if err != nil {
		// Log but don't fail the approval if notification fails
		fmt.Printf("Failed to send notification: %v\n", err)
	}

	return nil

}

func (s service) RespondQuery(ctx context.Context, request QueryResponseRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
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

			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	app, err := qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	if app.Status != utils.ApplicationStatusQueried {
		return "", pkgError.ValidationError[any](fmt.Errorf("application is not in queried status"), request)
	}

	newApplicationStatus := utils.ApplicationStatusSubmitted

	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	lastStatus, err := qtx.GetLastSubmittedApplicationStatusByApplicationId(ctx, app.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Failed to find last application status: "+err.Error()), request)
	}
	queriedTasks, err := qtx.FindQueriedTasksForApplication(ctx, db.FindQueriedTasksForApplicationParams{
		ApplicationID: app.ID,
		CreatedAt:     lastStatus.CreatedAt,
	},
	)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	for _, queried := range queriedTasks {
		_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
			ApplicationID: app.ID,
			ApprovalLevel: queried.ApprovalLevel,
			UserType:      string(queried.Type),
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Creating pending actions error: "+err.Error()), request)
		}

	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: newApplicationStatus,
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Updating status error: "+err.Error()), request)
	}
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        newApplicationStatus,
		Type:          "USER",
		Level:         1,
		UserID:        utils.NullUUID(user.ID()),
		Data:          data,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Creating reg status error: "+err.Error()), request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil

}

func (s service) RespondQueryAnonymous(ctx context.Context, request QueryResponseRequest) (string, pkgError.Error) {
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to start transaction "), request)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {

			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	app, err := qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	if app.Status != utils.ApplicationStatusQueried {
		return "", pkgError.ValidationError[any](fmt.Errorf("application is not in queried status"), request)
	}

	newApplicationStatus := utils.ApplicationStatusSubmitted

	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	lastStatus, err := qtx.GetLastSubmittedApplicationStatusByApplicationId(ctx, app.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Failed to find last application status: "+err.Error()), request)
	}
	queriedTasks, err := qtx.FindQueriedTasksForApplication(ctx, db.FindQueriedTasksForApplicationParams{
		ApplicationID: app.ID,
		CreatedAt:     lastStatus.CreatedAt,
	},
	)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	for _, queried := range queriedTasks {
		_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
			ApplicationID: app.ID,
			ApprovalLevel: queried.ApprovalLevel,
			UserType:      string(queried.Type),
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Creating pending actions error: "+err.Error()), request)
		}

	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: newApplicationStatus,
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Updating status error: "+err.Error()), request)
	}
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        newApplicationStatus,
		Type:          "USER",
		Level:         1,
		Data:          data,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Creating reg status error: "+err.Error()), request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetRecommendations(ctx context.Context, request httpRequests.PagedRequest) ([]Recommendation, pkgError.Error) {
	// Get registration first and check for errors
	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []Recommendation{}, pkgError.ValidationError[any](errors.New("application not found"), request.TrackingNumber)
		}
		return []Recommendation{}, pkgError.SQLError[any](err, request)
	}

	dbRecommendations, err := s.db.ListRecommendations(ctx, app.ID)
	recommendations := make([]Recommendation, 0)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return recommendations, nil
		}
		return []Recommendation{}, pkgError.SQLError[any](err, request)

	}
	for _, recommendation := range dbRecommendations {
		recommendations = append(recommendations, Recommendation{
			ID:             recommendation.ID.String(),
			Section:        recommendation.Section,
			Recommendation: recommendation.Recommendation,
			Position:       recommendation.Position,
		})
	}
	sort.SliceStable(recommendations, func(i, j int) bool {
		return recommendations[i].Position < recommendations[j].Position
	})
	return recommendations, nil
}

func (s service) getRequiredManagerApprovalCount(applicationType db.ApplicationType) int64 {
	if applicationType == db.ApplicationTypeRENEWAL ||
		applicationType == db.ApplicationTypeREGISTRATION ||
		applicationType == db.ApplicationTypeDEREGISTRATION ||
		applicationType == db.ApplicationTypeDOCUMENTCERTIFICATION ||
		applicationType == db.ApplicationTypeCHANGEOFPARTICULARS ||
		applicationType == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT ||
		applicationType == db.ApplicationTypeBREACH {
		return 2
	}

	if applicationType == db.ApplicationTypeCOMPLIANCE ||
		applicationType == db.ApplicationTypeREMEDIALACTIONPLAN {
		return 3
	}

	if applicationType == db.ApplicationTypeCOMPLAINT || applicationType == db.ApplicationTypeADEQUACYASSESSMENT || applicationType == db.ApplicationTypeAUDITS {
		return 1
	}

	return 0
}

func (s service) GetChangesMade(ctx context.Context, qtx *db.Queries, lastCertificate db.GetLastCertificateByRegistryIDRow, registration db.GetRegistrationByApplicationIDRow) (utils.SectionsChangesMade, error) {
	introSection := utils.SectionChangeMade{
		Section: "INTRODUCTION",
		Changes: []utils.ChangeMade{},
	}

	oldRegistration, err := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to get registration by application id (changes)")
	}

	// FIX 1: Better null-safe comparison for UUIDs
	compareUUID := func(oldUUID, newUUID uuid.NullUUID) bool {
		if !oldUUID.Valid && !newUUID.Valid {
			return true // both are null
		}
		if oldUUID.Valid != newUUID.Valid {
			return false // one is null, other is not
		}
		return oldUUID.UUID == newUUID.UUID
	}

	// Registration comparisons (unchanged except for UUID comparisons)
	if oldRegistration.Type != registration.Type {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "Type",
			OldValue:  oldRegistration.Type,
			NewValue:  registration.Type,
		})
	}
	if oldRegistration.Email != registration.Email {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "Email",
			OldValue:  oldRegistration.Email,
			NewValue:  registration.Email,
		})
	}
	if oldRegistration.Phone != registration.Phone {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "Phone",
			OldValue:  oldRegistration.Phone,
			NewValue:  registration.Phone,
		})
	}

	// FIX 2: Use the null-safe comparison function
	if !compareUUID(oldRegistration.ClassificationID, registration.ClassificationID) {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "Classification",
			OldValue:  oldRegistration.Classification,
			NewValue:  registration.Classification,
		})
	}

	if oldRegistration.PrimaryRegulatorID != registration.PrimaryRegulatorID {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "PrimaryRegulator",
			OldValue:  oldRegistration.PrimaryRegulatorName,
			NewValue:  registration.PrimaryRegulatorName,
		})
	}
	if oldRegistration.IsBanking != registration.IsBanking {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "IsBanking",
			OldValue:  oldRegistration.IsBanking,
			NewValue:  registration.IsBanking,
		})
	}
	if oldRegistration.VillageID.UUID != registration.VillageID.UUID {
		oldVillage, err := qtx.GetAdminUnitByID(ctx, oldRegistration.VillageID.UUID)
		if err != nil {
			return utils.SectionsChangesMade{}, err
		}
		village, err := qtx.GetAdminUnitByID(ctx, registration.VillageID.UUID)
		if err != nil {
			return utils.SectionsChangesMade{}, err
		}
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "Village",
			OldValue:  oldVillage.Name,
			NewValue:  village.Name,
		})
	}
	if oldRegistration.StreetAddress != registration.StreetAddress {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "StreetAddress",
			OldValue:  oldRegistration.StreetAddress,
			NewValue:  registration.StreetAddress,
		})
	}
	if oldRegistration.NatureOfBusinessID != registration.NatureOfBusinessID {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "NatureOfBusiness",
			OldValue:  oldRegistration.NatureOfBusiness,
			NewValue:  registration.NatureOfBusiness,
		})
	}
	if oldRegistration.NationalityID != registration.NationalityID {
		oldNationality, err := qtx.GetAdminUnitByID(ctx, oldRegistration.NationalityID.UUID)
		if err != nil {
			return utils.SectionsChangesMade{}, err
		}
		nationality, err := qtx.GetAdminUnitByID(ctx, registration.NationalityID.UUID)
		if err != nil {
			return utils.SectionsChangesMade{}, err
		}
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "Nationality",
			OldValue:  oldNationality.Name,
			NewValue:  nationality.Name,
		})
	}
	if !utils.CompareJsonStringSlices(oldRegistration.Category, registration.Category) {
		introSection.Changes = append(introSection.Changes, utils.ChangeMade{
			FieldName: "Category",
			OldValue:  oldRegistration.Category,
			NewValue:  registration.Category,
		})
	}

	if oldRegistration.Type == db.RegistrationTypeINDIVIDUAL {
		oldIndividual, err := qtx.FindIndividualByRegistrationId(ctx, oldRegistration.ID)
		if err != nil {
			return utils.SectionsChangesMade{}, errors.New("Failed to find old individual by registration id (changes)")
		}
		newIndividual, err := qtx.FindIndividualByRegistrationId(ctx, registration.ID)
		if err != nil {
			return utils.SectionsChangesMade{}, errors.New("Failed to find new individual by registration id (changes)")
		}

		if oldIndividual.IDType != newIndividual.IDType {
			introSection.Changes = append(introSection.Changes, utils.ChangeMade{
				FieldName: "IDType",
				OldValue:  oldIndividual.IDType,
				NewValue:  newIndividual.IDType,
			})
		}
		if oldIndividual.IDNumber != newIndividual.IDNumber {
			introSection.Changes = append(introSection.Changes, utils.ChangeMade{
				FieldName: "IDNumber",
				OldValue:  oldIndividual.IDNumber,
				NewValue:  newIndividual.IDNumber,
			})

		}
		if oldIndividual.FirstName != newIndividual.FirstName {
			introSection.Changes = append(introSection.Changes, utils.ChangeMade{
				FieldName: "FirstName",
				OldValue:  oldIndividual.FirstName,
				NewValue:  newIndividual.FirstName,
			})
		}
		if oldIndividual.LastName != newIndividual.LastName {
			introSection.Changes = append(introSection.Changes, utils.ChangeMade{
				FieldName: "LastName",
				OldValue:  oldIndividual.LastName,
				NewValue:  newIndividual.LastName,
			})
		}
	} else {
		oldEntity, err := qtx.FindEntityBasicDetailByRegistrationId(ctx, oldRegistration.ID)

		if err != nil {
			return utils.SectionsChangesMade{}, errors.New("Failed to find old entity basic details by registration id (changes)")
		}
		newEntity, err := qtx.FindEntityBasicDetailByRegistrationId(ctx, registration.ID)

		if err != nil {
			return utils.SectionsChangesMade{}, errors.New("Failed to find new entity basic details by registration id (changes)")
		}
		if oldEntity.EntityType != newEntity.EntityType {
			introSection.Changes = append(introSection.Changes, utils.ChangeMade{
				FieldName: "EntityType",
				OldValue:  oldEntity.EntityType,
				NewValue:  newEntity.EntityType,
			})
		}
		if oldEntity.RegistrationNumber != newEntity.RegistrationNumber {
			introSection.Changes = append(introSection.Changes, utils.ChangeMade{
				FieldName: "RegistrationNumber",
				OldValue:  oldEntity.RegistrationNumber,
				NewValue:  newEntity.RegistrationNumber,
			})
		}
		if oldEntity.OrganisationName != newEntity.OrganisationName {
			introSection.Changes = append(introSection.Changes, utils.ChangeMade{
				FieldName: "OrganisationName",
				OldValue:  oldEntity.OrganisationName,
				NewValue:  newEntity.OrganisationName,
			})
		}
	}

	oldDpo, err := qtx.GetDPODetailByRegistrationId(ctx, oldRegistration.ID)

	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find old dpo details by registration id (changes)")
	}
	newDpo, err := qtx.GetDPODetailByRegistrationId(ctx, registration.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find new dpo details by registration id (changes)")
	}

	dpoSection := utils.SectionChangeMade{
		Section: "DPO_DETAILS",
		Changes: []utils.ChangeMade{},
	}
	if oldDpo.Email != newDpo.Email {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "Email",
			OldValue:  oldDpo.Email,
			NewValue:  newDpo.Email,
		})
	}
	if oldDpo.Phone != newDpo.Phone {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "Phone",
			OldValue:  oldDpo.Phone,
			NewValue:  newDpo.Phone,
		})
	}
	if oldDpo.Type != newDpo.Type {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "Type",
			OldValue:  oldDpo.Type,
			NewValue:  newDpo.Type,
		})
	}
	if oldDpo.FirstName != newDpo.FirstName {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "FirstName",
			OldValue:  oldDpo.FirstName,
			NewValue:  newDpo.FirstName,
		})
	}
	if oldDpo.LastName != newDpo.LastName {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "LastName",
			OldValue:  oldDpo.LastName,
			NewValue:  newDpo.LastName,
		})
	}
	if oldDpo.YearsOfExperience != newDpo.YearsOfExperience {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "YearsOfExperience",
			OldValue:  oldDpo.YearsOfExperience,
			NewValue:  newDpo.YearsOfExperience,
		})
	}

	if !utils.CompareJsonStringSlices(oldDpo.OtherTitles, newDpo.OtherTitles) {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "OtherTitles",
			OldValue:  oldDpo.OtherTitles,
			NewValue:  newDpo.OtherTitles,
		})
	}
	if oldDpo.VillageID != newDpo.VillageID {
		oldVillage, err := qtx.GetAdminUnitByID(ctx, oldRegistration.VillageID.UUID)
		if err != nil {
			return utils.SectionsChangesMade{}, err
		}
		village, err := qtx.GetAdminUnitByID(ctx, registration.VillageID.UUID)
		if err != nil {
			return utils.SectionsChangesMade{}, err
		}
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "Village",
			OldValue:  oldVillage.Name,
			NewValue:  village.Name,
		})
	}
	if oldDpo.TitleID != newDpo.TitleID {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "TitleName",
			OldValue:  oldDpo.TitleName,
			NewValue:  newDpo.TitleName,
		})
	}

	oldMemberships, err := qtx.ListDPOMembershipsByDPO(ctx, oldDpo.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find old dpo memberships by registration id (changes)")
	}
	newMemberships, err := qtx.ListDPOMembershipsByDPO(ctx, newDpo.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find new dpo details by registration id (changes)")
	}
	oldMembershipName := make([]string, 0)
	newMembershipName := make([]string, 0)
	for _, member := range oldMemberships {
		oldMembershipName = append(oldMembershipName, member.MembershipName)
	}

	for _, member := range newMemberships {
		newMembershipName = append(newMembershipName, member.MembershipName)
	}

	if !utils.CompareStringSlices(oldMembershipName, newMembershipName) {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "Memberships",
			OldValue:  oldMembershipName,
			NewValue:  newMembershipName,
		})
	}

	oldCertifications, err := qtx.ListDPOCertificationsByDPO(ctx, oldDpo.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find old dpo certifications by registration id (changes)")
	}
	newCertifications, err := qtx.ListDPOCertificationsByDPO(ctx, newDpo.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find new dpo certifications by registration id (changes)")
	}
	oldCertificationName := make([]string, 0)
	newCertificationName := make([]string, 0)
	for _, member := range oldCertifications {
		oldCertificationName = append(oldCertificationName, member.CertificationName)
	}
	for _, member := range newCertifications {
		newCertificationName = append(newCertificationName, member.CertificationName)
	}
	if !utils.CompareStringSlices(oldCertificationName, newCertificationName) {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "Certifications",
			OldValue:  oldCertificationName,
			NewValue:  newCertificationName,
		})
	}

	oldQualifications, err := qtx.ListDPOQualificationsByDPO(ctx, oldDpo.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find old dpo qualifications by registration id (changes)")
	}
	newQualifications, err := qtx.ListDPOQualificationsByDPO(ctx, newDpo.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find new dpo qualifications by registration id (changes)")
	}
	oldQualificationNames := make([]string, 0)
	newQualificationNames := make([]string, 0)
	for _, member := range oldQualifications {
		oldQualificationNames = append(oldQualificationNames, member.QualificationName)
	}
	for _, member := range newQualifications {
		newQualificationNames = append(newQualificationNames, member.QualificationName)
	}
	if !utils.CompareStringSlices(oldQualificationNames, newQualificationNames) {
		dpoSection.Changes = append(dpoSection.Changes, utils.ChangeMade{
			FieldName: "Qualifications",
			OldValue:  oldQualificationNames,
			NewValue:  newQualificationNames,
		})
	}

	dataCategoriesSection := utils.SectionChangeMade{
		Section: "DATA_CATEGORIES",
		Changes: []utils.ChangeMade{},
	}

	oldDataCategories, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: oldRegistration.ID,
		Scope:          utils.DataCollectionScopePersonalData,
	})
	if err != nil {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	oldDataCategoriesMap := make(map[string][]string)
	for _, oc := range oldDataCategories {
		oldDataCategoriesMap[oc.Name], _ = utils.JSONBToStringSlice(oc.Options)
	}

	newDataCategories, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          utils.DataCollectionScopePersonalData,
	})

	if err != nil {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	newDataCategoriesMap := make(map[string][]string)
	for _, oc := range newDataCategories {
		newDataCategoriesMap[oc.Name], _ = utils.JSONBToStringSlice(oc.Options)
	}

	// FIX 3: Compare both directions to catch all changes
	allKeys := make(map[string]bool)
	for key := range oldDataCategoriesMap {
		allKeys[key] = true
	}
	for key := range newDataCategoriesMap {
		allKeys[key] = true
	}

	for key := range allKeys {
		oldVal, oldExists := oldDataCategoriesMap[key]
		newVal, newExists := newDataCategoriesMap[key]

		// If key exists in one but not the other, it's a change
		if !oldExists || !newExists {
			dataCategoriesSection.Changes = append(dataCategoriesSection.Changes, utils.ChangeMade{
				FieldName: key,
				OldValue:  oldVal, // will be nil if oldExists is false
				NewValue:  newVal, // will be nil if newExists is false
			})
		} else if !utils.CompareStringSlices(oldVal, newVal) {
			dataCategoriesSection.Changes = append(dataCategoriesSection.Changes, utils.ChangeMade{
				FieldName: key,
				OldValue:  oldVal,
				NewValue:  newVal,
			})
		}
	}

	// Children Categories Section - APPLY SAME FIX
	childrenCategoriesSection := utils.SectionChangeMade{
		Section: "CHILDREN_DATA",
		Changes: []utils.ChangeMade{},
	}

	oldChildrenCategories, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: oldRegistration.ID,
		Scope:          utils.DataCollectionScopeChildren,
	})

	if err != nil {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	oldChildrenCategoriesMap := make(map[string][]string)
	for _, oc := range oldChildrenCategories {
		oldChildrenCategoriesMap[oc.Name], _ = utils.JSONBToStringSlice(oc.Options)
	}

	newChildrenCategories, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          utils.DataCollectionScopeChildren,
	})
	if err != nil {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	newChildrenCategoriesMap := make(map[string][]string)
	for _, oc := range newChildrenCategories {
		newChildrenCategoriesMap[oc.Name], _ = utils.JSONBToStringSlice(oc.Options)
	}

	// Compare children categories (same pattern)
	allChildrenKeys := make(map[string]bool)
	for key := range oldChildrenCategoriesMap {
		allChildrenKeys[key] = true
	}
	for key := range newChildrenCategoriesMap {
		allChildrenKeys[key] = true
	}

	for key := range allChildrenKeys {
		oldVal, oldExists := oldChildrenCategoriesMap[key]
		newVal, newExists := newChildrenCategoriesMap[key]

		if !oldExists || !newExists || !utils.CompareStringSlices(oldVal, newVal) {
			childrenCategoriesSection.Changes = append(childrenCategoriesSection.Changes, utils.ChangeMade{
				FieldName: key,
				OldValue:  oldVal,
				NewValue:  newVal,
			})
		}
	}

	// Security Measures Section - APPLY SAME FIX
	securityMeasuresSection := utils.SectionChangeMade{
		Section: "SECURITY_MEASURES", // Fixed typo from "SECURITY CHANGES"
		Changes: []utils.ChangeMade{},
	}

	oldSecurityMeasures, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: oldRegistration.ID,
		Scope:          utils.DataCollectionScopeSecurityMeasures,
	})
	if err != nil {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	oldSecurityMeasuresMap := make(map[string][]string)
	for _, oc := range oldSecurityMeasures {
		oldSecurityMeasuresMap[oc.Name], _ = utils.JSONBToStringSlice(oc.Options)
	}

	newSecurityMeasures, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          utils.DataCollectionScopeSecurityMeasures,
	})

	if err != nil {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	newSecurityMeasuresMap := make(map[string][]string)
	for _, oc := range newSecurityMeasures {
		newSecurityMeasuresMap[oc.Name], _ = utils.JSONBToStringSlice(oc.Options)
	}

	// Compare security measures
	allSecurityKeys := make(map[string]bool)
	for key := range oldSecurityMeasuresMap {
		allSecurityKeys[key] = true
	}
	for key := range newSecurityMeasuresMap {
		allSecurityKeys[key] = true
	}

	for key := range allSecurityKeys {
		oldVal, oldExists := oldSecurityMeasuresMap[key]
		newVal, newExists := newSecurityMeasuresMap[key]

		if !oldExists || !newExists || !utils.CompareStringSlices(oldVal, newVal) {
			securityMeasuresSection.Changes = append(securityMeasuresSection.Changes, utils.ChangeMade{
				FieldName: key,
				OldValue:  oldVal,
				NewValue:  newVal,
			})
		}
	}

	dataCollectionPurposeSection := utils.SectionChangeMade{
		Section: "DATA_COLLECTION_PURPOSE",
		Changes: []utils.ChangeMade{},
	}
	oldPurpose, err := qtx.GetRegistrationDataCollectionPurposeByRegistrationId(ctx, oldRegistration.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find old data collection purpose by registration id (changes)")
	}
	newPurpose, err := qtx.GetRegistrationDataCollectionPurposeByRegistrationId(ctx, registration.ID)
	if err != nil {
		return utils.SectionsChangesMade{}, errors.New("Failed to find new data collection purpose by registration id (changes)")
	}

	if oldPurpose.Purpose != newPurpose.Purpose {
		dataCollectionPurposeSection.Changes = append(dataCollectionPurposeSection.Changes, utils.ChangeMade{
			FieldName: "Purpose",
			OldValue:  oldPurpose.Purpose,
			NewValue:  newPurpose.Purpose,
		})
	}

	if oldPurpose.RetentionPeriod != newPurpose.RetentionPeriod {
		dataCollectionPurposeSection.Changes = append(dataCollectionPurposeSection.Changes, utils.ChangeMade{
			FieldName: "RetentionPeriod",
			OldValue:  oldPurpose.RetentionPeriod,
			NewValue:  newPurpose.RetentionPeriod,
		})
	}

	// Data Disclosure Bodies Section - NEW SECTION
	dataDisclosureSection := utils.SectionChangeMade{
		Section: "DATA_DISCLOSURE",
		Changes: []utils.ChangeMade{},
	}

	oldBodies, err := qtx.ListRegistrationDisclosuresByRegistrationID(ctx, oldRegistration.ID)
	if err != nil && !strings.Contains(err.Error(), "no rows in result set") {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	newBodies, err := qtx.ListRegistrationDisclosuresByRegistrationID(ctx, registration.ID)
	if err != nil && !strings.Contains(err.Error(), "no rows in result set") {
		return utils.SectionsChangesMade{}, pkgError.SQLError[any](err, nil)
	}

	// Create sets for comparison
	oldBodySet := make(map[string]bool)
	for _, body := range oldBodies {
		key := fmt.Sprintf("%s|%s", body.DisclosureBodyName, body.DisclosurePurposeName)
		oldBodySet[key] = true
	}

	newBodySet := make(map[string]bool)
	for _, body := range newBodies {
		key := fmt.Sprintf("%s|%s", body.DisclosureBodyName, body.DisclosurePurposeName)
		newBodySet[key] = true
	}

	// Find added bodies
	for key := range newBodySet {
		if !oldBodySet[key] {
			parts := strings.Split(key, "|")
			dataDisclosureSection.Changes = append(dataDisclosureSection.Changes, utils.ChangeMade{
				FieldName: "DisclosureBody",
				OldValue:  nil,
				NewValue:  fmt.Sprintf("%s (%s)", parts[0], parts[1]),
			})
		}
	}

	// Find removed bodies
	for key := range oldBodySet {
		if !newBodySet[key] {
			parts := strings.Split(key, "|")
			dataDisclosureSection.Changes = append(dataDisclosureSection.Changes, utils.ChangeMade{
				FieldName: "DisclosureBody",
				OldValue:  fmt.Sprintf("%s (%s)", parts[0], parts[1]),
				NewValue:  nil,
			})
		}
	}

	return utils.SectionsChangesMade{Sections: []utils.SectionChangeMade{
		introSection, dpoSection, dataCategoriesSection, childrenCategoriesSection,
		securityMeasuresSection, dataCollectionPurposeSection, dataDisclosureSection,
	}}, nil
}

func (s service) approveAdequacyAssessment(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("missing director signature"), request)
	}

	// Fetch complaint
	adq, err := qtx.GetAdequacyAssessmentByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		return pkgError.SQLError[any](errors.New("adequacy assessment not found"), request)
	}

	registry, err := qtx.GetRegistryEntityById(ctx, adq.RegistryID)
	if err != nil {
		return pkgError.SQLError[any](errors.New("registry not found"), request)
	}

	destinationCountry, err := qtx.GetAdminUnitByID(ctx, adq.DestinationCountryID)
	if err != nil {
		return pkgError.SQLError[any](errors.New("destination country not found"), request)
	}

	approvedAt := time.Now()
	fmt.Println("GENERATING LETTER OF OBJECTION")
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx,
		"LETTER_OF_NO_OBJECTION",
		app.TrackingNumber,
		map[string]any{
			"Address":            registry.StreetAddress,
			"Date":               approvedAt.Format(time.DateOnly),
			"DestinationCountry": destinationCountry.Name,
			"ForeignLawName":     utils.SQLNullStringToString(adq.ForeignLawName),
			"OrganizationName":   registry.Name,
			"Reason":             utils.SQLNullStringToString(adq.Reason),
			"RecipientTitle":     "Director",
			"ReferenceNumber":    registry.RegistrationNumber,
			"RequestLetterDate":  adq.CreatedAt.Format(time.DateOnly),
			"SignatoryName":      user.FirstName,
			"SignatoryTitle":     "AG. NATIONAL PERSONAL DATA PROTECTION DIRECTOR",
			"SignatorySignature": fmt.Sprintf(
				"%s/storage/preview?fileName=%s",
				s.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)
	if err != nil {
		return pkgError.ValidationError[any](err, request)
	}
	fmt.Println("CHANGING APPLICATION STATUS TO REVIEWED")

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request)
	}

	fmt.Println("SENDING MESSAGE TO TEMPLATE ADEQUACY ASSESSMENT")
	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateAdequacyAssessmentReviewed,
		Recipients: []external.Recipient{{
			Name:  registry.Name,
			Email: registry.Email,
			Phone: utils.FormatUgandanNumber(registry.Phone),
		}},
		Data: map[string]any{
			"name": registry.Name,
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName),
		},
	})
	if err != nil {
		return pkgError.InternalError[any](err, request)
	}

	return nil
}

func (s service) approveDocumentCertification(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	// Fetch complaint
	certification, err := s.db.GetCertificationByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		return pkgError.SQLError[any](errors.New("certification not found"), request)
	}

	fileKey := ""
	license, err := s.db.GetActiveCertificateByRegistryID(ctx, certification.RegistryID)
	if err != nil {
		return pkgError.SQLError[any](errors.New("registry not found"), request)
	}
	//if certification.CertificationType == db.CertificationTypeCERTIFICATEOFREGISTRATION {
	//
	if !license.Filename.Valid {
		return pkgError.ValidationError[any](errors.New("Missing file to certify"), request)
	}
	fileKey = license.Filename.String

	fileName, err := s.docfyService.SignDocument(ctx, external.SignDocumentRequest{
		FileKey:      fileKey,
		ResponseType: "json",
		PropertyItems: []external.PropertyItem{
			{
				Type:        "sign",
				PropertyKey: "file_cb7090d7f93e4b44beaf1fb33329b455.png",

				Position: "BottomCenter",
			},
		},
	})
	if err != nil {
		return pkgError.ValidationError[any](errors.Errorf("FAILED TO SIGN DOCUMENT :%w", err), request)
	}

	err = qtx.UpdateCertificationFileName(ctx, db.UpdateCertificationFileNameParams{
		ID:       certification.ID,
		FileName: utils.StringToNullString(fileName),
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to update certificate filename"), request)
	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusApproved,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request)
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateCertificationApproved,
		Recipients: []external.Recipient{{
			Name:  certification.ApplicantName,
			Email: certification.ApplicantEmail,
			Phone: utils.FormatUgandanNumber(certification.ApplicantPhone),
		}},
		Data: map[string]any{
			"name": certification.ApplicantName,
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName),
		},
	})
	if err != nil {
		return pkgError.InternalError[any](err, request)
	}

	return nil
}

func (s service) approveAudit(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) pkgError.Error {
	au, err := s.db.GetAuditByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("remedial action plan not found"), app.TrackingNumber)

		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get remedial action plan: %w", err), request)
	}

	// Update application status to reviewed (final approval)
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status to reviewed: %w", err), request)
	}

	// Send notification outside of transaction
	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateAuditReviewed,
		Recipients: []external.Recipient{{
			Name:  au.Name,
			Email: au.Email,
			Phone: utils.FormatUgandanNumber(au.Phone),
		}},
		Data: map[string]any{
			"name":           au.Name,
			"trackingNumber": app.TrackingNumber,
		},
	})
	if err != nil {
		// Log but don't fail the approval if notification fails
		fmt.Printf("Failed to send notification: %v\n", err)
	}

	return nil
}
