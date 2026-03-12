package adequacy_assessment

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/adminunitcache"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4"
	"github.com/pkg/errors"
)

type AdequacyAssessmentServiceImpl interface {
	SaveRequirements(ctx context.Context, request AssessmentRequirementRequest) (string, pkgError.Error)
	SaveDueDiligence(ctx context.Context, request DueDiligenceRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error)
	Submit(ctx context.Context, request SubmitRequest) (string, pkgError.Error)

	GetRequirements(ctx context.Context, request httpRequests.PagedRequest) (AssessmentRequirementResponse, pkgError.Error)
	GetDueDiligence(ctx context.Context, request httpRequests.PagedRequest) (DueDiligenceResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error)
	GetUserAdequacyAssessmentApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetAdequacyAssessmentApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)

	GetAdequacyAssessmentByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (AdequacyAssessmentRowResponse, pkgError.Error)
}

func NewAdequacyAssessmentServiceImpl(db *internalSql.SqlDB,
	config *config.Config,
	applicationService application.ApplicationServiceImpl,
	attachmentService attachments.AttachmentServiceImpl) AdequacyAssessmentServiceImpl {

	return &service{
		db:                 db,
		config:             config,
		applicationService: applicationService,
		attachmentService:  attachmentService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	applicationService application.ApplicationServiceImpl
	attachmentService  attachments.AttachmentServiceImpl
}

func (s service) GetAdequacyAssessmentByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (AdequacyAssessmentRowResponse, pkgError.Error) {
	dpia, err := s.db.GetAdequacyAssessmentFullByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AdequacyAssessmentRowResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}
	return AdequacyAssessmentRowResponse{
		TrackingNumber:    dpia.TrackingNumber,
		ApplicationID:     dpia.ApplicationID,
		ApplicationStatus: dpia.ApplicationStatus,
		RegistryID:        dpia.RegistryID,
		Name:              dpia.Name,
		Email:             dpia.Email,
		Address:           dpia.StreetAddress,
		Phone:             dpia.Phone,
		VillageID:         dpia.VillageID,
		CreatedAt:         dpia.CreatedAt.Format(time.DateTime),
		UpdatedAt:         dpia.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetRequirements(ctx context.Context, request httpRequests.PagedRequest) (AssessmentRequirementResponse, pkgError.Error) {
	adq, err := s.db.GetAdequacyAssessmentByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return AssessmentRequirementResponse{}, pkgError.SQLError[any](err, request)
	}
	dbSections, err := s.db.ListAdequacyAssessmentComplianceRequirementByID(
		ctx, adq.ID)
	if err != nil {
		return AssessmentRequirementResponse{}, pkgError.SQLError[any](err, request)
	}

	type countryRequirementKey struct {
		DestinationCountryID  uuid.UUID
		DestinationCountry    string
		ForeignCountryLaw     string
		ReasonForDataTransfer string
	}

	requirements := make([]CountryRequirementResponse, 0)
	requirementIndexes := make(map[countryRequirementKey]int)

	for _, dbSection := range dbSections {
		key := countryRequirementKey{
			DestinationCountryID:  dbSection.DestinationCountryID,
			DestinationCountry:    dbSection.DestinationCountry,
			ForeignCountryLaw:     dbSection.ForeignCountryLawName,
			ReasonForDataTransfer: dbSection.ReasonForDataTransfer,
		}

		requirementIndex, exists := requirementIndexes[key]
		if !exists {
			requirementIndex = len(requirements)
			requirementIndexes[key] = requirementIndex
			requirements = append(requirements, CountryRequirementResponse{
				DestinationCountryID:  dbSection.DestinationCountryID,
				DestinationCountry:    dbSection.DestinationCountry,
				ForeignCountryLaw:     dbSection.ForeignCountryLawName,
				ReasonForDataTransfer: dbSection.ReasonForDataTransfer,
				RequirementDetails:    make([]RequirementDetailResponse, 0),
			})
		}

		requirements[requirementIndex].RequirementDetails = append(
			requirements[requirementIndex].RequirementDetails,
			RequirementDetailResponse{
				ID:                                dbSection.ID,
				SectionID:                         dbSection.SectionID,
				SectionName:                       dbSection.SectionName,
				ApplicableSectionUgandanLaw:       dbSection.ApplicableSectionUgandanLaw,
				ApplicableSectionTargetCountryLaw: dbSection.ApplicableSectionTargetCountryLaw,
				Analysis:                          dbSection.Analysis,
			},
		)
	}

	return AssessmentRequirementResponse{
		TrackingNumber: adq.TrackingNumber,
		Requirements:   requirements,
		CreatedAt:      adq.CreatedAt.Format(time.DateTime),
		UpdatedAt:      adq.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetDueDiligence(ctx context.Context, request httpRequests.PagedRequest) (DueDiligenceResponse, pkgError.Error) {
	dueDiligence, err := s.db.GetAdequacyAssessmentDueDiligenceByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return DueDiligenceResponse{}, pkgError.SQLError[any](err, request)
	}
	return DueDiligenceResponse{
		TrackingNumber:              request.TrackingNumber,
		IsRegistered:                dueDiligence.IsRegistered,
		HasReviewedDocumentPolicies: dueDiligence.HasReviewedDocumentPolicies,
		HasInvestigatedMediaReports: dueDiligence.HasInvestigatedMediaReports,
		HasCertifications:           dueDiligence.HasCertifications,
	}, nil
}

func (s service) SaveRequirements(ctx context.Context, request AssessmentRequirementRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	var user auth.User
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	var appID, registryID uuid.UUID
	var trackingNumber string

	if request.TrackingNumber == "" {
		app, err := s.applicationService.CreateApplication(
			ctx,
			utils.NullUUID(user.ID()),
			db.ApplicationTypeADEQUACYASSESSMENT,
			"AS",
		)
		if err != nil {
			return "", pkgError.SQLError[any](err, nil)
		}

		registry, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		appID = app.ID
		trackingNumber = app.TrackingNumber
		registryID = registry.ID
	} else {
		ads, err := s.canUpdate(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		appID = ads.ApplicationID
		registryID = ads.RegistryID
		trackingNumber = ads.TrackingNumber
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to begin tx: %w", err), request)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	ads, err := qtx.UpsertAdequacyAssessment(ctx, db.UpsertAdequacyAssessmentParams{
		ApplicationID: appID,
		RegistryID:    registryID,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = qtx.DeleteAdequacyAssessmentComplianceRequirement(ctx, ads.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	for requirementPosition, requirement := range request.Requirements {
		destinationCountryID := utils.StringToUUID(requirement.DestinationCountryID)

		err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, destinationCountryID, "COUNTRY")
		if err != nil {
			return "", pkgError.ValidationError[AssessmentRequirementRequest](
				errors.Errorf("destination country at requirement position %d is invalid: %w", requirementPosition, err),
				request,
			)
		}

		for detailPosition, detail := range requirement.RequirementDetails {
			section, err := qtx.GetAdequacyAssessmentSectionById(ctx, utils.StringToUUID(detail.SectionID))
			if err != nil {
				return "", pkgError.SQLError[any](
					errors.Errorf(
						"section at requirement position %d detail position %d is invalid: %w",
						requirementPosition,
						detailPosition,
						err,
					),
					request,
				)
			}

			_, err = qtx.CreateAdequacyAssessmentComplianceRequirement(ctx, db.CreateAdequacyAssessmentComplianceRequirementParams{
				AdequacyAssessmentID:              ads.ID,
				SectionID:                         section.ID,
				DestinationCountryID:              destinationCountryID,
				ForeignCountryLawName:             requirement.ForeignCountryLaw,
				ReasonForDataTransfer:             requirement.ReasonForDataTransfer,
				ApplicableSectionUgandanLaw:       detail.ApplicableSectionUgandanLaw,
				ApplicableSectionTargetCountryLaw: detail.ApplicableSectionTargetCountryLaw,
				Analysis:                          detail.Analysis,
			})
			if err != nil {
				return "", pkgError.SQLError[any](
					errors.Errorf(
						"failed to save compliance requirement at requirement position %d detail position %d: %w",
						requirementPosition,
						detailPosition,
						err,
					),
					request,
				)
			}
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to commit transaction"), request)
	}

	return trackingNumber, nil
}

func (s service) SaveDueDiligence(ctx context.Context, request DueDiligenceRequest) (string, pkgError.Error) {
	ads, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = s.db.UpsertAdequacyAssessmentDueDiligence(ctx, db.UpsertAdequacyAssessmentDueDiligenceParams{
		AdequacyAssessmentID:        ads.ID,
		IsRegistered:                request.IsRegistered,
		HasReviewedDocumentPolicies: request.HasReviewedDocumentPolicies,
		HasInvestigatedMediaReports: request.HasInvestigatedMediaReports,
		HasCertifications:           request.HasCertifications,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error) {

	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return attachments.AttachmentUploadResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required! "), nil)
	}

	return s.attachmentService.GetAttachments(ctx, request)

}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetAdequacyAssessmentByTrackingNumberRow, error) {

	dpiaByTrackingNumberRow, err := s.db.GetAdequacyAssessmentByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetAdequacyAssessmentByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if dpiaByTrackingNumberRow.ApplicationStatus != utils.ApplicationStatusDraft && dpiaByTrackingNumberRow.ApplicationStatus != utils.ApplicationStatusQueried && dpiaByTrackingNumberRow.ApplicationStatus != utils.ApplicationStatusPaymentFailed {
		return db.GetAdequacyAssessmentByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the dpiaByTrackingNumberRow status is: %s", dpiaByTrackingNumberRow.ApplicationStatus)), nil)
	}

	return dpiaByTrackingNumberRow, nil
}

func (s service) SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error) {
	_, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	return s.attachmentService.SaveAttachments(ctx, request)
}

func (s service) Submit(ctx context.Context, request SubmitRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	user, err := utils.ResolveUser(ctx)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	app, err := s.db.FindApplicationByID(ctx, reg.ApplicationID)
	if err != nil {
		pkgErr := pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
		return "", pkgErr
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to begin tx: %w", err), request)
	}

	var pkgErr pkgError.Error
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		} else if pkgErr != nil {
			_ = tx.Rollback(ctx)
			return
		}
	}()

	qtx := s.db.WithTx(tx)
	if _, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		Status: "SUBMITTED",
		ID:     app.ID,
	}); err != nil {
		pkgErr = pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
		return "", pkgErr
	}

	var data pgtype.JSONB
	data.Set(nil)

	if _, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusSubmitted,
		Type:          "USER",
		UserID:        app.UserID,
		Data:          data,
		Level:         1,
	}); err != nil {
		pkgErr = pkgError.ValidationError[any](fmt.Errorf("failed to create pending actions: %w", err), request)
		return "", pkgErr
	}

	// batch
	_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
		ApplicationID: app.ID, UserType: "COMPLIANCE", ApprovalLevel: 1})
	if err != nil {
		pkgErr = pkgError.SQLError[any](err, request)
		return "", pkgErr
	}
	err = tx.Commit(ctx)
	if err != nil {
		pkgErr = pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
		return "", pkgErr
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

	notificationClient := external.NewNotificationClient(s.config.App.Notify.BaseUrl)
	notificationClient.AttemptSendingLater(notificationPayload)

	return reg.TrackingNumber, nil

}

func (s service) GetUserAdequacyAssessmentApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterAdequacyAssessmentApplications(ctx, user.ID(), request)
}
func (s service) FilterAdequacyAssessmentApplications(ctx context.Context, userId uuid.UUID, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.CountAdequacyAssessmentApplications(ctx, db.CountAdequacyAssessmentApplicationsParams{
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

	data, err := s.db.ListAdequacyAssessmentApplications(ctx, db.ListAdequacyAssessmentApplicationsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != uuid.Nil,
		UserID:    utils.NullUUID(userId),
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]AdequacyAssessmentRowResponse, 0)

	for _, item := range data {
		res = append(res, AdequacyAssessmentRowResponse{
			ID:                item.ID,
			TrackingNumber:    item.TrackingNumber,
			ApplicationID:     item.ApplicationID,
			ApplicationStatus: item.ApplicationStatus,
			RegistryID:        item.RegistryID,
			Handlers:          item.Handlers,
			Name:              item.Name,
			Email:             item.Email,
			Phone:             item.Phone,
			Address:           item.StreetAddress,
			VillageID:         item.VillageID,
			CreatedAt:         item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:         item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetAdequacyAssessmentApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterAdequacyAssessmentApplications(ctx, uuid.Nil, request)
}
