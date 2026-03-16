package applicationqueue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"reflect"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"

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
	"github.com/riverqueue/river"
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
	GetAdequacyAssessmentLetter(ctx context.Context, request httpRequests.PagedRequest) (AdequacyAssessmentLetter, pkgError.Error)
	ReAssignApplication(ctx context.Context, request ReAssignmentRequest) (*TaskResponse, pkgError.Error)
	GetQueryConversation(ctx context.Context, request httpRequests.PagedRequest) ([]QueryConversationMessage, pkgError.Error)
	
}

func NewApplicationQueueServiceServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient, addressService addresses.AddressServiceImpl, jobClient jobEnqueuer) ApplicationQueueServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		notificationClient: notificationClient,
		addressService:     addressService,
		jobClient:          normalizeJobEnqueuer(jobClient),
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
	addressService     addresses.AddressServiceImpl
	jobClient          jobEnqueuer
}

func normalizeJobEnqueuer(jobClient jobEnqueuer) jobEnqueuer {
	if jobClient == nil {
		return nil
	}

	v := reflect.ValueOf(jobClient)
	if v.Kind() == reflect.Ptr && v.IsNil() {
		return nil
	}

	return jobClient
}

func (s service) hasJobClient() bool {
	return normalizeJobEnqueuer(s.jobClient) != nil
}

func (s service) processPendingJobsSync(ctx context.Context, pendingJobs []river.InsertManyParams) error {
	processor := newJobProcessor(workerDeps{
		db:                 s.db,
		config:             s.config,
		docfyService:       s.docfyService,
		notificationClient: s.notificationClient,
	}, s.addressService)

	for _, pendingJob := range pendingJobs {
		if err := processor.Process(ctx, pendingJob.Args); err != nil {
			return err
		}
	}

	return nil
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
	hasUserType := request.UserType != ""
	count, err := s.db.CountTasks(ctx, db.CountTasksParams{
		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasStatus:          request.Status != "",
		Status:             db.ApplicationTaskQueueStatus(request.Status),
		HasApplicationType: request.ApplicationType != "",
		ApplicationType:    db.ApplicationType(request.ApplicationType),
		HasUserType:        hasUserType,
        UserType:           db.ApplicationTaskQueueType(request.UserType),
		StartDate:          startDate,
		EndDate:            endDate,
	})
	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListTasks(ctx, db.ListTasksParams{
		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasStatus:          request.Status != "",
		Status:             db.ApplicationTaskQueueStatus(request.Status),
		HasApplicationType: request.ApplicationType != "",
		ApplicationType:    db.ApplicationType(request.ApplicationType),
		HasUserType:        hasUserType,
        UserType:           db.ApplicationTaskQueueType(request.UserType),
		StartDate:          startDate,
		EndDate:            endDate,
		Limit:              limit,
		Offset:             (page - 1) * limit,
	})
	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	tasks := make([]ApplicationTaskRow, len(data))

	for i, task := range data {
		tasks[i] = ApplicationTaskRow{
			ID:                task.ID,
			ApplicationID:     task.ApplicationID,
			FromUserID:        task.FromUserID,
			Type:              task.Type,
			Status:            task.Status,
			ToUserID:          task.ToUserID,
			ApprovalLevel:     task.ApprovalLevel,
			ApplicationStatus: task.ApplicationStatus,
			ToUser:            task.ToUser,
			FromUser:          utils.SQLNullStringToString(task.FromUser),
			TrackingNumber:    task.TrackingNumber,
			CreatedAt:         task.CreatedAt.Format(time.DateTime),
			UpdatedAt:         task.UpdatedAt.Format(time.DateTime),
		}
	}

	pagination.Rows = tasks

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
		HasUserType:        request.UserType != "",
    	UserType:           request.UserType,
		StartDate:          startDate,
		EndDate:            endDate,
	})
	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListPendingActions(ctx, db.ListPendingActionsParams{
		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasStatus:          request.Status != "",
		Status:             request.Status,
		HasApplicationType: request.ApplicationType != "",
		ApplicationType:    db.ApplicationType(request.ApplicationType),
		HasUserType:        request.UserType != "",
    	UserType:           request.UserType,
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

func (s service) GetAdequacyAssessmentLetter(ctx context.Context, request httpRequests.PagedRequest) (AdequacyAssessmentLetter, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return AdequacyAssessmentLetter{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	letterJSON, err := s.db.GetAdequacyAssessmentLetterByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return AdequacyAssessmentLetter{}, pkgError.ValidationError[any](err, nil)
	}

	var letter AdequacyAssessmentLetter
	if letterJSON.Status == pgtype.Present {
		if err = json.Unmarshal(letterJSON.Bytes, &letter); err != nil {
			return AdequacyAssessmentLetter{}, pkgError.ValidationError[any](err, nil)
		}
	}

	return letter, nil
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
	if request.UserType != db.ApplicationTaskQueueTypeDIRECTOR && approvalLevel == 1 && (request.ApplicationType == db.ApplicationTypeBREACH || request.ApplicationType == db.ApplicationTypeCOMPLAINT) {
		//For breach or complaint we should not auto assign
		return nil, nil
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
		IsManual:      false,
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
		IsManual:      true,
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
	user, err := utils.ResolveUser(ctx)
	if err != nil {
		return "", pkgError.AuthError[ApprovalRequest](err, err.Error())
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}
	var resultErr pkgError.Error
	defer func() {
		if p := recover(); p != nil {
			fmt.Printf("Error while approving task: \n%v\n\n", p)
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
		resultErr = pkgError.SQLError[any](fmt.Errorf("task not found"), request)
		return "", resultErr
	}
	if task.ToUserID.UUID != user.ID() {
		resultErr = pkgError.ValidationError[any](fmt.Errorf("task does not belong to user"), nil)
		return "", resultErr
	}

	//check if already approved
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

	// fetch application
	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	//update status under review
	if app.Status == utils.ApplicationStatusSubmitted {
		_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			ID:     app.ID,
			Status: utils.ApplicationStatusUnderReview,
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to update application status"), request)
			return "", resultErr
		}

	}

	//mark task as approved
	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to update task"), request)
		return "", resultErr
	}

	var data pgtype.JSONB
	_ = data.Set(nil)
	if app.Type == db.ApplicationTypeCOMPLIANCE ||
		app.Type == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT {
		if len(request.Recommendations) < 1 {
			resultErr = pkgError.ValidationError[any](errors.New("Please provide atleast one recommendation"), request)
			return "", resultErr
		}
		for _, recommendation := range request.Recommendations {
			_, err = qtx.UpsertRecommendation(ctx, db.UpsertRecommendationParams{
				ApplicationID:  app.ID,
				Section:        recommendation.Section,
				Recommendation: recommendation.Recommendation,
				Position:       recommendation.Position,
			})
			if err != nil {
				resultErr = pkgError.SQLError[any](fmt.Errorf("failed to create recommendation"), request)
				return "", resultErr
			}
		}
	} else if app.Type == db.ApplicationTypeBREACH && !request.EscalateDpp {
		breach, err := qtx.GetBreachByApplicationID(ctx, app.ID)
		if err != nil {
			resultErr = pkgError.SQLError[any](errors.New("breach not found"), request)
			return "", resultErr
		}

		reportData, err := json.Marshal(request.BreachReport)
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to marshal breach report: %w", err), request)
			return "", resultErr
		}

		err = qtx.UpdateBreachReport(ctx, db.UpdateBreachReportParams{
			ID:     breach.ID,
			Report: utils.ByteArrayToJsonB(reportData),
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to save breach report: %w", err), request)
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeCOMPLAINT && !request.EscalateDpp {
		complaint, err := qtx.GetComplaintByApplicationID(ctx, app.ID)
		if err != nil {
			resultErr = pkgError.SQLError[any](errors.New("complaint not found"), request)
			return "", resultErr
		}
		decisionData, _ := json.Marshal(request.Decision)
		err = qtx.UpdateComplaintDecision(ctx, db.UpdateComplaintDecisionParams{
			ID:       complaint.ID,
			Decision: utils.ByteArrayToJsonB(decisionData),
		})
		if err != nil {
			resultErr = pkgError.ValidationError[ApprovalRequest](errors.New("Letter content is required for complaint approval"), request)
			return "", resultErr
		}
	} else if app.Type == db.ApplicationTypeADEQUACYASSESSMENT && !request.EscalateDpp {
		if strings.TrimSpace(request.AdequacyAssessmentLetter.Recommendation) == "" ||
			strings.TrimSpace(request.AdequacyAssessmentLetter.Reference) == "" ||
			strings.TrimSpace(request.AdequacyAssessmentLetter.AddresseName) == "" {
			resultErr = pkgError.ValidationError[ApprovalRequest](errors.New("Letter content is required for adequacy assessment approval"), request)
			return "", resultErr
		}

		adq, err := qtx.GetAdequacyAssessmentByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](errors.New("adequacy assessment not found"), request)
			return "", resultErr
		}

		letterData, err := json.Marshal(request.AdequacyAssessmentLetter)
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to marshal adequacy assessment letter: %w", err), request)
			return "", resultErr
		}

		err = qtx.UpdateAdequacyAssessmentLetter(ctx, db.UpdateAdequacyAssessmentLetterParams{
			ID:     adq.ID,
			Letter: utils.ByteArrayToJsonB(letterData),
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("failed to save adequacy assessment letter: %w", err), request)
			return "", resultErr
		}
	}


	var pendingJobs []river.InsertManyParams
	if task.Type != db.ApplicationTaskQueueTypeDIRECTOR {
		if task.ApprovalLevel == 1 {
			_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
				ApplicationID: task.ApplicationID,
				ApprovalLevel: task.ApprovalLevel + 1,
				UserType:      string(task.Type),
			})
			if err != nil {
				resultErr = pkgError.SQLError[any](fmt.Errorf("failed to create director pending action"), request)
				return "", resultErr
			}
		} else {
			approvedTasksCount, err := qtx.CountTasksApprovedAtLevel(ctx, db.CountTasksApprovedAtLevelParams{
				ApplicationID: app.ID,
				ApprovalLevel: 2,
			})
			if err != nil {
				resultErr = pkgError.SQLError[any](fmt.Errorf("failed to count manager approved tasks: %w", err), request)
				return "", resultErr
			}

			// Only create director pending action if all managers have approved
			if approvedTasksCount == s.getRequiredManagerApprovalCount(app.Type) {
				_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
					ApplicationID: app.ID,
					ApprovalLevel: 1,
					UserType:      string(db.ApplicationTaskQueueTypeDIRECTOR),
				})
				if err != nil {
					resultErr = pkgError.SQLError[any](fmt.Errorf("failed to create director task %w", err), request)
					return "", resultErr
				}
			}
		}

	} else {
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
				resultErr = pkgError.SQLError[any](fmt.Errorf("failed to create status history"), request)
				return "", resultErr
			}
		}

		if app.Type == db.ApplicationTypeCOMPLIANCE {
			resultErr, pendingJobs = s.approveCompliance(ctx, qtx, user, app, request)
		} else if app.Type == db.ApplicationTypeCOMPLAINT {
			resultErr, pendingJobs = s.approveComplaint(ctx, qtx, user, app, request)
		} else if app.Type == db.ApplicationTypeBREACH {
			resultErr, pendingJobs = s.approveBreach(ctx, qtx, user, app, request)
		} else if app.Type == db.ApplicationTypeREGISTRATION ||
			app.Type == db.ApplicationTypeRENEWAL ||
			app.Type == db.ApplicationTypeCHANGEOFPARTICULARS {
			resultErr, props := s.approveRegistration(ctx, qtx, user, app, request)

			if resultErr != nil {
				return "", resultErr
			}

			go func() {
				s.FinalizeRegistration(context.Background(), props)
			}()

			err = tx.Commit(ctx)
			if err != nil {
				resultErr = pkgError.SQLError[any](err, request)
				return "", resultErr
			}

			return app.TrackingNumber, nil
		} else if app.Type == db.ApplicationTypeREMEDIALACTIONPLAN {
			resultErr, pendingJobs = s.approveRemedialActionPlan(ctx, qtx, app, request)
		} else if app.Type == db.ApplicationTypeDEREGISTRATION {
			resultErr, pendingJobs = s.approveDeRegistration(ctx, qtx, app, request)
		} else if app.Type == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT {
			resultErr, pendingJobs = s.approveDpia(ctx, qtx, user, app, request)
		} else if app.Type == db.ApplicationTypeDOCUMENTCERTIFICATION {
			resultErr, pendingJobs = s.approveDocumentCertification(ctx, qtx, user, app, request)
		} else if app.Type == db.ApplicationTypeADEQUACYASSESSMENT {
			resultErr, pendingJobs = s.approveAdequacyAssessment(ctx, qtx, user, app, request)
		} else if app.Type == db.ApplicationTypeAUDITS {
			resultErr, pendingJobs = s.approveAudit(ctx, qtx, user, app, request)
		} else {
			resultErr = pkgError.ValidationError[ApprovalRequest](fmt.Errorf("unknown application type %s", app.Type), request)
		}
		if resultErr != nil {
			return "", resultErr
		}

		for i := range pendingJobs {
			if pendingJobs[i].InsertOpts == nil {
				pendingJobs[i].InsertOpts = &river.InsertOpts{
					Queue: river.QueueDefault,
				}
			}
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	if len(pendingJobs) > 0 {
		queueInsertErr := error(nil)

		if s.hasJobClient() {
			func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Printf("PANIC in InsertMany: %v\n%s\n", r, debug.Stack())
						queueInsertErr = fmt.Errorf("failed to enqueue async jobs")
					}
				}()

				if _, insertErr := s.jobClient.InsertMany(ctx, pendingJobs); insertErr != nil {
					fmt.Printf("ERROR inserting jobs: %v\n", insertErr)
					queueInsertErr = fmt.Errorf("failed to enqueue async jobs: %w", insertErr)
				}
			}()
		}

		if queueInsertErr != nil || !s.hasJobClient() {
			if err = s.processPendingJobsSync(ctx, pendingJobs); err != nil {
				return "", pkgError.InternalError[any](fmt.Errorf("failed to process async jobs synchronously: %w", err), request)
			}
		}
	}

	return app.TrackingNumber, nil

}

func (s service) QueryApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error) {
	log.Println("ENTERED QueryApplication")
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}

	var resultErr pkgError.Error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if err != nil {
			_ = tx.Rollback(ctx)
		} else if resultErr != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskID))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if task.ToUserID.UUID != user.ID() {
		resultErr = pkgError.ValidationError[any](fmt.Errorf("task task does not belong to user"), nil)
		return "", resultErr
	}
	if task.Status != db.ApplicationTaskQueueStatusASSIGNED {
		resultErr = pkgError.ValidationError[any](fmt.Errorf("task is not ASSIGNED"), request)
		return "", resultErr
	}

	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusQueried,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusQUERIED,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	data, err := json.Marshal(request.Sections)
	if err != nil {
		resultErr = pkgError.ValidationError[any](err, request)
		return "", resultErr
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
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}
	var email, phone, notificationTemplate string

	if app.Type == db.ApplicationTypeREGISTRATION || app.Type == db.ApplicationTypeRENEWAL || app.Type == db.ApplicationTypeCHANGEOFPARTICULARS {
		registration, err := qtx.GetRegistrationByApplicationID(ctx, app.ID)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		email = registration.Email
		phone = registration.Phone
		notificationTemplate = external.TemplateRegistrationQueried
	} else if app.Type == db.ApplicationTypeCOMPLIANCE {
		compliance, err := qtx.GetComplianceByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateComplianceQueried
		email = compliance.Email
		phone = compliance.Phone
	} else if app.Type == db.ApplicationTypeBREACH {
		breach, err := qtx.GetBreachByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateBreachQueried
		email = breach.Email
		phone = breach.Phone
	} else if app.Type == db.ApplicationTypeREMEDIALACTIONPLAN {
		rap, err := qtx.GetRemedialActionPlanByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateRemedialActionPlanQueried
		email = rap.Email
		phone = rap.Phone
	} else if app.Type == db.ApplicationTypeCOMPLAINT {
		complaint, err := qtx.GetComplaintByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		person, err := qtx.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
		if err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("unable to load complainant details"), request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateComplaintQueried
		email = person.EmailAddress
		phone = person.PhoneNumber
	} else if app.Type == db.ApplicationTypeDEREGISTRATION {
		dr, err := qtx.GetDeRegistrationByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateDeRegistrationQueried
		email = dr.ApplicantEmail
		phone = dr.ApplicantPhone

	} else if app.Type == db.ApplicationTypeDOCUMENTCERTIFICATION {
		dr, err := qtx.GetCertificationByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateCertificationQueried
		email = dr.ApplicantEmail
		phone = dr.ApplicantPhone

	} else if app.Type == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT {
		dr, err := qtx.GetDpiaFullByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateDpiaQueried
		email = dr.Email
		phone = dr.Phone

	} else if app.Type == db.ApplicationTypeADEQUACYASSESSMENT {
		dr, err := qtx.GetAdequacyAssessmentFullByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		notificationTemplate = external.TemplateAdequacyAssessmentQueried
		email = dr.Email
		phone = dr.Phone

	} else {
		resultErr = pkgError.ValidationError[any](fmt.Errorf("unknown application type %s", app.Type), request)
		return "", resultErr
	}

	notificationJobs := []river.InsertManyParams{{
		Args: NotificationOnlyArgs{
			Template: notificationTemplate,
			Email:    email,
			Phone:    utils.FormatUgandanNumber(phone),
			Data: map[string]any{
				"trackingNo": app.TrackingNumber,
			},
		},
	}}

	if s.hasJobClient() {
		if _, err = s.jobClient.InsertMany(ctx, notificationJobs); err != nil {

			resultErr = pkgError.InternalError[any](fmt.Errorf("Warning: failed to enqueue query notification for %s: %v\n", app.TrackingNumber, err), request)
			return "", resultErr
		}
	}
	if err = tx.Commit(ctx); err != nil {
		resultErr = pkgError.SQLError[any](fmt.Errorf("failed to commit transaction: %w", err), request)
		return "", resultErr
	}

	if !s.hasJobClient() {
		if err = s.processPendingJobsSync(ctx, notificationJobs); err != nil {
			fmt.Printf("ERROR processing query notification synchronously for %s: %v\n", app.TrackingNumber, err)
		}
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

func (s service) approveBreach(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	if request.EscalateDpp {
		return s.escalateToDpp(ctx, qtx, app, request), nil
	}
	_, err := qtx.FindUserSignatureByUserId(ctx, user.ID())
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("missing director signature"), request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request), nil
	}


	userProfile, err := qtx.GetUserProfileByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("user profile not found"), nil), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get user profile: %w", err), nil), nil
	}

	officerName := userProfile.Name

	return nil, []river.InsertManyParams{{
		Args: BreachApprovalArgs{
			ApplicationID:  app.ID,
			TrackingNumber: app.TrackingNumber,
			UserID:         user.ID(),
			SignatoryName:  officerName,
		},
	}}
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
func (s service) approveComplaint(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	// Load signature
	if request.EscalateDpp {
		return s.escalateToDpp(ctx, qtx, app, request), nil
	}
	_, err := qtx.FindUserSignatureByUserId(ctx, user.ID())
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("missing director signature"), request), nil
	}

	// Validate complaint exists
	_, err = qtx.GetComplaintByApplicationID(ctx, app.ID)
	if err != nil {
		return pkgError.SQLError[any](errors.New("complaint not found"), request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request), nil
	}

	userProfile, err := qtx.GetUserProfileByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("user profile not found"), nil), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get user profile: %w", err), nil), nil
	}

	officerName := userProfile.Name

	return nil, []river.InsertManyParams{{
		Args: ComplaintApprovalArgs{
			ApplicationID:  app.ID,
			TrackingNumber: app.TrackingNumber,
			UserID:         user.ID(),
			SignatoryName:  officerName,
		},
	}}
}

func (s service) approveCompliance(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	_, err := qtx.FindUserSignatureByUserId(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("no signature configured for you"), nil), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil), nil
	}

	// Validate compliance exists
	compliance, err := qtx.GetComplianceByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("compliance with tracking number not found"), app.TrackingNumber), nil
		}
		return pkgError.SQLError[any](err, request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     compliance.ApplicationID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status: %w", err), request), nil
	}
	userProfile, err := qtx.GetUserProfileByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("user profile not found"), nil), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get user profile: %w", err), nil), nil
	}

	officerName := userProfile.Name

	

	return nil, []river.InsertManyParams{{
		Args: ComplianceApprovalArgs{
			ApplicationID:  app.ID,
			TrackingNumber: app.TrackingNumber,
			UserID:         user.ID(),
			SignatoryName:  officerName,
		},
	}}
}

func (s service) approveDpia(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	_, err := qtx.FindUserSignatureByUserId(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("no signature configured for you"), nil), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil), nil
	}

	dpia, err := qtx.GetDpiaFullByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("dpia with tracking number not found"), app.TrackingNumber), nil
		}
		return pkgError.SQLError[any](err, request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     dpia.ApplicationID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status: %w", err), request), nil
	}

	userProfile, err := qtx.GetUserProfileByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("user profile not found"), nil), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get user profile: %w", err), nil), nil
	}

	officerName := userProfile.Name

	return nil, []river.InsertManyParams{{
		Args: DpiaApprovalArgs{
			ApplicationID:  app.ID,
			TrackingNumber: app.TrackingNumber,
			UserID:         user.ID(),
			SignatoryName:  officerName,
		},
	}}
}

func (s service) approveDeRegistration(ctx context.Context, qtx *db.Queries, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	dr, err := s.db.GetDeRegistrationByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("DeRegistration not found"), app.TrackingNumber), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get DeRegistration: %w", err), request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusApproved,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status to approved: %w", err), request), nil
	}

	_, err = qtx.UpdateRegistryStatus(ctx, db.UpdateRegistryStatusParams{
		ID:     dr.RegistryID,
		Status: db.RegistryStatusDEREGISTERED,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to deregister registry: %w", err), request), nil
	}

	return nil, []river.InsertManyParams{{
		Args: NotificationOnlyArgs{
			Template: external.TemplateDeRegistrationApproved,
			Name:     dr.Name,
			Email:    dr.Email,
			Phone:    dr.Phone,
			Data: map[string]any{
				"name":           dr.Name,
				"trackingNumber": app.TrackingNumber,
			},
		},
	}}
}

func (s service) approveRegistration(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, RegistrationApprovalArgs) {
	_, err := qtx.FindUserSignatureByUserId(ctx, user.ID())

	var registrationResp RegistrationApprovalArgs

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("No signature configured for you! "), nil), registrationResp
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil), registrationResp
	}

	userProfile, err := qtx.GetUserProfileByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("user profile not found"), nil), registrationResp
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get user profile: %w", err), nil), registrationResp
	}

	officerName := userProfile.Name

	registration, err := s.db.GetRegistrationByApplicationID(ctx, app.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("registration with %s not found", app.ID.String()), request), registrationResp
		}
		return pkgError.SQLError[any](err, request), registrationResp
	}

	startDate := time.Now()

	var (
		registryID uuid.UUID
		userID     uuid.UUID
	)
	name := registration.Name.(string)

	if app.Type == db.ApplicationTypeREGISTRATION {
		account, err := qtx.GetAccountByApplicationID(ctx, registration.ApplicationID)
		if err != nil {
			return pkgError.SQLError[any](err, request), registrationResp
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
		if err != nil {
			return pkgError.SQLError[any](err, request), registrationResp
		}
		registryID = registry.ID
		userID = registry.UserID
	} else {
		dbRegistry, err := qtx.GetRegistryEntityByUserId(ctx, app.UserID.UUID)
		if err != nil {
			return pkgError.SQLError[any](errors.New("Failed to find registry by user id"), request), registrationResp
		}
		last, err := qtx.GetLastCertificateByRegistryID(ctx, dbRegistry.ID)
		if err != nil {
			return pkgError.SQLError[any](err, request), registrationResp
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
		if err != nil {
			return pkgError.SQLError[any](err, request), registrationResp
		}
		registryID = registry.ID
		userID = registry.UserID
		startDate = last.ExpiryDate
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusApproved,
	})
	if err != nil {
		return pkgError.SQLError[any](err, request), registrationResp
	}

	expiryDate := startDate.AddDate(1, 0, -1)
	license, err := qtx.CreateCertificate(ctx, db.CreateCertificateParams{
		ApplicationID: app.ID,
		UserID:        userID,
		RegistryID:    registryID,
		IssueDate:     startDate,
		ExpiryDate:    expiryDate,
	})
	if err != nil {
		return pkgError.SQLError[any](err, request), registrationResp
	}

	return nil, RegistrationApprovalArgs{
		ApplicationID: app.ID,
		CertificateID: license.ID,
		UserID:        user.ID(),
		SignatoryName: officerName,
		AppType:       string(app.Type),
	}
}

func (s service) approveRemedialActionPlan(ctx context.Context, qtx *db.Queries, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	rap, err := s.db.GetRemedialActionPlanByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("remedial action plan not found"), app.TrackingNumber), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get remedial action plan: %w", err), request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status to reviewed: %w", err), request), nil
	}

	return nil, []river.InsertManyParams{{
		Args: NotificationOnlyArgs{
			Template: external.TemplateRemedialActionPlanReviewed,
			Name:     rap.Name,
			Email:    rap.Email,
			Phone:    utils.FormatUgandanNumber(rap.Phone),
			Data: map[string]any{
				"name":           rap.Name,
				"trackingNumber": app.TrackingNumber,
			},
		},
	}}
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
	recommendations := make([]Recommendation, len(dbRecommendations))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return recommendations, nil
		}
		return []Recommendation{}, pkgError.SQLError[any](err, request)

	}
	for i, recommendation := range dbRecommendations {
		recommendations[i] = Recommendation{
			ID:             recommendation.ID.String(),
			Section:        recommendation.Section,
			Recommendation: recommendation.Recommendation,
			Position:       recommendation.Position,
		}
	}
	return recommendations, nil
}

func (s service) getRequiredManagerApprovalCount(applicationType db.ApplicationType) int64 {
	if applicationType == db.ApplicationTypeRENEWAL ||
		applicationType == db.ApplicationTypeREGISTRATION ||
		applicationType == db.ApplicationTypeDEREGISTRATION ||
		applicationType == db.ApplicationTypeCHANGEOFPARTICULARS ||
		applicationType == db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT ||
		applicationType == db.ApplicationTypeBREACH {
		return 2
	}

	if applicationType == db.ApplicationTypeCOMPLIANCE ||
		applicationType == db.ApplicationTypeREMEDIALACTIONPLAN {
		return 3
	}

	if applicationType == db.ApplicationTypeCOMPLAINT || applicationType == db.ApplicationTypeADEQUACYASSESSMENT || applicationType == db.ApplicationTypeAUDITS || applicationType == db.ApplicationTypeDOCUMENTCERTIFICATION {
		return 1
	}

	return 0
}

func (s service) approveAdequacyAssessment(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	_, err := qtx.FindUserSignatureByUserId(ctx, user.ID())
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("missing director signature"), request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request), nil
	}

	userProfile, err := qtx.GetUserProfileByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("user profile not found"), nil), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get user profile: %w", err), nil), nil
	}

	officerName := userProfile.Name

	return nil, []river.InsertManyParams{{
		Args: AdequacyAssessmentApprovalArgs{
			ApplicationID:  app.ID,
			TrackingNumber: app.TrackingNumber,
			UserID:         user.ID(),
			SignatoryName:  officerName,
		},
	}}
}


func (s service) generateDataCategoriesSection(ctx context.Context, qtx *db.Queries, registration db.GetRegistrationByApplicationIDRow) (string, error) {
	dbDataCategories, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          utils.DataCollectionScopePersonalData,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.New("Data categories not submitted for this tracking number!")
		}
		return "", errors.New(err.Error())
	}

	dataCategories := make([]map[string]any, len(dbDataCategories))
	for i, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return "", errors.New("Error parsing data category options")
		}
		dataCategories[i] = map[string]any{
			"ItemName":          category.Name,
			"Options":           options,
			"OtherDataCategory": utils.SQLNullStringToString(category.OtherDataCategory),
		}
	}

	dataSources, err := utils.JSONBToStringSlice(registration.DataSources)
	if err != nil {
		return "", nil
	}

	return s.docfyService.GenerateBinaryDocument(ctx,
		"REGISTRATION_DATA_CATEGORIES",
		registration.TrackingNumber,
		map[string]any{"Registration": map[string]any{
			"TrackingNumber":             registration.TrackingNumber,
			"DataSources":                dataSources,
			"OtherDataSourceDescription": utils.SQLNullStringToString(registration.OtherDescription),
			"DataCategories":             dataCategories,
		},
		},
	)
}
func (s service) generateChildrenDataSection(ctx context.Context, qtx *db.Queries, registration db.GetRegistrationByApplicationIDRow) (string, error) {
	dbDataCategories, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          utils.DataCollectionScopeChildren,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.New("Data categories not submitted for this tracking number!")
		}
		return "", errors.New(err.Error())
	}

	dataCategories := make([]map[string]any, len(dbDataCategories))
	for i, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return "", errors.New("Error parsing data category options")
		}
		dataCategories[i] = map[string]any{
			"ItemName":          category.Name,
			"Options":           options,
			"OtherDataCategory": utils.SQLNullStringToString(category.OtherDataCategory),
		}
	}

	return s.docfyService.GenerateBinaryDocument(ctx,
		"REGISTRATION_CHILDREN_DATA",
		registration.TrackingNumber,
		map[string]any{"Registration": map[string]any{
			"TrackingNumber": registration.TrackingNumber,
			"ChildrenData": map[string]any{
				"CollectsChildrenData": len(dataCategories) > 0,
				"DataCategories":       dataCategories,
			}},
		},
	)
}
func (s service) generateSecurityMeasuresSection(ctx context.Context, qtx *db.Queries, registration db.GetRegistrationByApplicationIDRow) (string, error) {
	dbDataCategories, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          utils.DataCollectionScopeSecurityMeasures,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.New("Data categories not submitted for this tracking number!")
		}
		return "", errors.New(err.Error())
	}

	dataCategories := make([]map[string]any, len(dbDataCategories))
	for i, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return "", errors.New("Error parsing data category options")
		}
		dataCategories[i] = map[string]any{
			"ItemName":          category.Name,
			"Options":           options,
			"OtherDataCategory": utils.SQLNullStringToString(category.OtherDataCategory),
		}
	}

	return s.docfyService.GenerateBinaryDocument(ctx,
		"REGISTRATION_SECURITY_MEASURES",
		registration.TrackingNumber,
		map[string]any{"Registration": map[string]any{
			"TrackingNumber": registration.TrackingNumber,
			"SecurityMeasures": map[string]any{
				"DataCategories": dataCategories,
			}},
		},
	)
}
func (s service) generateDataDisclosure(ctx context.Context, qtx *db.Queries, registration db.GetRegistrationByApplicationIDRow) (string, error) {
	dbBodies, err := qtx.ListRegistrationDisclosuresByRegistrationID(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.New("Purpose for data collection not submitted for this tracking number! ")
		}
	}

	bodies := make([]map[string]string, len(dbBodies))
	for i, body := range dbBodies {
		bodies[i] = map[string]string{"BodyName": body.DisclosureBodyName,
			"PurposeName": body.DisclosurePurposeName}

	}

	dbCountries, err := qtx.ListDataDisclosureCountryPurposeDescriptionByRegistrationID(ctx, registration.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("Purpose for data collection not submitted for this tracking number! ")
	}

	countries := make([]map[string]string, len(dbCountries))
	for i, country := range dbCountries {
		countries[i] = map[string]string{"CountryName": country.CountryName,
			"Description": utils.SQLNullStringToString(country.Description),
			"Purpose":     country.Purpose}
	}

	return s.docfyService.GenerateBinaryDocument(ctx,
		"REGISTRATION_DATA_DISCLOSURE",
		registration.TrackingNumber,
		map[string]any{"Registration": map[string]any{
			"TrackingNumber": registration.TrackingNumber,
			"DataDisclosure": map[string]any{"Bodies": bodies,
				"TransferDataOutside": len(countries) > 0,
				"Countries":           countries}},
		},
	)

}
func (s service) generateDataCollectionPurpose(ctx context.Context, qtx *db.Queries, registration db.GetRegistrationByApplicationIDRow) (string, error) {
	collectionPurpose, err := qtx.GetRegistrationDataCollectionPurposeByRegistrationId(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.New("Purpose for data collection not submitted for this tracking number! ")
		}
	}

	dbLaws, err := qtx.ListRegistrationDataCollectionLawsByRegistrationId(ctx, registration.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("Purpose for data collection not submitted for this tracking number! ")
	}

	laws := make([]map[string]string, len(dbLaws))
	for i, law := range dbLaws {
		laws[i] = map[string]string{"LawName": law.LawName}
	}

	return s.docfyService.GenerateBinaryDocument(ctx,
		"REGISTRATION_DATA_COLLECTION_PURPOSE",
		registration.TrackingNumber,
		map[string]any{"Registration": map[string]any{
			"TrackingNumber": registration.TrackingNumber,
			"DataCollectionPurpose": map[string]any{
				"Purpose":               collectionPurpose.Purpose,
				"RetentionPeriod":       collectionPurpose.RetentionPeriod,
				"LawsForDataCollection": laws,
			}},
		},
	)

}
func (s service) generateDpoSection(ctx context.Context, qtx *db.Queries, registration db.GetRegistrationByApplicationIDRow) (string, error) {
	dpoDetails, err := qtx.GetDPODetailByRegistrationId(ctx, registration.ID)

	dbMemberships, err := qtx.ListDPOMembershipsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("Error fetching DPO memberships")
	}

	memberships := make([]map[string]string, len(dbMemberships))
	for i, membership := range dbMemberships {
		memberships[i] = map[string]string{"Name": membership.MembershipName}

	}

	// Get certifications
	dbCertifications, err := qtx.ListDPOCertificationsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("Error fetching DPO certifications")
	}

	certifications := make([]map[string]string, len(dbCertifications))
	for i, cert := range dbCertifications {
		certifications[i] = map[string]string{"Name": cert.CertificationName}
	}

	// Get qualifications
	dbQualifications, err := qtx.ListDPOQualificationsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("Error fetching DPO qualifications")
	}

	qualifications := make([]map[string]string, len(dbQualifications))
	for i, qual := range dbQualifications {
		qualifications[i] = map[string]string{
			"Name":   qual.QualificationName,
			"Course": utils.SQLNullStringToString(qual.Course),
		}
	}

	// Parse other titles
	otherTitles, err := utils.JSONBToStringSlice(dpoDetails.OtherTitles)
	if err != nil {
		otherTitles = []string{}
	}
	var addr addresses.AddressResponse
	if dpoDetails.VillageID.Valid {
		addr, err = s.addressService.GetAddressFromVillageID(ctx, qtx, dpoDetails.VillageID.UUID)
		if err != nil {
			return "", err
		}
	} else {
		country, err := qtx.GetAdminUnitByID(ctx, dpoDetails.CountryID)
		if err != nil {
			return "", err
		}
		addr = addresses.AddressResponse{
			CountryId: dpoDetails.CountryID.String(),
			Country:   country.Name,
			Address:   utils.SQLNullStringToString(dpoDetails.Address),
		}
	}

	return s.docfyService.GenerateBinaryDocument(ctx,
		"REGISTRATION_DPO_DETAILS",
		registration.TrackingNumber,
		map[string]any{"DPO": map[string]any{
			"TrackingNumber":     registration.TrackingNumber,
			"Email":              dpoDetails.Email,
			"Phone":              dpoDetails.Phone,
			"Type":               dpoDetails.Type,
			"FirstName":          dpoDetails.FirstName,
			"LastName":           dpoDetails.LastName,
			"YearsOfExperience":  dpoDetails.YearsOfExperience,
			"TitleName":          dpoDetails.TitleName,
			"AddressDescription": utils.SQLNullStringToString(dpoDetails.Address),
			"StreetAddress":      registration.StreetAddress,
			"OtherTitles":        otherTitles,
			"Address": map[string]string{"Country": strings.ToLower(addr.Country),
				"District":  addr.District,
				"County":    addr.County,
				"SubCounty": addr.SubCounty,
				"Parish":    addr.Parish,
				"Village":   addr.Village,
				"Address":   addr.Address},
			"Memberships":    memberships,
			"Qualifications": qualifications,
			"Certifications": certifications,
		},
		},
	)

}
func (s service) generateRegistrationDetailsSection(ctx context.Context, qtx *db.Queries, registration db.GetRegistrationByApplicationIDRow) (string, error) {

	var addr addresses.AddressResponse
	var err error
	if registration.VillageID.Valid {
		addr, err = s.addressService.GetAddressFromVillageID(ctx, qtx, registration.VillageID.UUID)
		if err != nil {
			return "", err
		}
	} else {
		country, err := qtx.GetAdminUnitByID(ctx, registration.CountryID.UUID)
		if err != nil {
			return "", err
		}
		addr = addresses.AddressResponse{
			Country: country.Name,
			Address: utils.SQLNullStringToString(registration.Address),
		}
	}
	classifications := make([]map[string]string, 0)
	classificationId := registration.ClassificationID
	for {
		classification, err := qtx.GetClassificationById(ctx, classificationId.UUID)
		if err != nil {
			return "", nil
		}
		classifications = append(classifications, map[string]string{"Description": classification.Description})
		if !classification.ParentID.Valid {
			break
		}
		classificationId = utils.NullUUID(classification.ParentID.UUID)
	}

	nationality, err := qtx.GetAdminUnitByID(ctx, registration.NationalityID.UUID)
	if err != nil {
		return "", err
	}

	categories, _ := utils.JSONBToStringSlice(registration.Category)

	return s.docfyService.GenerateBinaryDocument(ctx,
		"REGISTRATION_DETAILS",
		registration.TrackingNumber,
		map[string]any{"Registration": map[string]any{
			"TrackingNumber":        registration.TrackingNumber,
			"Email":                 registration.Email,
			"Phone":                 registration.Phone,
			"Type":                  registration.Type,
			"Name":                  registration.Name,
			"Category":              categories,
			"Classifications":       classifications,
			"Nationality":           nationality.Name,
			"NatureOfBusiness":      utils.SQLNullStringToString(registration.NatureOfBusiness),
			"OtherNatureOfBusiness": utils.SQLNullStringToString(registration.OtherNatureOfBusiness),
			"PrimaryRegulator":      registration.PrimaryRegulatorName,
			"AddressDescription":    utils.SQLNullStringToString(registration.Address),
			"StreetAddress":         registration.StreetAddress,
			"Address": map[string]string{"Country": strings.ToLower(addr.Country),
				"District":  addr.District,
				"County":    addr.County,
				"SubCounty": addr.SubCounty,
				"Parish":    addr.Parish,
				"Village":   addr.Village,
				"Address":   addr.Address},
		},
		},
	)

}

func (s service) approveDocumentCertification(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	_, err := qtx.GetSettingByKey(ctx, utils.SettingsStamp)
	if err != nil {
		return pkgError.ValidationError[any](errors.New("please upload a stamp"), request), nil
	}

	certification, err := qtx.GetCertificationByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		return pkgError.SQLError[any](errors.New("certification not found"), request), nil
	}

	if certification.CertificationType == db.CertificationTypeCERTIFICATEOFREGISTRATION {
		certificate, err := qtx.GetActiveCertificateByRegistryID(ctx, certification.RegistryID)
		if err != nil {
			return pkgError.SQLError[any](errors.New("registry not found"), request), nil
		}
		if !certificate.Filename.Valid {
			return pkgError.ValidationError[any](errors.New("Missing file to certify"), request), nil
		}
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusApproved,
	})
	if err != nil {
		return pkgError.SQLError[any](err, request), nil
	}

	return nil, []river.InsertManyParams{{
		Args: DocumentCertificationApprovalArgs{
			ApplicationID:  app.ID,
			TrackingNumber: app.TrackingNumber,
		},
	}}
}

func (s service) approveAudit(ctx context.Context, qtx *db.Queries, user auth.User, app db.Application, request ApprovalRequest) (pkgError.Error, []river.InsertManyParams) {
	au, err := qtx.GetAuditByTrackingNumber(ctx, app.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](errors.New("audit not found"), app.TrackingNumber), nil
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get audit: %w", err), request), nil
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return pkgError.SQLError[any](fmt.Errorf("unable to update application status to reviewed: %w", err), request), nil
	}

	return nil, []river.InsertManyParams{{
		Args: NotificationOnlyArgs{
			Template: external.TemplateAuditReviewed,
			Name:     au.Name,
			Email:    au.Email,
			Phone:    utils.FormatUgandanNumber(au.Phone),
			Data: map[string]any{
				"name":           au.Name,
				"trackingNumber": app.TrackingNumber,
			},
		},
	}}
}

func (s service) FinalizeRegistration(ctx context.Context, a RegistrationApprovalArgs) {

	signature, err := s.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		fmt.Printf("registration worker: find signature: %v", err)
	}

	cert, err := s.db.GetCertificateByID(ctx, a.CertificateID)
	if err != nil {
		fmt.Printf("registration worker: get certificate: %v", err)
	}

	registration, err := s.db.GetRegistrationByApplicationID(ctx, a.ApplicationID)
	if err != nil {
		fmt.Printf("registration worker: get registration: %v", err)
	}

	dbCategories, err := utils.JSONBToStringSlice(registration.Category)
	if err != nil {
		fmt.Printf("registration worker: parse categories: %v", err)
	}
	categories := make([]string, len(dbCategories))
	for i, cat := range dbCategories {
		categories[i] = utils.ToTitle(strings.ReplaceAll(cat, "_", " "))
	}

	startDate := cert.IssueDate
	expiryDate := cert.ExpiryDate

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "CERTIFICATE_OF_REGISTRATION", cert.RegistrationNumber, map[string]any{
		"data": map[string]any{
			"img":         fmt.Sprintf("%s/storage/preview?fileName=%s", s.config.App.Docfy.BaseUrl, signature.FileName),
			"actName":     "Data Protection and Privacy Act, 2019",
			"companyName": registration.Name,
			"issueDate": map[string]any{
				"day":     fmt.Sprintf("%d", startDate.Day()),
				"month":   startDate.Month().String(),
				"ordinal": utils.GetDayOrdinal(startDate.Day()),
				"year":    fmt.Sprintf("%d", startDate.Year()),
			},
			"registrationNumber": cert.RegistrationNumber,
			"registrationType":   strings.Join(categories, " / "),
			"signatoryTitle":     "National Personal Data Protection Director",
			"signatoryName":      a.SignatoryName,
			"expiryDate":    expiryDate.Format("02-01-2006"),
		},
		"description": fmt.Sprintf("Data Protection and Privacy Act Certificate for %s", registration.Name),
		"folderName":  fmt.Sprintf("PDPO-%s-%d", startDate.Month().String(), startDate.Year()),
		"formNo":      "4",
		"meta": map[string]any{
			"certificateType": "Data Protection Registration",
			"year":            fmt.Sprintf("%d", startDate.Year()),
		},
		"regulationNo": "19(2)",
		"trackingNo":   registration.TrackingNumber,
	})
	if err != nil {
		fmt.Printf("registration worker: generate certificate: %v", err)
	}

	newFileName := fmt.Sprintf("signed_%s", fileName)
	signedFileName, err := s.docfyService.SignDocument(ctx, external.SignDocumentRequest{
		FileKey:      fileName,
		FileName:     newFileName,
		ResponseType: "json",
		PropertyItems: []external.PropertyItem{
			{
				Type:        "qr",
				PropertyKey: fmt.Sprintf("%s/storage/preview/%s", s.config.App.Docfy.BaseUrl, newFileName),
				Position:    "TopRight",
				Size:        5,
			},
		},
	})
	if err != nil {
		fmt.Printf("registration worker: sign certificate: %v", err)
	}

	if _, err = s.db.UpdateCertificateFileName(ctx, db.UpdateCertificateFileNameParams{
		Filename: utils.StringToNullString(newFileName),
		ID:       a.CertificateID,
	}); err != nil {
		fmt.Printf("registration worker: update certificate filename: %v", err)
	}

	notificationTemplate := external.TemplateRegistrationApproved
	switch a.AppType {
	case string(db.ApplicationTypeCHANGEOFPARTICULARS):
		notificationTemplate = external.TemplateChangeOfParticularsApproved
	case string(db.ApplicationTypeRENEWAL):
		notificationTemplate = external.TemplateRenewalApproved
	}

	name := registration.Name.(string)
	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: notificationTemplate,
		Recipients: []external.Recipient{{
			Name:  name,
			Email: registration.Email,
			Phone: utils.FormatUgandanNumber(registration.Phone),
		}},
		Data: map[string]any{
			"name":               name,
			"registrationNumber": cert.RegistrationNumber,
		},
		Attachments: []string{fmt.Sprintf("%s/%s", s.config.Storage.Bucket, signedFileName)},
	})

	if err != nil {
		fmt.Printf("registration worker: send notification: %v", err)
	}
}

func (s service) ReAssignApplication(ctx context.Context, request ReAssignmentRequest) (*TaskResponse, pkgError.Error) {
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
	taskId := utils.StringToUUID(request.TaskId)
	task, err := qtx.FindApplicationTaskQueueByID(ctx, taskId)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	userId := utils.StringToUUID(request.UserId)

	err = qtx.UpdateApplicationTask(ctx, db.UpdateApplicationTaskParams{
		ID:         taskId,
		ToUserID:   utils.NullUUID(userId),
		FromUserID: task.ToUserID,
	})
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}
	return &TaskResponse{
		ID:             task.ID,
		TaskID:         task.ID,
		ApplicationID:  task.ApplicationID,
		TrackingNumber: app.TrackingNumber,
		Type:           string(task.Type),
		ApprovalLevel:  task.ApprovalLevel,
		Status:         string(task.Status),
		UserID:         task.ToUserID.UUID,
		FromUserID:     task.FromUserID.UUID,
		CreatedAt:      task.CreatedAt.Format(time.DateTime),
		UpdatedAt:      task.UpdatedAt.Format(time.DateTime),
	}, nil
}


func (s service) GetQueryConversation (ctx context.Context, request httpRequests.PagedRequest) ([]QueryConversationMessage, pkgError.Error) {
	if request.TrackingNumber == "" {
		return nil, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}

	app, err := s.db.GetApplicationByTrackingNumber(ctx,request.TrackingNumber)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	history, err := s.db.ListApplicationStatusApplicationId(ctx,app.ID)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	messages := make([]QueryConversationMessage,0,len(history))
	for _, entry := range history {
		if entry.Status != utils.ApplicationStatusQueried && entry.Status != utils.ApplicationStatusSubmitted {
			continue
		}

		msg := QueryConversationMessage{
			ID:        entry.ID,
			Comment: entry.Description.String,
			CreatedAt: entry.CreatedAt.Format(time.RFC3339),
		}

		switch entry.Status {
			case utils.ApplicationStatusQueried:
				msg.Source = "OFFICER"
				if entry.Data.Status == pgtype.Present {
					var sections []Section
					if err := json.Unmarshal(entry.Data.Bytes, &sections); err == nil {
						msg.Sections = sections
					}
				}
			case utils.ApplicationStatusSubmitted:
				msg.Source = "APPLICANT"
			default:
				continue
		}

		messages = append(messages, msg)
	}

	//ordering (oldest first)
	sort.Slice(messages, func(i, j int) bool {
		ti, _ := time.Parse(time.RFC3339, messages[i].CreatedAt)
		tj, _ := time.Parse(time.RFC3339, messages[j].CreatedAt)
		return ti.Before(tj)
	})

	return messages, nil


}
