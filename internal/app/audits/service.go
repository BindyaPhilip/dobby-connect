package audit

import (
	"context"
	"encoding/json"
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

type AuditServiceImpl interface {
	SubmitAudit(ctx context.Context, request SubmitAuditRequest) (string, pkgError.Error)
	SaveAudit(ctx context.Context, request AuditRequest) (string, pkgError.Error)
	SaveExecutiveSummary(ctx context.Context, request ExecutiveSummaryRequest) (string, pkgError.Error)
	SaveOverview(ctx context.Context, request OverviewRequest) (string, pkgError.Error)
	SaveReviewAndScopeOfAudit(ctx context.Context, request ReviewAndScopeOfAuditRequest) (string, pkgError.Error)
	SaveOversightAndLeadership(ctx context.Context, request FindingsRequest) (string, pkgError.Error)
	SavePoliciesAndProcedures(ctx context.Context, request FindingsRequest) (string, pkgError.Error)
	SaveTrainingAndAwareness(ctx context.Context, request FindingsRequest) (string, pkgError.Error)
	SaveIndividualsRights(ctx context.Context, request FindingsRequest) (string, pkgError.Error)
	SaveTransparency(ctx context.Context, request FindingsRequest) (string, pkgError.Error)
	SaveOverallRating(ctx context.Context, request OverallRatingRequest) (string, pkgError.Error)
	SaveRecommendations(ctx context.Context, request RecommendationRequest) (string, pkgError.Error)

	GetUserAudits(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetAudits(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetAudit(ctx context.Context, request httpRequests.PagedRequest) (AuditResponse, pkgError.Error)
	GetExecutiveSummary(ctx context.Context, request httpRequests.PagedRequest) (ExecutiveSummaryResponse, pkgError.Error)
	GetOverview(ctx context.Context, request httpRequests.PagedRequest) (OverviewResponse, pkgError.Error)
	GetReviewAndScopeOfAudit(ctx context.Context, request httpRequests.PagedRequest) (ReviewAndScopeOfAuditResponse, pkgError.Error)
	GetOversightAndLeadership(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error)
	GetPoliciesAndProcedures(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error)
	GetTrainingAndAwareness(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error)
	GetIndividualsRights(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error)
	GetTransparency(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error)
	GetOverallRating(ctx context.Context, request httpRequests.PagedRequest) (OverallRatingResponse, pkgError.Error)
	GetRecommendations(ctx context.Context, request httpRequests.PagedRequest) (RecommendationResponse, pkgError.Error)
	GetSections(ctx context.Context, request AuditFilter) ([]AuditSectionResponse, pkgError.Error)
}

func NewAuditServiceImpl(db *internalSql.SqlDB, config *config.Config, applicationService application.ApplicationServiceImpl, docfyService external.DocfyService, notificationClient external.NotificationClient) AuditServiceImpl {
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

func (s service) GetSections(ctx context.Context, request AuditFilter) ([]AuditSectionResponse, pkgError.Error) {
	dbSections, err := s.db.ListAuditSections(ctx, db.ListAuditSectionsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasScope:  request.Scope != "",
		Scope:     request.Scope,
	})
	sections := make([]AuditSectionResponse, len(dbSections))
	if err != nil {
		return sections, pkgError.SQLError[any](err, request)
	}
	for si, section := range dbSections {
		dbRequirements, err := s.db.GetAuditRequirements(ctx, section.ID)
		if err != nil {
			return sections, pkgError.SQLError[any](err, request)
		}
		requirements := make([]AuditRequirementResponse, len(dbRequirements))
		for i, requirement := range dbRequirements {
			requirements[i] = AuditRequirementResponse{
				ID:          requirement.ID,
				Description: requirement.Description,
				Position:    requirement.Position,
			}
		}

		sections[si] = AuditSectionResponse{
			ID:           section.ID,
			Description:  section.Description,
			Position:     section.Position,
			Scope:        section.Scope,
			Requirements: requirements,
		}
	}
	return sections, nil
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetAuditByTrackingNumberRow, error) {

	audit, err := s.db.GetAuditByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetAuditByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}
	if audit.ApplicationStatus != utils.ApplicationStatusDraft && audit.ApplicationStatus != utils.ApplicationStatusQueried {
		return db.GetAuditByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the status is: %s", audit.ApplicationStatus)), nil)
	}

	return audit, nil
}

func (s service) SaveAudit(ctx context.Context, request AuditRequest) (string, pkgError.Error) {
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

	registry, err := qtx.GetRegistryEntityById(ctx, utils.StringToUUID(request.RegistryId))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if request.TrackingNumber == "" {
		app, err = s.applicationService.CreateApplication(ctx, utils.NullUUID(registry.UserID), db.ApplicationTypeAUDITS, "AU")

	} else {
		app, err = qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	}
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}

	// Upsert main trainingAwareness record
	_, txErr = qtx.UpsertAudit(ctx, db.UpsertAuditParams{
		ApplicationID:    app.ID,
		RegistryID:       registry.ID,
		DateTime:         utils.StringToTime(request.DateTime),
		Purpose:          request.Purpose,
		OfficerID:        utils.StringToUUID(request.OfficerId),
		Title:            request.Title,
		ScopeSummary:     request.ScopeSummary,
		IntendedAudience: request.IntendedAudience,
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

func (s service) GetAudit(ctx context.Context, request httpRequests.PagedRequest) (AuditResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return AuditResponse{}, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}
	item, err := s.db.GetAuditByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuditResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	return AuditResponse{
		ID:                item.ID,
		TrackingNumber:    item.TrackingNumber,
		ApplicationStatus: item.ApplicationStatus,
		ApplicationID:     item.ApplicationID,
		RegistryID:        item.RegistryID,
		DateTime:          item.DateTime.Format(time.DateTime),
		Purpose:           item.Purpose,
		OfficerID:         item.OfficerID,
		Title:             item.Title,
		ScopeSummary:      item.ScopeSummary,
		IntendedAudience:  item.IntendedAudience,
		Name:              item.Name,
		Email:             item.Email,
		StreetAddress:     item.StreetAddress,
		Phone:             item.Phone,
		VillageID:         item.VillageID,
		CreatedAt:         item.CreatedAt.Format(time.DateTime),
		UpdatedAt:         item.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetUserAudits(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterAudits(ctx, user.ID(), request)
}

func (s service) GetAudits(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterAudits(ctx, uuid.Nil, request)
}
func (s service) FilterAudits(ctx context.Context, userId uuid.UUID, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.CountAudits(ctx, db.CountAuditsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != uuid.Nil,
		UserID:    utils.NullUUID(userId),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListAudits(ctx, db.ListAuditsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		HasUserID: userId != uuid.Nil,
		UserID:    utils.NullUUID(userId),
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]AuditRowResponse, len(data))

	for i, item := range data {
		res[i] = AuditRowResponse{
			ID:                item.ID,
			ApplicationID:     item.ApplicationID,
			RegistryID:        item.RegistryID,
			DateTime:          item.DateTime.Format(time.DateTime),
			Purpose:           item.Purpose,
			OfficerID:         item.OfficerID,
			Title:             item.Title,
			ScopeSummary:      item.ScopeSummary,
			IntendedAudience:  item.IntendedAudience,
			Name:              item.Name,
			Email:             item.Email,
			StreetAddress:     item.StreetAddress,
			Phone:             item.Phone,
			VillageID:         item.VillageID,
			Handlers:          item.Handlers,
			TrackingNumber:    item.TrackingNumber,
			ApplicationStatus: item.ApplicationStatus,
			ReportFileName:    utils.SQLNullStringToString(item.ReportFilename),
			CreatedAt:         item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:         item.ApplicationUpdatedAt.Format(time.DateTime),
		}
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SubmitAudit(ctx context.Context, request SubmitAuditRequest) (string, pkgError.Error) {
	user, err := utils.ResolveUser(ctx)
	if err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf(err.Error()), request)
	}

	au, err := s.db.GetAuditByTrackingNumber(ctx, request.TrackingNumber)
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
		ID:     au.ApplicationID,
		Status: utils.ApplicationStatusUnderReview,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	var data pgtype.JSONB
	data.Set(nil)
	//create pending actions
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: au.ApplicationID,
		Status:        utils.ApplicationStatusApproved,
		Type:          "COMPLIANCE",
		Level:         1,
		Data:          data,
		UserID:        utils.NullUUID(user.ID()),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to create status history"), request)
	}

	_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
		ApplicationID: au.ApplicationID,
		UserType:      "COMPLIANCE",
		ApprovalLevel: 2,
	})
	if err != nil {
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

func (s service) SaveExecutiveSummary(ctx context.Context, request ExecutiveSummaryRequest) (string, pkgError.Error) {
	au, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = s.db.UpsertAuditExecutiveSummary(ctx, db.UpsertAuditExecutiveSummaryParams{
		AuditID:                 au.ID,
		SummaryText:             request.SummaryText,
		KeyComplianceFindings:   request.KeyComplianceFindings,
		OverallComplianceStatus: request.OverallComplianceStatus,
		NextAuditDate:           utils.StringToTime(request.NextAuditDate),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) SaveOverview(ctx context.Context, request OverviewRequest) (string, pkgError.Error) {
	au, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = s.db.UpsertAuditOverview(ctx, db.UpsertAuditOverviewParams{
		AuditID:                 au.ID,
		Background:              request.Background,
		OrganizationDescription: request.OrganizationDescription,
		EntryMeetingDate:        utils.StringToTime(request.EntryMeetingDate),
		DataCollectionMethods:   utils.StringSliceToJsonB(request.DataCollectionMethods),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) SaveReviewAndScopeOfAudit(ctx context.Context, request ReviewAndScopeOfAuditRequest) (string, pkgError.Error) {
	au, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = s.db.UpsertAuditReviewAndScope(ctx, db.UpsertAuditReviewAndScopeParams{
		AuditID:                    au.ID,
		DepartmentsAudited:         utils.StringSliceToJsonB(request.DepartmentsAudited),
		AuditLocation:              request.AuditLocation,
		ExpectedActionFromFindings: request.ExpectedActionFromFindings,
		DocumentationSummary:       request.DocumentationSummary,
		InterviewsSummary:          request.InterviewsSummary,
		SamplingSummary:            request.SamplingSummary,
		RatingMethodologySummary:   request.RatingMethodologySummary,
		ThematicAreasAudited:       utils.StringSliceToJsonB(request.ThematicAreasAudited),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) getFindings(ctx context.Context, scope string, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error) {
	dbFindings, err := s.db.GetAuditFindingsByScopeAndTrackingNumber(ctx, db.GetAuditFindingsByScopeAndTrackingNumberParams{
		Scope:          scope,
		TrackingNumber: request.TrackingNumber,
	})
	if err != nil {
		return FindingsResponse{}, pkgError.SQLError[any](err, request)
	}
	sections := make([]SectionResponse, 0)
	for _, af := range dbFindings {
		dbRequirements, err := s.db.GetAuditFindingRequirementsById(ctx, af.ID)
		if err != nil {
			return FindingsResponse{}, pkgError.SQLError[any](err, request)
		}
		requirements := make([]RequirementResponse, 0)
		for _, requirement := range dbRequirements {
			requirements = append(requirements, RequirementResponse{
				ID:          requirement.RequirementID,
				Description: requirement.Description,
				Findings:    requirement.Findings,
			})
		}
		sections = append(sections, SectionResponse{
			ID:              af.SectionID,
			Description:     af.Description,
			Requirements:    requirements,
			AssuranceRating: af.AssuranceRating,
		})
	}
	return FindingsResponse{
		Sections: sections,
	}, nil
}

func (s service) saveFindings(ctx context.Context, scope string, request FindingsRequest) (string, pkgError.Error) {
	au, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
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

	qtx := s.db.WithTx(tx)

	err = qtx.DeleteAuditFindingsByAuditIdAndScope(ctx, db.DeleteAuditFindingsByAuditIdAndScopeParams{
		AuditID: au.ID,
		Scope:   scope,
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.Errorf("Unable to delete audit findings %w", err), request)
	}
	for position, section := range request.Sections {
		dbSection, err := qtx.GetAuditSectionById(ctx, utils.StringToUUID(section.SectionId))
		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Unable to get audit section at position %d:%w", position, err), request)
		}
		if dbSection.Scope != scope {
			return "", pkgError.SQLError[any](errors.Errorf("Section at position %d does not belong to scope %s:%w", position, scope, err), request)
		}
		finding, err := qtx.CreateAuditFinding(ctx, db.CreateAuditFindingParams{
			AuditID:         au.ID,
			SectionID:       dbSection.ID,
			AssuranceRating: section.AssuranceRating,
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Unable to create audit finding %d:%w", position, err), request)
		}
		for requirementPosition, requirement := range section.Requirements {
			_, err = qtx.CreateAuditFindingRequirement(ctx, db.CreateAuditFindingRequirementParams{
				AuditFindingID: finding.ID,
				RequirementID:  utils.StringToUUID(requirement.RequirementId),
				Findings:       requirement.Findings,
			})
			if err != nil {
				return "", pkgError.SQLError[any](errors.Errorf("Unable to create audit finding %d:%w", requirementPosition, err), request)
			}
		}

	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](err, nil)
	}
	return request.TrackingNumber, nil
}

func (s service) SaveOversightAndLeadership(ctx context.Context, request FindingsRequest) (string, pkgError.Error) {
	return s.saveFindings(ctx, "OVERSIGHT_AND_LEADERSHIP", request)
}

func (s service) SavePoliciesAndProcedures(ctx context.Context, request FindingsRequest) (string, pkgError.Error) {
	return s.saveFindings(ctx, "POLICIES_AND_PROCEDURES", request)
}

func (s service) SaveTrainingAndAwareness(ctx context.Context, request FindingsRequest) (string, pkgError.Error) {
	return s.saveFindings(ctx, "TRAINING_AND_AWARENESS", request)
}

func (s service) SaveIndividualsRights(ctx context.Context, request FindingsRequest) (string, pkgError.Error) {
	return s.saveFindings(ctx, "INDIVIDUALS_RIGHTS", request)
}

func (s service) SaveTransparency(ctx context.Context, request FindingsRequest) (string, pkgError.Error) {
	return s.saveFindings(ctx, "TRANSPARENCY", request)
}

func (s service) SaveOverallRating(ctx context.Context, request OverallRatingRequest) (string, pkgError.Error) {
	au, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = s.db.UpsertAuditOverallRating(ctx, db.UpsertAuditOverallRatingParams{
		AuditID:                au.ID,
		OverallAssuranceRating: request.OverallAssuranceRating,
		Comments:               request.Comments,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) SaveRecommendations(ctx context.Context, request RecommendationRequest) (string, pkgError.Error) {
	au, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	marshalledRecommendations, err := json.Marshal(request.Recommendations)
	_, err = s.db.UpsertAuditRecommendation(ctx, db.UpsertAuditRecommendationParams{
		AuditID:                   au.ID,
		Recommendations:           utils.ByteArrayToJsonB(marshalledRecommendations),
		AdditionalRecommendations: request.AdditionalRecommendation,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) GetExecutiveSummary(ctx context.Context, request httpRequests.PagedRequest) (ExecutiveSummaryResponse, pkgError.Error) {
	summary, err := s.db.GetAuditExecutiveSummaryByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return ExecutiveSummaryResponse{}, pkgError.SQLError[any](err, request)
	}
	return ExecutiveSummaryResponse{
		ID:                      summary.ID,
		SummaryText:             summary.SummaryText,
		KeyComplianceFindings:   summary.KeyComplianceFindings,
		OverallComplianceStatus: summary.OverallComplianceStatus,
		NextAuditDate:           summary.NextAuditDate.Format(time.DateOnly),
	}, nil
}

func (s service) GetOverview(ctx context.Context, request httpRequests.PagedRequest) (OverviewResponse, pkgError.Error) {
	overview, err := s.db.GetAuditOverviewByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return OverviewResponse{}, pkgError.SQLError[any](err, request)
	}
	methods, _ := utils.JSONBToStringSlice(overview.DataCollectionMethods)
	return OverviewResponse{
		ID:                      overview.ID,
		Background:              overview.Background,
		OrganizationDescription: overview.OrganizationDescription,
		EntryMeetingDate:        overview.EntryMeetingDate.Format(time.DateOnly),
		DataCollectionMethods:   methods,
	}, nil
}

func (s service) GetReviewAndScopeOfAudit(ctx context.Context, request httpRequests.PagedRequest) (ReviewAndScopeOfAuditResponse, pkgError.Error) {
	review, err := s.db.GetAuditReviewAndScopeByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return ReviewAndScopeOfAuditResponse{}, pkgError.SQLError[any](err, request)
	}
	departments, _ := utils.JSONBToStringSlice(review.DepartmentsAudited)
	areas, _ := utils.JSONBToStringSlice(review.ThematicAreasAudited)

	return ReviewAndScopeOfAuditResponse{
		ID:                         review.ID,
		DepartmentsAudited:         departments,
		AuditLocation:              review.AuditLocation,
		ExpectedActionFromFindings: review.ExpectedActionFromFindings,
		DocumentationSummary:       review.DocumentationSummary,
		InterviewsSummary:          review.InterviewsSummary,
		SamplingSummary:            review.SamplingSummary,
		RatingMethodologySummary:   review.RatingMethodologySummary,
		ThematicAreasAudited:       areas,
	}, nil
}

func (s service) GetOversightAndLeadership(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error) {
	return s.getFindings(ctx, "OVERSIGHT_AND_LEADERSHIP", request)
}

func (s service) GetPoliciesAndProcedures(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error) {
	return s.getFindings(ctx, "POLICIES_AND_PROCEDURES", request)
}

func (s service) GetTrainingAndAwareness(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error) {
	return s.getFindings(ctx, "TRAINING_AND_AWARENESS", request)
}

func (s service) GetIndividualsRights(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error) {
	return s.getFindings(ctx, "INDIVIDUALS_RIGHTS", request)
}

func (s service) GetTransparency(ctx context.Context, request httpRequests.PagedRequest) (FindingsResponse, pkgError.Error) {
	return s.getFindings(ctx, "TRANSPARENCY", request)
}

func (s service) GetOverallRating(ctx context.Context, request httpRequests.PagedRequest) (OverallRatingResponse, pkgError.Error) {
	rating, err := s.db.GetAuditOverallRatingByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return OverallRatingResponse{}, pkgError.SQLError[any](err, request)
	}
	return OverallRatingResponse{
		ID:                     rating.ID,
		OverallAssuranceRating: rating.OverallAssuranceRating,
		Comments:               rating.Comments,
	}, nil
}

func (s service) GetRecommendations(ctx context.Context, request httpRequests.PagedRequest) (RecommendationResponse, pkgError.Error) {
	recommendation, err := s.db.GetAuditRecommendationsByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return RecommendationResponse{}, pkgError.SQLError[any](err, request)
	}

	var recommendations []Recommendation
	err = json.Unmarshal(recommendation.Recommendations.Bytes, &recommendations)
	if err != nil {
		return RecommendationResponse{}, pkgError.ValidationError[any](err, request)
	}
	return RecommendationResponse{
		ID:                       recommendation.ID,
		Recommendations:          recommendations,
		AdditionalRecommendation: recommendation.AdditionalRecommendations,
	}, nil
}
