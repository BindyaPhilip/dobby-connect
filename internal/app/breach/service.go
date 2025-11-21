package breach

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v4"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
	"github.com/pkg/errors"
)

type BreachServiceImpl interface {
	createApplication(ctx context.Context, appType, prefix string) (db.Application, error)
	CreateBreach(ctx context.Context, request CreateBreachRequest) (string, pkgError.Error)
	GetBreachByTrackingNumber(ctx context.Context, req httpRequests.PagedRequest) (BreachResponse, pkgError.Error)
	SaveBreachDetailsAndSubjects(ctx context.Context, req BreachDetailsAndSubjectsRequest) (string, pkgError.Error)
	GetBreachDetailsAndSubjects(ctx context.Context, req httpRequests.PagedRequest) (GetBreachDetailsAndSubjectsResponse, pkgError.Error)
	SaveContainmentAndRecovery(ctx context.Context, req ContainmentRecoveryRequest) (string, pkgError.Error)
	GetContainmentAndRecovery(ctx context.Context, req httpRequests.PagedRequest) (ContainmentRecoveryResponse, pkgError.Error)
	GetConsequenceScales(ctx context.Context, request httpRequests.PagedRequest) ([]ConsequenceScaleResponse, pkgError.Error)
	SaveBreachConsequence(ctx context.Context, req BreachConsequenceRequest) (string, pkgError.Error)
	GetBreachConsequences(ctx context.Context, req httpRequests.PagedRequest) ([]BreachConsequenceResponse, pkgError.Error)
	SaveBreachPotentialHarms(ctx context.Context, req BreachPotentialHarmsRequest) (string, pkgError.Error)
	GetBreachPotentialHarms(ctx context.Context, req httpRequests.PagedRequest) ([]BreachPotentialHarmResponse, pkgError.Error)
	CreateBreachAttachment(ctx context.Context, req CreateBreachAttachmentRequest) (CreateBreachAttachmentResponse, pkgError.Error)
	GetBreachAttachmentsByTrackingNumber(ctx context.Context, req httpRequests.PagedRequest) (GetBreachAttachmentsResponse, pkgError.Error)
	GetPotentialHarms(ctx context.Context, request httpRequests.PagedRequest) ([]PotentialHarmResponse, pkgError.Error)
	GetBreachConsequenceTypes(ctx context.Context, request httpRequests.PagedRequest) ([]BreachConsequenceTypeResponse, pkgError.Error)
	GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	ApproveBreach(ctx context.Context, request ApproveBreachRequest) (string, pkgError.Error)
	Submit(ctx context.Context, request SubmitBreachRequest) (string, pkgError.Error)
}

func NewBreachServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient) BreachServiceImpl {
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

	app, err := s.db.CreateApplication(ctx, db.CreateApplicationParams{
		Prefix: prefix,
		Type:   appType,
		Status: utils.ApplicationStatusDraft,
		UserID: utils.NullUUID(user.ID()),
	})

	if err != nil {
		return db.Application{}, pkgError.SQLError[any](err, nil)
	}

	return app, nil
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetBreachByTrackingNumberRow, error) {

	breach, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetBreachByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if breach.ApplicationStatus != utils.ApplicationStatusDraft && breach.ApplicationStatus != utils.ApplicationStatusQueried {
		return db.GetBreachByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the status is: %s", breach.ApplicationStatus)), nil)
	}

	return breach, nil
}

func (s service) CreateBreach(ctx context.Context, request CreateBreachRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	villageID := utils.StringToUUID(request.VillageID)

	var appID uuid.UUID
	var trackingNumber string

	if request.TrackingNumber != "" {
		app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.ValidationError[CreateBreachRequest](fmt.Errorf("invalid tracking number"), request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
	} else {
		app, err := s.createApplication(ctx, utils.ApplicationTypeBreach, "BR")
		if err != nil {
			return "", pkgError.SQLError[CreateBreachRequest](err, request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
	}

	if request.RegistryID != "" {
		dbRegistry, err := s.db.GetRegistryEntityById(ctx, utils.StringToUUID(request.RegistryID))
		if err != nil {
			return "", pkgError.SQLError[CreateBreachRequest](err, request)
		}
		request.OrganizationName = dbRegistry.Name
		request.OrganizationPhone = dbRegistry.Phone
		request.OrganizationEmail = dbRegistry.Email
	}

	// Upsert breach
	_, err = s.db.UpsertBreach(ctx, db.UpsertBreachParams{
		ApplicationID:       appID,
		RegistryID:          utils.NullUUID(utils.StringToUUID(request.RegistryID)),
		FirstName:           request.FirstName,
		LastName:            request.LastName,
		EmailAddress:        request.EmailAddress,
		PhoneNumber:         request.PhoneNumber,
		OrganizationName:    request.OrganizationName,
		OrganizationEmail:   request.OrganizationEmail,
		OrganizationAddress: request.OrganizationAddress,
		OrganizationPhone:   utils.StringToNullString(request.OrganizationPhone),
		VillageID:           villageID,
	})
	if err != nil {
		return "", pkgError.SQLError[CreateBreachRequest](err, request)
	}

	return trackingNumber, nil
}

func (s service) GetBreachByTrackingNumber(ctx context.Context, req httpRequests.PagedRequest) (BreachResponse, pkgError.Error) {
	trackingNumber := req.TrackingNumber
	if strings.TrimSpace(trackingNumber) == "" {
		return BreachResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	item, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BreachResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("breach not found"), trackingNumber)
		}
		return BreachResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	return BreachResponse{
		ID:                  item.ID,
		TrackingNumber:      item.TrackingNumber,
		ApplicationID:       item.ApplicationID,
		ApplicationStatus:   item.ApplicationStatus,
		RegistryID:          item.RegistryID.UUID,
		FirstName:           item.FirstName,
		LastName:            item.LastName,
		EmailAddress:        item.EmailAddress,
		PhoneNumber:         item.PhoneNumber,
		OrganizationName:    item.OrganizationName,
		OrganizationEmail:   item.OrganizationEmail,
		OrganizationAddress: item.OrganizationAddress,
		OrganizationPhone:   utils.SQLNullStringToString(item.OrganizationPhone),
		VillageID:           item.VillageID,
		CreatedAt:           item.CreatedAt.Format(time.DateTime),
		UpdatedAt:           item.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) SaveBreachDetailsAndSubjects(ctx context.Context, req BreachDetailsAndSubjectsRequest) (string, pkgError.Error) {
	err := req.Validate()
	if err != nil {
		return "", pkgError.ValidationError[CreateBreachRequest](err, req)
	}
	breach, err := s.canUpdate(ctx, req.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, req)
	}
	// Start transaction
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), req)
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

	// Upsert breach_details
	err = qtx.UpsertBreachDetails(ctx, db.UpsertBreachDetailsParams{
		BreachID:                  breach.ID,
		BreachDate:                utils.StringToTime(req.BreachDate),
		Details:                   req.Details,
		LikelyCauses:              utils.StringToNullString(req.LikelyCauses),
		AffectedDataSubjectsCount: req.AffectedDataSubjects,
		IndividualsAware:          req.IndividualsAware,
		AwarenessMethod:           utils.StringToNullString(req.AwarenessMethod),
		AwarenessDetails:          utils.StringToNullString(req.AwarenessDetails),
		IndividualsComplained:     req.IndividualsComplained,
		ComplaintDetails:          utils.StringToNullString(req.ComplaintDetails),
		ReportedToAuthorities:     req.ReportedToAuthorities,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to save breach details: %w", err), req)
	}

	// Clear previous data subjects & personal data affected
	if err = qtx.DeleteBreachDataSubjectsByBreachID(ctx, breach.ID); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to clear previous data subjects: %w", err), req)
	}
	if err = qtx.DeleteBreachDataCollectionsByBreachID(ctx, breach.ID); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to clear previous personal data affected: %w", err), req)
	}

	// Insert breach_data_subjects
	for _, item := range req.DataSubjects {
		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, req)
		}
		if dataCollection.Scope != utils.DataCollectionScopeBreaches {
			return "", pkgError.ValidationError[any](fmt.Errorf("invalid data collection scope: %s", dataCollection.Scope), req)
		}
		err = qtx.CreateBreachDataSubject(ctx, db.CreateBreachDataSubjectParams{
			BreachID:         breach.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to save data subject: %s", dataCollection.Name), req)
		}
	}

	// Insert breach_data_collections (personal data affected)
	for _, item := range req.PersonalDataAffected {
		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, req)
		}
		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
			return "", pkgError.ValidationError[any](fmt.Errorf("invalid data collection scope: %s", dataCollection.Scope), req)
		}
		err = qtx.CreateBreachDataCollection(ctx, db.CreateBreachDataCollectionParams{
			BreachID:         breach.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to save personal data affected: %s", dataCollection.Name), req)
		}
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), req)
	}

	return req.TrackingNumber, nil
}

func (s service) GetBreachDetailsAndSubjects(ctx context.Context, req httpRequests.PagedRequest) (GetBreachDetailsAndSubjectsResponse, pkgError.Error) {
	trackingNumber := req.TrackingNumber
	if strings.TrimSpace(trackingNumber) == "" {
		return GetBreachDetailsAndSubjectsResponse{}, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), nil)
	}

	// Get breach
	breach, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.NotFoundError[any](fmt.Errorf("breach not found"), trackingNumber)
		}
		return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](err, trackingNumber)
	}

	// Get breach details
	details, err := s.db.GetBreachDetailsForTrackingNumber(ctx, breach.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.NotFoundError[any](fmt.Errorf("breach details not found"), breach.ID)
		}
		return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](err, breach.ID)
	}

	// Get data subjects
	dbSubjects, err := s.db.GetBreachDataSubjectsByBreachID(ctx, breach.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			dbSubjects = []db.BreachDataSubject{}
		} else {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](err, breach.ID)
		}
	}

	dataSubjects := make([]utils.SingleDataCategoryResponse, 0, len(dbSubjects))
	for _, ds := range dbSubjects {
		options, err := utils.JSONBToStringSlice(ds.Options)
		if err != nil {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](fmt.Errorf("failed to parse data subject options"), breach.ID)
		}
		dataSubjects = append(dataSubjects, utils.SingleDataCategoryResponse{
			ItemId:   ds.DataCollectionID,
			ItemName: ds.Name,
			Options:  options,
		})
	}

	// Get personal data affected
	dbCollections, err := s.db.GetBreachDataCollectionsByBreachID(ctx, breach.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			dbCollections = []db.BreachDataCollection{}
		} else {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](err, breach.ID)
		}
	}

	personalData := make([]utils.SingleDataCategoryResponse, 0, len(dbCollections))
	for _, pd := range dbCollections {
		options, err := utils.JSONBToStringSlice(pd.Options)
		if err != nil {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](fmt.Errorf("failed to parse personal data options"), breach.ID)
		}
		personalData = append(personalData, utils.SingleDataCategoryResponse{
			ItemId:   pd.DataCollectionID,
			ItemName: pd.Name,
			Options:  options,
		})
	}

	resp := GetBreachDetailsAndSubjectsResponse{
		TrackingNumber:        breach.TrackingNumber,
		BreachDate:            details.BreachDate.String(),
		Details:               details.Details,
		LikelyCauses:          details.LikelyCauses.String,
		AffectedDataSubjects:  fmt.Sprintf("%d", details.AffectedDataSubjectsCount),
		IndividualsAware:      details.IndividualsAware,
		AwarenessMethod:       details.AwarenessMethod.String,
		AwarenessDetails:      details.AwarenessDetails.String,
		IndividualsComplained: details.IndividualsComplained,
		ComplaintDetails:      details.ComplaintDetails.String,
		ReportedToAuthorities: details.ReportedToAuthorities,
		DataSubjects:          dataSubjects,
		PersonalDataAffected:  personalData,
	}

	return resp, nil
}

func (s service) SaveContainmentAndRecovery(ctx context.Context, req ContainmentRecoveryRequest) (string, pkgError.Error) {
	err := req.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, req)
	}
	breach, err := s.canUpdate(ctx, req.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, req)
	}

	preventiveMeasuresJSON, err := json.Marshal(req.PreventiveMeasures)
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to marshal preventive measures: %w", err), req)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), req)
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

	// Upsert containment_recovery
	err = qtx.UpsertContainmentRecovery(ctx, db.UpsertContainmentRecoveryParams{
		BreachID:               breach.ID,
		MeasuresBeforeBreach:   req.MeasuresBeforeBreach,
		PreventiveMeasures:     utils.ByteArrayToJsonB(preventiveMeasuresJSON),
		RemedialActions:        req.RemedialActions,
		MinimizedEffectTaken:   req.MinimizedEffectTaken,
		MinimizedEffectDetails: utils.StringToNullString(req.MinimizedEffectDetails),
		DataRecovered:          req.DataRecovered,
		DataRecoveryDetails:    utils.StringToNullString(req.DataRecoveryDetails),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to save containment/recovery info: %w", err), req)
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to commit transaction: %w", err), req)
	}

	return req.TrackingNumber, nil
}

func (s service) GetContainmentAndRecovery(ctx context.Context, req httpRequests.PagedRequest) (ContainmentRecoveryResponse, pkgError.Error) {
	trackingNumber := req.TrackingNumber
	if strings.TrimSpace(trackingNumber) == "" {
		return ContainmentRecoveryResponse{}, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	record, err := s.db.GetContainmentRecoveryByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ContainmentRecoveryResponse{}, pkgError.NotFoundError[any](fmt.Errorf("containment/recovery record not found"), trackingNumber)
		}
		return ContainmentRecoveryResponse{}, pkgError.SQLError[any](err, trackingNumber)
	}

	var preventiveMeasures []PreventiveMeasure
	if record.PreventiveMeasures.Status == pgtype.Present {
		_ = json.Unmarshal(record.PreventiveMeasures.Bytes, &preventiveMeasures)
	}

	response := ContainmentRecoveryResponse{
		TrackingNumber:         trackingNumber,
		MeasuresBeforeBreach:   record.MeasuresBeforeBreach,
		PreventiveMeasures:     preventiveMeasures,
		RemedialActions:        record.RemedialActions,
		MinimizedEffectTaken:   record.MinimizedEffectTaken,
		MinimizedEffectDetails: utils.SQLNullStringToString(record.MinimizedEffectDetails),
		DataRecovered:          record.DataRecovered,
		DataRecoveryDetails:    utils.SQLNullStringToString(record.DataRecoveryDetails),
		CreatedAt:              record.CreatedAt.Format(time.DateTime),
		UpdatedAt:              record.UpdatedAt.Format(time.DateTime),
	}

	return response, nil
}

func (s service) GetConsequenceScales(ctx context.Context, request httpRequests.PagedRequest) ([]ConsequenceScaleResponse, pkgError.Error) {
	scales, err := s.db.GetConsequenceScales(ctx)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch consequence scales: %w", err), request)
	}

	resp := make([]ConsequenceScaleResponse, len(scales))
	for i, scale := range scales {
		resp[i] = ConsequenceScaleResponse{
			ID:          scale.ID,
			Value:       fmt.Sprintf("%d", scale.Value),
			Name:        scale.Name,
			Description: scale.Description,
			CreatedAt:   scale.CreatedAt.Format(time.DateTime),
		}
	}

	return resp, nil
}

func (s service) SaveBreachConsequence(ctx context.Context, req BreachConsequenceRequest) (string, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}
	if len(req.ConsequenceTypeIDs) == 0 {
		return "", pkgError.ValidationError[any](fmt.Errorf("at least one consequenceTypeId is required"), req)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[any](fmt.Errorf("breach not found"), req.TrackingNumber)
		}
		return "", pkgError.SQLError[any](err, req.TrackingNumber)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), req)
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

	err = qtx.DeleteBreachConsequence(ctx, breach.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, req)
	}

	for _, cTypeID := range req.ConsequenceTypeIDs {
		_, err = qtx.CreateBreachConsequence(ctx, db.CreateBreachConsequenceParams{
			BreachID:          breach.ID,
			ConsequenceTypeID: uuid.MustParse(cTypeID),
			ScaleID:           uuid.NullUUID{UUID: uuid.Nil, Valid: false},
			Notes:             utils.StringToNullString(req.Notes),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("unable to save breach consequence: %w", err), req)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), req)
	}

	return req.TrackingNumber, nil
}

func (s service) GetBreachConsequences(ctx context.Context, req httpRequests.PagedRequest) ([]BreachConsequenceResponse, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return nil, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}

	consequences, err := s.db.GetBreachConsequencesByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch breach consequences: %w", err), req.TrackingNumber)
	}

	resp := make([]BreachConsequenceResponse, 0)
	for _, c := range consequences {

		var scaleID *uuid.UUID
		if c.ScaleID.Valid {
			scaleID = &c.ScaleID.UUID
		} else {
			scaleID = nil
		}

		resp = append(resp, BreachConsequenceResponse{
			ID:                  c.ID,
			BreachID:            c.BreachID,
			ConsequenceTypeID:   c.ConsequenceTypeID,
			ConsequenceTypeName: c.ConsequenceTypeName,
			ConsequenceTypeDesc: utils.SQLNullStringToString(c.ConsequenceTypeDescription),
			ScaleID:             scaleID,
			ScaleValue:          fmt.Sprintf("%d", c.ScaleValue),
			ScaleName:           c.ScaleName,
			ScaleDescription:    c.ScaleDescription,
			Notes:               utils.SQLNullStringToString(c.Notes),
			CreatedAt:           c.CreatedAt.Format(time.DateTime),
			UpdatedAt:           c.UpdatedAt.Format(time.DateTime),
		})
	}

	return resp, nil
}

func (s service) SaveBreachPotentialHarms(ctx context.Context, req BreachPotentialHarmsRequest) (string, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}
	if len(req.HarmIDs) == 0 {
		return "", pkgError.ValidationError[any](fmt.Errorf("at least one harm_id is required"), req)
	}
	if strings.TrimSpace(req.FirstName) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf("firstName is required"), req)
	}
	if strings.TrimSpace(req.LastName) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf("lastName is required"), req)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[any](fmt.Errorf("breach not found"), req.TrackingNumber)
		}
		return "", pkgError.SQLError[any](err, req.TrackingNumber)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), req)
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

	err = qtx.DeleteBreachPotentialHarm(ctx, breach.ID)
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to delete breach potential harm: %w", err), req)
	}
	for _, harmID := range req.HarmIDs {
		_, err := qtx.CreateBreachPotentialHarm(ctx, db.CreateBreachPotentialHarmParams{
			BreachID:             breach.ID,
			HarmID:               utils.StringToUUID(harmID),
			SubmittedByFirstName: req.FirstName,
			SubmittedByLastName:  req.LastName,
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("unable to save breach potential harm: %w", err), req)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), req)
	}

	return req.TrackingNumber, nil
}

func (s service) GetBreachPotentialHarms(ctx context.Context, req httpRequests.PagedRequest) ([]BreachPotentialHarmResponse, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return nil, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}

	harms, err := s.db.GetBreachPotentialHarmsByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch breach potential harms: %w", err), req.TrackingNumber)
	}

	resp := make([]BreachPotentialHarmResponse, 0)
	for _, h := range harms {
		resp = append(resp, BreachPotentialHarmResponse{
			HarmID:      h.HarmID,
			HarmName:    h.HarmName,
			HarmDesc:    utils.SQLNullStringToString(h.HarmDescription),
			SubmittedBy: fmt.Sprintf("%s %s", h.SubmittedByFirstName, h.SubmittedByLastName),
			CreatedAt:   h.CreatedAt.Format(time.DateTime),
		})
	}

	return resp, nil
}

func (s service) CreateBreachAttachment(ctx context.Context, req CreateBreachAttachmentRequest) (CreateBreachAttachmentResponse, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return CreateBreachAttachmentResponse{}, pkgError.ValidationError[string](fmt.Errorf("trackingNumber is required"), req.TrackingNumber)
	}
	if strings.TrimSpace(req.Key) == "" {
		return CreateBreachAttachmentResponse{}, pkgError.ValidationError[string](fmt.Errorf("key is required"), req.Key)
	}
	if strings.TrimSpace(req.FileName) == "" {
		return CreateBreachAttachmentResponse{}, pkgError.ValidationError[string](fmt.Errorf("fileName is required"), req.FileName)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CreateBreachAttachmentResponse{}, pkgError.NotFoundError[string](fmt.Errorf("breach not found"), req.TrackingNumber)
		}
		return CreateBreachAttachmentResponse{}, pkgError.SQLError[string](err, req.TrackingNumber)
	}

	// Upsert attachment
	err = s.db.UpsertBreachAttachment(ctx, db.UpsertBreachAttachmentParams{
		BreachID: breach.ID,
		Key:      req.Key,
		FileName: req.FileName,
	})
	if err != nil {
		return CreateBreachAttachmentResponse{}, pkgError.SQLError[CreateBreachAttachmentRequest](err, req)
	}

	return CreateBreachAttachmentResponse{
		TrackingNumber: req.TrackingNumber,
	}, nil
}

func (s service) GetBreachAttachmentsByTrackingNumber(ctx context.Context, req httpRequests.PagedRequest) (GetBreachAttachmentsResponse, pkgError.Error) {
	trackingNumber := req.TrackingNumber
	if strings.TrimSpace(trackingNumber) == "" {
		return GetBreachAttachmentsResponse{}, pkgError.ValidationError[string](fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetBreachAttachmentsResponse{}, pkgError.NotFoundError[string](fmt.Errorf("breach not found"), trackingNumber)
		}
		return GetBreachAttachmentsResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	attachments, err := s.db.GetBreachAttachmentsByBreachID(ctx, breach.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetBreachAttachmentsResponse{
				TrackingNumber: trackingNumber,
				Attachments:    []BreachAttachmentResponse{},
			}, nil
		}
		return GetBreachAttachmentsResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	res := make([]BreachAttachmentResponse, len(attachments))
	for i, a := range attachments {
		res[i] = BreachAttachmentResponse{
			ID:        a.ID,
			Key:       a.Key,
			FileName:  a.FileName,
			CreatedAt: a.CreatedAt.Format(time.DateTime),
			UpdatedAt: a.UpdatedAt.Format(time.DateTime),
		}
	}

	return GetBreachAttachmentsResponse{
		TrackingNumber: trackingNumber,
		Attachments:    res,
	}, nil
}

func (s service) GetPotentialHarms(ctx context.Context, request httpRequests.PagedRequest) ([]PotentialHarmResponse, pkgError.Error) {
	harms, err := s.db.GetPotentialHarms(ctx)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch potential harms: %w", err), request)
	}

	resp := make([]PotentialHarmResponse, len(harms))
	for i, h := range harms {
		resp[i] = PotentialHarmResponse{
			ID:          h.ID.String(),
			Name:        h.Name,
			Description: utils.SQLNullStringToString(h.Description),
			CreatedAt:   h.CreatedAt.Format(time.DateTime),
		}
	}

	return resp, nil
}

func (s service) GetBreachConsequenceTypes(ctx context.Context, request httpRequests.PagedRequest) ([]BreachConsequenceTypeResponse, pkgError.Error) {
	types, err := s.db.GetBreachConsequenceTypes(ctx)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch breach consequence types: %w", err), request)
	}

	resp := make([]BreachConsequenceTypeResponse, len(types))
	for i, t := range types {
		resp[i] = BreachConsequenceTypeResponse{
			ID:          t.ID.String(),
			Name:        t.Name,
			Description: utils.SQLNullStringToString(t.Description),
			CreatedAt:   t.CreatedAt.Format(time.DateTime),
		}
	}

	return resp, nil
}

func (s service) validateDataOption(ctx context.Context, category utils.SingleDataCategoryRequest) (db.DataCollection, error) {
	dataCollection, err := s.db.GetDataCollectionByID(ctx, utils.StringToUUID(category.ItemId))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.DataCollection{}, fmt.Errorf("invalid item ID: %s", category.ItemId)
		}
		return db.DataCollection{}, err
	}

	valid, missing := checkIfElementsExists(category.Options, dataCollection.Options)
	if !valid {
		return db.DataCollection{}, fmt.Errorf("invalid option(s) '%s' for %s", missing, dataCollection.Name)
	}

	return dataCollection, nil
}

func checkIfElementsExists(optionsA []string, data pgtype.JSONB) (allExist bool, missing []string) {

	optionsB, err := utils.JSONBToStringSlice(data)
	if err != nil {

		return false, optionsA
	}

	bSet := make(map[string]struct{}, len(optionsB))
	for _, v := range optionsB {
		bSet[v] = struct{}{}
	}

	for _, v := range optionsA {
		if _, ok := bSet[v]; !ok {
			missing = append(missing, v)
		}
	}

	return len(missing) == 0, missing
}

func (s service) GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.CountBreaches(ctx, db.CountBreachesParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: request.UserId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(request.UserId)),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListBreaches(ctx, db.ListBreachesParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: request.UserId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(request.UserId)),
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]BreachResponse, 0)

	for _, item := range data {
		res = append(res, BreachResponse{
			ID:                  item.ID,
			TrackingNumber:      item.TrackingNumber,
			ApplicationID:       item.ApplicationID,
			ApplicationStatus:   item.ApplicationStatus,
			RegistryID:          item.RegistryID.UUID,
			FirstName:           item.FirstName,
			LastName:            item.LastName,
			EmailAddress:        item.EmailAddress,
			PhoneNumber:         item.PhoneNumber,
			OrganizationName:    item.OrganizationName,
			OrganizationEmail:   item.OrganizationEmail,
			OrganizationAddress: item.OrganizationAddress,
			OrganizationPhone:   utils.SQLNullStringToString(item.OrganizationPhone),
			VillageID:           item.VillageID,
			CreatedAt:           item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:           item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetUserBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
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

	count, err := s.db.CountBreaches(ctx, db.CountBreachesParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: true,
		UserID:    utils.NullUUID(user.ID()),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListBreaches(ctx, db.ListBreachesParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: true,
		UserID:    utils.NullUUID(user.ID()),
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]BreachResponse, 0)

	for _, item := range data {
		res = append(res, BreachResponse{
			ID:                  item.ID,
			TrackingNumber:      item.TrackingNumber,
			ApplicationID:       item.ApplicationID,
			ApplicationStatus:   item.ApplicationStatus,
			RegistryID:          item.RegistryID.UUID,
			FirstName:           item.FirstName,
			LastName:            item.LastName,
			EmailAddress:        item.EmailAddress,
			PhoneNumber:         item.PhoneNumber,
			OrganizationName:    item.OrganizationName,
			OrganizationEmail:   item.OrganizationEmail,
			OrganizationAddress: item.OrganizationAddress,
			OrganizationPhone:   utils.SQLNullStringToString(item.OrganizationPhone),
			VillageID:           item.VillageID,
			CreatedAt:           item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:           item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) Submit(ctx context.Context, request SubmitBreachRequest) (string, pkgError.Error) {
	if request.TrackingNumber == "" {
		return "", pkgError.ValidationError[SubmitBreachRequest](errors.New(
			"tracking number is required"), request)
	}

	breach, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[string](err, request.TrackingNumber)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "",
			pkgError.SQLError[SubmitBreachRequest](
				errors.New("unable to start transaction"), request)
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

	// Update status
	updatedApp, err := qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     breach.ApplicationID,
		Status: utils.ApplicationStatusSubmitted,
	})
	if err != nil {
		return "",
			pkgError.SQLError[SubmitBreachRequest](err, request)
	}

	batchResults := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: breach.ApplicationID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: breach.ApplicationID, UserType: "COMPLIANCE", ApprovalLevel: 1},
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
		return "", pkgError.SQLError[any](fmt.Errorf("failed to close batch: %w", err), request)
	}

	if hasError {
		return "", pkgError.SQLError[any](fmt.Errorf("one or more operations failed batch: %w", err), request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "",
			pkgError.SQLError[SubmitBreachRequest](
				errors.New("unable to commit transaction"), request)
	}

	return updatedApp.TrackingNumber, nil
}

func (s service) ApproveBreach(ctx context.Context, request ApproveBreachRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authenticated"), nil)
	}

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
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusUnderReview,
	})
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

	var emptyJson pgtype.JSONB
	_ = emptyJson.Set(nil)

	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusReviewed,
		Type:          string(task.Type),
		Data:          emptyJson,
		UserID:        user.ID(),
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to create status history"), request)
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
		// Check if we need to create director pending action
		hasTasks, err := qtx.ExistsUnApprovedTasksForApplication(ctx, app.ID)
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to check director tasks: %w", err), request)
		}

		hasPendingActions, err := qtx.ExistsPendingActionsForApplication(ctx, app.ID)
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to check director pending actions: %w", err), request)
		}

		// Only create director pending action if no existing tasks or pending actions
		if !hasTasks && !hasPendingActions {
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

	// Load signature
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("missing director signature"), request)
	}

	// Fetch complaint
	breach, err := s.db.GetBreachByApplicationID(ctx, app.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("complaint not found"), request)
	}

	registry, err := s.db.GetRegistryEntityById(ctx, breach.RegistryID.UUID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("registry not found"), request)
	}
	approvedAt := time.Now()
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx,
		"BREACH_INVESTIGATION_REPORT",
		app.TrackingNumber,
		map[string]any{
			"ApprovedAt": approvedAt.Format(time.RFC1123),
			"Organization": map[string]any{
				"Name":               breach.OrganizationName,
				"Phone":              breach.OrganizationPhone,
				"Email":              breach.OrganizationEmail,
				"Type":               registry.Name,
				"RegulatorName":      registry.Name,
				"RegistrationNumber": registry.PdpoRegistrationNumber,
			},

			"SignatorySignature": fmt.Sprintf(
				"%s/storage/preview?fileName=%s",
				s.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusReviewed,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to set final status"), request)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("commit failed: %w", err), request)
	}

	_ = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplaintApproved,
		Recipients: []external.Recipient{{
			Name:  fmt.Sprintf("%s %s", breach.FirstName, breach.LastName),
			Email: breach.EmailAddress,
			Phone: utils.FormatUgandanNumber(breach.PhoneNumber),
		}},
		Data: map[string]any{
			"name": fmt.Sprintf("%s %s", breach.FirstName, breach.LastName),
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Minio.Bucket, fileName),
		},
	})

	return app.TrackingNumber, nil
}
