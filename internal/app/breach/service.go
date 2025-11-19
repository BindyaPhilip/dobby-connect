package breach

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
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
	CreateBreach(ctx context.Context, request CreateBreachRequest) (CreateBreachResponse, pkgError.Error)
	GetBreachByTrackingNumber(ctx context.Context, trackingNumber string) (GetBreachResponse, pkgError.Error)
	SaveBreachDetailsAndSubjects(ctx context.Context, req BreachDetailsAndSubjectsRequest) (string, pkgError.Error)
	GetBreachDetailsAndSubjects(ctx context.Context, trackingNumber string) (GetBreachDetailsAndSubjectsResponse, pkgError.Error)
	SaveContainmentAndRecovery(ctx context.Context, req ContainmentRecoveryRequest) (string, pkgError.Error)
	GetContainmentAndRecovery(ctx context.Context, trackingNumber string) (ContainmentRecoveryResponse, pkgError.Error)
	GetConsequenceScales(ctx context.Context, request httpRequests.PagedRequest) ([]ConsequenceScaleResponse, pkgError.Error)
	SaveBreachConsequence(ctx context.Context, req BreachConsequenceRequest) (string, pkgError.Error)
	GetBreachConsequences(ctx context.Context, req BreachGetConsequencesRequest) ([]BreachConsequenceResponse, pkgError.Error)
	SaveBreachPotentialHarms(ctx context.Context, req BreachPotentialHarmsRequest) (string, pkgError.Error)
	GetBreachPotentialHarms(ctx context.Context, req BreachGetPotentialHarmsRequest) ([]BreachPotentialHarmResponse, pkgError.Error)
	CreateBreachAttachment(ctx context.Context, req CreateBreachAttachmentRequest) (CreateBreachAttachmentResponse, pkgError.Error)
	GetBreachAttachmentsByTrackingNumber(ctx context.Context, trackingNumber string) (GetBreachAttachmentsResponse, pkgError.Error)
	GetPotentialHarms(ctx context.Context, request httpRequests.PagedRequest) ([]PotentialHarmResponse, pkgError.Error)
	GetBreachConsequenceTypes(ctx context.Context, request httpRequests.PagedRequest) ([]BreachConsequenceTypeResponse, pkgError.Error)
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

func (s service) CreateBreach(ctx context.Context, request CreateBreachRequest) (CreateBreachResponse, pkgError.Error) {
	if request.EmailAddress == "" {
		return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](fmt.Errorf("email_address is required"), request)
	}

	if request.VillageID == "" {
		return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](fmt.Errorf("village_id is required"), request)
	}

	villageID := utils.StringToUUID(request.VillageID)

	var regID uuid.NullUUID
	var orgName, orgEmail, orgAddress, orgPhone sql.NullString
	if request.RegistryID != "" {
		parsedID := utils.StringToUUID(request.RegistryID)
		reg, err := s.db.GetRegistryEntityById(ctx, parsedID)
		if err != nil {
			return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](fmt.Errorf("invalid registry id"), request)
		}
		regID = uuid.NullUUID{UUID: reg.ID, Valid: true}
		orgName = sql.NullString{String: reg.Name, Valid: reg.Name != ""}
		orgEmail = sql.NullString{String: reg.Email, Valid: reg.Email != ""}
		orgAddress = sql.NullString{String: reg.StreetAddress, Valid: reg.StreetAddress != ""}
		orgPhone = sql.NullString{String: reg.Phone, Valid: reg.Phone != ""}
	} else {

		if strings.TrimSpace(request.OrganizationName) == "" {
			return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](
				fmt.Errorf("organization_name is required when registry_id is not provided"), request)
		}
		if strings.TrimSpace(request.OrganizationEmail) == "" {
			return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](
				fmt.Errorf("organization_email is required when registry_id is not provided"), request)
		}
		if strings.TrimSpace(request.OrganizationAddress) == "" {
			return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](
				fmt.Errorf("organization_address is required when registry_id is not provided"), request)
		}
		if strings.TrimSpace(request.OrganizationPhone) == "" {
			return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](
				fmt.Errorf("organization_phone is required when registry_id is not provided"), request)
		}

		orgName = sql.NullString{String: request.OrganizationName, Valid: request.OrganizationName != ""}
		orgEmail = sql.NullString{String: request.OrganizationEmail, Valid: request.OrganizationEmail != ""}
		orgAddress = sql.NullString{String: request.OrganizationAddress, Valid: request.OrganizationAddress != ""}
		orgPhone = sql.NullString{String: request.OrganizationPhone, Valid: request.OrganizationPhone != ""}
	}

	var appID uuid.UUID
	var trackingNumber string

	if request.TrackingNumber != "" {
		app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			return CreateBreachResponse{}, pkgError.ValidationError[CreateBreachRequest](fmt.Errorf("invalid tracking number"), request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
	} else {
		app, err := s.createApplication(ctx, utils.ApplicationTypeBreach, "BR")
		if err != nil {
			return CreateBreachResponse{}, pkgError.SQLError[CreateBreachRequest](err, request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
	}

	// Upsert breach
	_, err := s.db.UpsertBreach(ctx, db.UpsertBreachParams{
		ApplicationID:       appID,
		RegistryID:          regID,
		FirstName:           sql.NullString{String: request.FirstName, Valid: request.FirstName != ""},
		LastName:            sql.NullString{String: request.LastName, Valid: request.LastName != ""},
		EmailAddress:        request.EmailAddress,
		PhoneNumber:         sql.NullString{String: request.PhoneNumber, Valid: request.PhoneNumber != ""},
		OrganizationName:    orgName,
		OrganizationEmail:   orgEmail,
		OrganizationAddress: orgAddress,
		OrganizationPhone:   orgPhone,
		VillageID:           villageID,
	})
	if err != nil {
		return CreateBreachResponse{}, pkgError.SQLError[CreateBreachRequest](err, request)
	}

	return CreateBreachResponse{TrackingNumber: trackingNumber}, nil
}

func (s service) GetBreachByTrackingNumber(ctx context.Context, trackingNumber string) (GetBreachResponse, pkgError.Error) {
	if strings.TrimSpace(trackingNumber) == "" {
		return GetBreachResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetBreachResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("breach not found"), trackingNumber)
		}
		return GetBreachResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	return GetBreachResponse{
		ID:                  breach.ID,
		TrackingNumber:      breach.TrackingNumber,
		ApplicationID:       breach.ApplicationID,
		RegistryID:          breach.RegistryID.UUID,
		RegistryName:        utils.SQLNullStringToString(breach.RegistryName),
		RegistryEmail:       utils.SQLNullStringToString(breach.RegistryEmail),
		RegistryAddress:     utils.SQLNullStringToString(breach.RegistryAddress),
		RegistryPhone:       utils.SQLNullStringToString(breach.RegistryPhone),
		FirstName:           utils.SQLNullStringToString(breach.FirstName),
		LastName:            utils.SQLNullStringToString(breach.LastName),
		EmailAddress:        breach.EmailAddress,
		PhoneNumber:         utils.SQLNullStringToString(breach.PhoneNumber),
		OrganizationName:    utils.SQLNullStringToString(breach.OrganizationName),
		OrganizationEmail:   utils.SQLNullStringToString(breach.OrganizationEmail),
		OrganizationAddress: utils.SQLNullStringToString(breach.OrganizationAddress),
		OrganizationPhone:   utils.SQLNullStringToString(breach.OrganizationPhone),
		VillageID:           breach.VillageID,
		CreatedAt:           breach.CreatedAt.Format(time.DateTime),
		UpdatedAt:           breach.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) SaveBreachDetailsAndSubjects(ctx context.Context, req BreachDetailsAndSubjectsRequest) (string, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}
	if len(req.DataSubjects) == 0 {
		return "", pkgError.ValidationError[any](fmt.Errorf("dataSubjects are required"), req)
	}
	if len(req.PersonalDataAffected) == 0 {
		return "", pkgError.ValidationError[any](fmt.Errorf("personalDataAffected is required"), req)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[any](fmt.Errorf("breach not found"), req.TrackingNumber)
		}
		return "", pkgError.SQLError[any](err, req.TrackingNumber)
	}

	breachDate, err := time.Parse(time.DateTime, req.BreachDate)
	if err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("invalid breachDate format: %w", err), req)
	}

	affectedCountInt, err := strconv.Atoi(req.AffectedDataSubjects)
	if err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("invalid affectedDataSubjects: %w", err), req)
	}
	affectedCount := int32(affectedCountInt)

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
		BreachDate:                breachDate,
		Details:                   req.Details,
		LikelyCauses:              utils.StringToNullString(req.LikelyCauses),
		AffectedDataSubjectsCount: affectedCount,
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
		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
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

func (s service) GetBreachDetailsAndSubjects(ctx context.Context, trackingNumber string) (GetBreachDetailsAndSubjectsResponse, pkgError.Error) {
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
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf(
			"trackingNumber is required"), req)
	}
	if strings.TrimSpace(req.MeasuresBeforeBreach) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf(
			"measuresBeforeBreach is required"), req)
	}
	if strings.TrimSpace(req.RemedialActions) == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf(
			"remedialActions is required"), req)
	}
	if len(req.PreventiveMeasures) == 0 {
		return "", pkgError.ValidationError[any](fmt.Errorf(
			"at least one preventive measure is required"), req)
	}

	for i, pm := range req.PreventiveMeasures {
		if strings.TrimSpace(pm.Description) == "" {
			return "", pkgError.ValidationError[any](fmt.Errorf(
				"preventiveMeasures[%d].description is required", i), req)
		}
		if strings.TrimSpace(pm.ImplementationDate) == "" {
			return "", pkgError.ValidationError[any](fmt.Errorf(
				"preventiveMeasures[%d].implementationDate is required", i), req)
		}
		if _, err := time.Parse("2006-01-02", pm.ImplementationDate); err != nil {
			return "", pkgError.ValidationError[any](fmt.Errorf(
				"preventiveMeasures[%d].implementationDate must be in YYYY-MM-DD format: %w", i, err), req)
		}
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[any](fmt.Errorf("breach not found"), req.TrackingNumber)
		}
		return "", pkgError.SQLError[any](err, req.TrackingNumber)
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

func (s service) GetContainmentAndRecovery(ctx context.Context, trackingNumber string) (ContainmentRecoveryResponse, pkgError.Error) {
	if strings.TrimSpace(trackingNumber) == "" {
		return ContainmentRecoveryResponse{}, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ContainmentRecoveryResponse{}, pkgError.NotFoundError[any](fmt.Errorf("breach not found"), trackingNumber)
		}
		return ContainmentRecoveryResponse{}, pkgError.SQLError[any](err, trackingNumber)
	}

	record, err := s.db.GetContainmentRecoveryByBreachID(ctx, breach.ID)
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

	for _, cTypeID := range req.ConsequenceTypeIDs {
		_, err = qtx.UpsertBreachConsequence(ctx, db.UpsertBreachConsequenceParams{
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

func (s service) GetBreachConsequences(ctx context.Context, req BreachGetConsequencesRequest) ([]BreachConsequenceResponse, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return nil, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgError.NotFoundError[any](fmt.Errorf("breach not found"), req.TrackingNumber)
		}
		return nil, pkgError.SQLError[any](err, req.TrackingNumber)
	}

	consequences, err := s.db.GetBreachConsequencesWithDetailsByBreachID(ctx, breach.ID)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch breach consequences: %w", err), req.TrackingNumber)
	}

	resp := make([]BreachConsequenceResponse, len(consequences))
	for i, c := range consequences {

		var scaleID *uuid.UUID
		if c.ScaleID.Valid {
			scaleID = &c.ScaleID.UUID
		} else {
			scaleID = nil
		}

		resp[i] = BreachConsequenceResponse{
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
		}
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

	for _, harmID := range req.HarmIDs {
		err := qtx.UpsertBreachPotentialHarm(ctx, db.UpsertBreachPotentialHarmParams{
			BreachID:             breach.ID,
			HarmID:               uuid.MustParse(harmID),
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

func (s service) GetBreachPotentialHarms(ctx context.Context, req BreachGetPotentialHarmsRequest) ([]BreachPotentialHarmResponse, pkgError.Error) {
	if strings.TrimSpace(req.TrackingNumber) == "" {
		return nil, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgError.NotFoundError[any](fmt.Errorf("breach not found"), req.TrackingNumber)
		}
		return nil, pkgError.SQLError[any](err, req.TrackingNumber)
	}

	harms, err := s.db.GetBreachPotentialHarmsWithDetailsByBreachID(ctx, breach.ID)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch breach potential harms: %w", err), req.TrackingNumber)
	}

	resp := make([]BreachPotentialHarmResponse, len(harms))
	for i, h := range harms {
		resp[i] = BreachPotentialHarmResponse{
			HarmID:      h.HarmID,
			HarmName:    h.HarmName,
			HarmDesc:    utils.SQLNullStringToString(h.HarmDescription),
			SubmittedBy: fmt.Sprintf("%s %s", h.SubmittedByFirstName, h.SubmittedByLastName),
			CreatedAt:   h.CreatedAt.Format(time.DateTime),
		}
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

func (s service) GetBreachAttachmentsByTrackingNumber(ctx context.Context, trackingNumber string) (GetBreachAttachmentsResponse, pkgError.Error) {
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

func (s service) validateDataOption(ctx context.Context, category SingleDataCategoryRequest) (db.DataCollection, error) {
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
