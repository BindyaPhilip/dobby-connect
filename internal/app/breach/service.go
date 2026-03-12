package breach

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"

	"github.com/jackc/pgx/v4"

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
	CreateBreach(ctx context.Context, request CreateBreachRequest) (string, pkgError.Error)
	GetBreachByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (BreachResponse, pkgError.Error)
	SaveBreachDetailsAndSubjects(ctx context.Context, request BreachDetailsAndSubjectsRequest) (string, pkgError.Error)
	GetBreachDetailsAndSubjects(ctx context.Context, request httpRequests.PagedRequest) (GetBreachDetailsAndSubjectsResponse, pkgError.Error)
	SaveContainmentAndRecovery(ctx context.Context, request ContainmentRecoveryRequest) (string, pkgError.Error)
	GetContainmentAndRecovery(ctx context.Context, request httpRequests.PagedRequest) (ContainmentRecoveryResponse, pkgError.Error)
	SaveBreachConsequence(ctx context.Context, request BreachConsequenceRequest) (string, pkgError.Error)
	GetBreachConsequences(ctx context.Context, request httpRequests.PagedRequest) ([]BreachConsequenceResponse, pkgError.Error)
	SaveBreachPotentialHarms(ctx context.Context, request BreachPotentialHarmsRequest) (string, pkgError.Error)
	GetBreachPotentialHarms(ctx context.Context, request httpRequests.PagedRequest) ([]BreachPotentialHarmResponse, pkgError.Error)
	SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error)
	GetPotentialHarms(ctx context.Context, request httpRequests.PagedRequest) ([]PotentialHarmResponse, pkgError.Error)
	GetBreachConsequenceTypes(ctx context.Context, request httpRequests.PagedRequest) ([]BreachConsequenceTypeResponse, pkgError.Error)
	GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	ListBreachesUnderInvestigation(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	Submit(ctx context.Context, request SubmitBreachRequest) (string, pkgError.Error)
	GetBreachReport(ctx context.Context, request httpRequests.PagedRequest) (BreachReportResponse, pkgError.Error)
}

func NewBreachServiceImpl(db *internalSql.SqlDB, config *config.Config,
	docfyService external.DocfyService,
	notificationClient external.NotificationClient,
	applicationService application.ApplicationServiceImpl,
	attachmentService attachments.AttachmentServiceImpl,
) BreachServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		notificationClient: notificationClient,
		applicationService: applicationService,
		attachmentService:  attachmentService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
	applicationService application.ApplicationServiceImpl
	attachmentService  attachments.AttachmentServiceImpl
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetBreachByTrackingNumberRow, error) {

	breach, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetBreachByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if breach.ApplicationStatus != utils.ApplicationStatusDraft && breach.ApplicationStatus != utils.ApplicationStatusQueried && breach.ApplicationStatus != utils.ApplicationStatusPaymentFailed {
		return db.GetBreachByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the status is: %s", breach.ApplicationStatus)), nil)
	}

	return breach, nil
}

func (s service) CreateBreach(ctx context.Context, request CreateBreachRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	var appID, registryID uuid.UUID
	var trackingNumber string
	if request.TrackingNumber == "" {
		var err error
		app, err := s.applicationService.CreateApplication(ctx, utils.NullUUID(user.ID()), db.ApplicationTypeBREACH, "BR")
		if err != nil {
			return "", pkgError.SQLError[any](err, nil)
		}
		registry, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[CreateBreachRequest](err, request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
		registryID = registry.ID
	} else {
		breach, err := s.canUpdate(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[CreateBreachRequest](err, request)
		}
		appID = breach.ApplicationID
		registryID = breach.RegistryID
		trackingNumber = breach.TrackingNumber
	}
	_, err := s.db.UpsertBreach(ctx, db.UpsertBreachParams{
		ApplicationID: appID,
		RegistryID:    registryID,
	})
	if err != nil {
		return "", pkgError.SQLError[CreateBreachRequest](err, request)
	}

	return trackingNumber, nil
}

func (s service) GetBreachByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (BreachResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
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
		ID:                item.ID,
		TrackingNumber:    item.TrackingNumber,
		ApplicationID:     item.ApplicationID,
		ApplicationStatus: item.ApplicationStatus,
		RegistryID:        item.RegistryID,
		IdentifiersScale:  item.IdentifiersScale,
		HarmsScale:        item.HarmsScale,
		Gravity:           item.IdentifiersScale + item.HarmsScale,
		Name:              item.Name,
		Email:             item.Email,
		Phone:             item.Phone,
		Address:           item.StreetAddress,
		VillageID:         item.VillageID,
		Comment:           utils.SQLNullStringToString(item.Comment),
		DppComment:        utils.SQLNullStringToString(item.DppComment),
		DppReportFilename: utils.SQLNullStringToString(item.DppReportFilename),
		CreatedAt:         item.CreatedAt.Format(time.DateTime),
		UpdatedAt:         item.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) SaveBreachDetailsAndSubjects(ctx context.Context, request BreachDetailsAndSubjectsRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[CreateBreachRequest](err, request)
	}
	breach, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	// Start transaction
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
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
		DataSources:               utils.StringSliceToJsonB(request.DataSubjects),
		BreachDate:                utils.StringToTime(request.BreachDate),
		Details:                   request.Details,
		LikelyCauses:              utils.StringToNullString(request.LikelyCauses),
		AffectedDataSubjectsCount: request.AffectedDataSubjects,
		IndividualsAware:          request.IndividualsAware,
		AwarenessMethod:           utils.StringToNullString(request.AwarenessMethod),
		AwarenessDetails:          utils.StringToNullString(request.AwarenessDetails),
		IndividualsComplained:     request.IndividualsComplained,
		HasMediaCoverage:          request.HasMediaCoverage,
		MediaCoverageLink:         utils.StringToNullString(request.MediaCoverageLink),
		ComplaintDetails:          utils.StringToNullString(request.ComplaintDetails),
		ReportedToAuthorities:     request.ReportedToAuthorities,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to save breach details: %w", err), request)
	}

	err = qtx.DeleteBreachDataCollectionsByBreachID(ctx, breach.ID)
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to delete breach data collections: %w", err), request)
	}

	// Insert breach_data_collections (personal data affected)
	for position, item := range request.PersonalDataAffected {
		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}
		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
			return "", pkgError.ValidationError[any](fmt.Errorf("invalid data collection scope: %s", dataCollection.Scope), request)
		}
		err = qtx.CreateBreachDataCollection(ctx, db.CreateBreachDataCollectionParams{
			BreachID:          breach.ID,
			DataCollectionID:  dataCollection.ID,
			Name:              dataCollection.Name,
			Options:           utils.StringSliceToJsonB(item.Options),
			OtherDataCategory: utils.StringToNullString(item.OtherDataCategory),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to save personal data affected at position %d: %s:%w", position, dataCollection.Name, err), request)
		}
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetBreachDetailsAndSubjects(ctx context.Context, request httpRequests.PagedRequest) (GetBreachDetailsAndSubjectsResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if strings.TrimSpace(trackingNumber) == "" {
		return GetBreachDetailsAndSubjectsResponse{}, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), nil)
	}

	breach, err := s.db.GetBreachByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.NotFoundError[any](fmt.Errorf("breach not found"), request)
		}
		return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](err, request)
	}

	// Get breach details
	details, err := s.db.GetBreachDetailsByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.NotFoundError[any](fmt.Errorf("breach details not found"), request)
		}
		return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](err, request)
	}

	dbCollections, err := s.db.GetBreachDataCollectionsByBreachID(ctx, details.BreachID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			dbCollections = []db.BreachDataCollection{}
		} else {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](err, request)
		}
	}

	personalData := make([]utils.SingleDataCategoryResponse, len(dbCollections))
	for i, pd := range dbCollections {
		options, err := utils.JSONBToStringSlice(pd.Options)
		if err != nil {
			return GetBreachDetailsAndSubjectsResponse{}, pkgError.SQLError[any](fmt.Errorf("failed to parse personal data options"), request)
		}
		personalData[i] = utils.SingleDataCategoryResponse{
			ItemId:            pd.DataCollectionID,
			ItemName:          pd.Name,
			Options:           options,
			OtherDataCategory: utils.SQLNullStringToString(pd.OtherDataCategory),
		}
	}
	subjects, _ := utils.JSONBToStringSlice(details.DataSources)

	resp := GetBreachDetailsAndSubjectsResponse{
		TrackingNumber:        request.TrackingNumber,
		BreachDate:            details.BreachDate.Format(time.DateOnly),
		Details:               details.Details,
		DataSubjects:          subjects,
		LikelyCauses:          utils.SQLNullStringToString(details.LikelyCauses),
		AffectedDataSubjects:  details.AffectedDataSubjectsCount,
		IndividualsAware:      details.IndividualsAware,
		AwarenessMethod:       utils.SQLNullStringToString(details.AwarenessMethod),
		AwarenessDetails:      utils.SQLNullStringToString(details.AwarenessDetails),
		IndividualsComplained: details.IndividualsComplained,
		ComplaintDetails:      utils.SQLNullStringToString(details.ComplaintDetails),
		ReportedToAuthorities: details.ReportedToAuthorities,
		IdentifierScale:       breach.IdentifiersScale,
		HarmsScale:            breach.HarmsScale,
		Gravity:               breach.IdentifiersScale + breach.HarmsScale,
		PersonalDataAffected:  personalData,
		HasMediaCoverage:      details.HasMediaCoverage,
		MediaCoverageLink:     utils.SQLNullStringToString(details.MediaCoverageLink),
	}

	return resp, nil
}

func (s service) SaveContainmentAndRecovery(ctx context.Context, request ContainmentRecoveryRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	breach, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	preventiveMeasuresJSON, err := json.Marshal(request.PreventiveMeasures)
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to marshal preventive measures: %w", err), request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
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
		MeasuresBeforeBreach:   request.MeasuresBeforeBreach,
		PreventiveMeasures:     utils.ByteArrayToJsonB(preventiveMeasuresJSON),
		RemedialActions:        request.RemedialActions,
		MinimizedEffectTaken:   request.MinimizedEffectTaken,
		MinimizedEffectDetails: utils.StringToNullString(request.MinimizedEffectDetails),
		DataRecovered:          request.DataRecovered,
		DataRecoveryDetails:    utils.StringToNullString(request.DataRecoveryDetails),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to save containment/recovery info: %w", err), request)
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to commit transaction: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetContainmentAndRecovery(ctx context.Context, request httpRequests.PagedRequest) (ContainmentRecoveryResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if strings.TrimSpace(trackingNumber) == "" {
		return ContainmentRecoveryResponse{}, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	record, err := s.db.GetContainmentRecoveryByTrackingNumber(ctx, request.TrackingNumber)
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

func (s service) SaveBreachConsequence(ctx context.Context, request BreachConsequenceRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	breach, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to update consequence breach: %w", err), request)
	}
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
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
		return "", pkgError.SQLError[any](err, request)
	}

	for position, cTypeID := range request.ConsequenceTypeIDs {
		consequenceType, err := qtx.GetBreachConsequenceTypeById(ctx, utils.StringToUUID(cTypeID))
		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Unable to obtain consequence type with id %s at position %d: %w", cTypeID, position, err), request)
		}
		_, err = qtx.CreateBreachConsequence(ctx, db.CreateBreachConsequenceParams{
			BreachID:          breach.ID,
			ConsequenceTypeID: consequenceType.ID,
			Notes:             utils.StringToNullString(request.Notes),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("unable to save breach consequence: %w at position %d", err, position), request)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetBreachConsequences(ctx context.Context, request httpRequests.PagedRequest) ([]BreachConsequenceResponse, pkgError.Error) {
	if strings.TrimSpace(request.TrackingNumber) == "" {
		return nil, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), request)
	}

	consequences, err := s.db.GetBreachConsequencesByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch breach consequences: %w", err), request.TrackingNumber)
	}

	resp := make([]BreachConsequenceResponse, 0)
	for _, c := range consequences {

		resp = append(resp, BreachConsequenceResponse{
			ID:                  c.ID,
			BreachID:            c.BreachID,
			ConsequenceTypeID:   c.ConsequenceTypeID,
			ConsequenceTypeDesc: c.ConsequenceTypeDescription,
			Notes:               utils.SQLNullStringToString(c.Notes),
			CreatedAt:           c.CreatedAt.Format(time.DateTime),
			UpdatedAt:           c.UpdatedAt.Format(time.DateTime),
		})
	}

	return resp, nil
}

func (s service) SaveBreachPotentialHarms(ctx context.Context, request BreachPotentialHarmsRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	breach, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request.TrackingNumber)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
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
		return "", pkgError.SQLError[any](fmt.Errorf("unable to delete breach potential harm: %w", err), request)
	}
	for position, harmID := range request.HarmIDs {
		harm, err := qtx.GetPotentialHarmById(ctx, utils.StringToUUID(harmID))
		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Unable to find harm at position %d", position), request)
		}
		_, err = qtx.CreateBreachPotentialHarm(ctx, db.CreateBreachPotentialHarmParams{
			BreachID:             breach.ID,
			HarmID:               harm.ID,
			Scale:                harm.Scale,
			SubmittedByFirstName: request.FirstName,
			SubmittedByLastName:  request.LastName,
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("unable to save breach potential harm at position %d: %w", position, err), request)
		}
	}
	var scale int64
	scale = 1
	allOptions := make([]string, 0)
	dbCollections, err := qtx.GetBreachDataCollectionsByBreachID(ctx, breach.ID)
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to obtain collections %w", err), request)
	}

	for _, pd := range dbCollections {
		options, err := utils.JSONBToStringSlice(pd.Options)
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to parse personal data options"), request)
		}
		for _, opt := range options {
			allOptions = append(allOptions, opt)
		}
	}

	if utils.ArrayContainsString(allOptions, "First Name") {
		scale = 1
	}
	if utils.ArrayContainsString(allOptions, "First Name") &&
		utils.ArrayContainsString(allOptions, "Last Name") {
		scale = 2
	}
	if utils.ArrayContainsString(allOptions, "First Name") &&
		utils.ArrayContainsString(allOptions, "Last Name") &&
		utils.ArrayContainsString(allOptions, "Date of Birth") {
		scale = 3
	}

	if utils.ArrayContainsString(allOptions, "First Name") &&
		utils.ArrayContainsString(allOptions, "Last Name") &&
		utils.ArrayContainsString(allOptions, "Date of Birth") &&
		(utils.ArrayContainsString(allOptions, "Racial or ethnic origin") ||
			utils.ArrayContainsString(allOptions, "Genetic data") ||
			utils.ArrayContainsString(allOptions, "Health status or medical records") ||
			utils.ArrayContainsString(allOptions, "Political opinion") ||
			utils.ArrayContainsString(allOptions, "Biometric data") ||
			utils.ArrayContainsString(allOptions, "Sexual life details") ||
			utils.ArrayContainsString(allOptions, "Racial or ethnic origin") ||
			utils.ArrayContainsString(allOptions, "Religious or philosophical beliefs") ||
			utils.ArrayContainsString(allOptions, "Financial information") ||
			utils.ArrayContainsString(allOptions, "Trade union membership")) {
		scale = 4
	}

	_, err = qtx.UpdateBreachGravityById(ctx, db.UpdateBreachGravityByIdParams{
		ID:               breach.ID,
		IdentifiersScale: scale,
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.Errorf("Unable to update breach gravity:%w", err), request)
	}
	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetBreachPotentialHarms(ctx context.Context, request httpRequests.PagedRequest) ([]BreachPotentialHarmResponse, pkgError.Error) {
	if strings.TrimSpace(request.TrackingNumber) == "" {
		return nil, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), request)
	}

	harms, err := s.db.GetBreachPotentialHarmsByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return nil, pkgError.SQLError[any](fmt.Errorf("failed to fetch breach potential harms: %w", err), request.TrackingNumber)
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
func (s service) SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error) {
	_, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	return s.attachmentService.SaveAttachments(ctx, request)
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error) {
	return s.attachmentService.GetAttachments(ctx, request)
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
			Scale:       h.Scale,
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
			Description: t.Description,
			Type:        t.Type,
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

	valid, missing := utils.CheckIfElementsExists(category.Options, dataCollection.Options)
	if !valid {
		return db.DataCollection{}, fmt.Errorf("invalid option(s) '%s' for %s", missing, dataCollection.Name)
	}

	return dataCollection, nil
}
func (s service) GetUserBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterBreaches(ctx, user.ID(), request)
}

func (s service) GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterBreaches(ctx, uuid.Nil, request)
}
func (s service) FilterBreaches(ctx context.Context, userId uuid.UUID, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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
		HasUserID: userId != uuid.Nil,
		UserID:    utils.NullUUID(userId),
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

	res := make([]BreachResponse, 0)

	for _, item := range data {
		res = append(res, BreachResponse{
			ID:                item.ID,
			TrackingNumber:    item.TrackingNumber,
			ApplicationID:     item.ApplicationID,
			ApplicationStatus: item.ApplicationStatus,
			RegistryID:        item.RegistryID,
			Handlers:          item.Handlers,
			IdentifiersScale:  item.IdentifiersScale,
			HarmsScale:        item.HarmsScale,
			Gravity:           item.IdentifiersScale + item.HarmsScale,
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
func (s service) ListBreachesUnderInvestigation(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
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

	count, err := s.db.CountBreachesUnderInvestigation(ctx, db.CountBreachesUnderInvestigationParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListBreachesUnderInvestigation(ctx, db.ListBreachesUnderInvestigationParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]BreachUnderInvestigationResponse, 0)

	for _, item := range data {
		res = append(res, BreachUnderInvestigationResponse{
			ID:                item.ID,
			TrackingNumber:    item.TrackingNumber,
			ApplicationID:     item.ApplicationID,
			ApplicationStatus: item.ApplicationStatus,
			RegistryID:        item.RegistryID,
			Handlers:          item.Handlers,
			IdentifiersScales: item.IdentifiersScale,
			HarmsScale:        item.HarmsScale,
			Gravity:           item.IdentifiersScale + item.HarmsScale,
			Name:              item.Name,
			Email:             item.Email,
			Phone:             item.Phone,
			Address:           item.StreetAddress,
			VillageID:         item.VillageID,
			DppComment:        utils.SQLNullStringToString(item.DppComment),
			Comment:           utils.SQLNullStringToString(item.Comment),
			DppReportFilename: utils.SQLNullStringToString(item.DppReportFilename),
			CreatedAt:         item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:         item.ApplicationUpdatedAt.Format(time.DateTime),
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

	user, err := utils.ResolveUser(ctx)
	if err != nil {
		return "", pkgError.ValidationError[SubmitBreachRequest](err, request)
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

	updatedApp, err := qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     breach.ApplicationID,
		Status: utils.ApplicationStatusSubmitted,
	})
	if err != nil {
		return "",
			pkgError.SQLError[SubmitBreachRequest](err, request)
	}
	var data pgtype.JSONB
	data.Set(nil)
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: breach.ApplicationID,
		Status:        utils.ApplicationStatusSubmitted,
		Data:          data,
		Type:          "USER",
		UserID:        utils.NullUUID(uuid.Nil),
		Level:         1,
		Description:   utils.StringToNullString("Application submitted"),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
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

	return updatedApp.TrackingNumber, nil
}

func (s service) GetBreachReport(ctx context.Context, request httpRequests.PagedRequest) (BreachReportResponse, pkgError.Error) {
	if strings.TrimSpace(request.TrackingNumber) == "" {
		return BreachReportResponse{}, pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), nil)
	}

	reportJSON, err := s.db.GetBreachReportByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BreachReportResponse{}, pkgError.NotFoundError[any](fmt.Errorf("breach not found"), request)
		}
		return BreachReportResponse{}, pkgError.SQLError[any](err, request)
	}

	var report BreachReportResponse
	if reportJSON.Status == 2 { // pgtype.Present == 2
		if err = json.Unmarshal(reportJSON.Bytes, &report); err != nil {
			return BreachReportResponse{}, pkgError.InternalError[any](fmt.Errorf("failed to parse breach report"), nil)
		}
	}

	return report, nil
}
