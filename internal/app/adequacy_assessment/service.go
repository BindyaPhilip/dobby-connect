package adequacy_assessment

import (
	"context"
	"fmt"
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
	SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error)
	Submit(ctx context.Context, request SubmitRequest) (string, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error)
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

func (s service) SaveRequirements(ctx context.Context, request AssessmentRequirementRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	var appID, registryID uuid.UUID
	var trackingNumber string
	if request.TrackingNumber == "" {
		var err error
		app, err := s.applicationService.CreateApplication(ctx, utils.NullUUID(user.ID()), db.ApplicationTypeADEQUACYASSESSMENT, "AS")
		if err != nil {
			return "", pkgError.SQLError[any](err, nil)
		}
		registry, err := s.db.GetRegistryEntityByUserId(ctx, utils.NullUUID(user.ID()))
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
			return
		}
		err = tx.Commit(ctx)
	}()

	qtx := s.db.WithTx(tx)
	ads, err := qtx.UpsertAdequacyAssessment(ctx, db.UpsertAdequacyAssessmentParams{
		ApplicationID: appID,
		RegistryID:    registryID,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	for position, sec := range request.Sections {
		_, err = qtx.CreateAdequacyAssessmentComplianceRequirement(ctx, db.CreateAdequacyAssessmentComplianceRequirementParams{
			AdequacyAssessmentID:              ads.ID,
			SectionID:                         sec.SectionID,
			ApplicableSectionUgandanLaw:       sec.ApplicableSectionUgandanLaw,
			ApplicableSectionTargetCountryLaw: sec.ApplicableSectionTargetCountryLaw,
			DetailedComplianceAnalysis:        sec.DetailedComplianceAnalysis,
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Failed to save compliance requirement at position %d:%w", position, err), request)
		}

	}
	return trackingNumber, nil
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

	if dpiaByTrackingNumberRow.ApplicationStatus != utils.ApplicationStatusDraft && dpiaByTrackingNumberRow.ApplicationStatus != utils.ApplicationStatusQueried {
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
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to begin tx: %w", err), request)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		}
		err = tx.Commit(ctx)
	}()

	qtx := s.db.WithTx(tx)
	app, err := qtx.FindApplicationByID(ctx, reg.ApplicationID)
	if err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}
	if _, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		Status: "SUBMITTED",
		ID:     app.ID,
	}); err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	var data pgtype.JSONB
	data.Set(nil)

	if _, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusSubmitted,
		Type:          "USER",
		UserID:        app.UserID.UUID,
		Data:          data,
		Level:         1,
	}); err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	// batch
	batch := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: app.ID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: app.ID, UserType: "LEGAL", ApprovalLevel: 1},
	})

	errFound := false
	batch.Query(func(i int, actions []db.PendingAction, berr error) {
		if berr != nil {
			errFound = true
		}
	})
	if cerr := batch.Close(); cerr != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}
	if errFound {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return reg.TrackingNumber, nil

}
