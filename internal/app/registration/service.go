package registration

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/jackc/pgx/v4"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/configurations"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/adminunitcache"

	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/pkg/errors"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
)

type RegistrationServiceImpl interface {
	SaveEntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, pkgError.Error)
	SaveIndividualDetails(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error)
	SaveDpoDetails(ctx context.Context, request DpoDetailsRequest) (string, pkgError.Error)
	SaveDataCategories(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error)
	SaveChildrenDataCollection(ctx context.Context, request ChildrenDataCategoryRequest) (string, pkgError.Error)
	SaveDataCollectionPurpose(ctx context.Context, request DataCollectionPurposeRequest) (string, pkgError.Error)
	SaveDataDisclosure(ctx context.Context, request DataDisclosureTransferRequest) (string, pkgError.Error)
	SaveSecurityMeasures(ctx context.Context, request SecurityMeasuresRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error)

	GetRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRegistrationResponse(ctx context.Context, request httpRequests.PagedRequest) (RegistrationResponse, pkgError.Error)
	GetDPODetails(ctx context.Context, request httpRequests.PagedRequest) (DpoDetailsResponse, pkgError.Error)
	GetDataCategories(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error)
	GetChildrenData(ctx context.Context, request httpRequests.PagedRequest) (ChildrenDataCategoryResponse, pkgError.Error)
	GetDataCollectionPurpose(ctx context.Context, request httpRequests.PagedRequest) (DataCollectionPurposeResponse, pkgError.Error)
	GetDataDisclosure(ctx context.Context, request httpRequests.PagedRequest) (DataDisclosureTransferResponse, pkgError.Error)
	GetSecurityMeasures(ctx context.Context, request httpRequests.PagedRequest) (SecurityMeasuresResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error)
	GetEntityDetails(ctx context.Context, request httpRequests.PagedRequest) (EntityRegistrationResponse, pkgError.Error)
	GetIndividualDetails(ctx context.Context, request httpRequests.PagedRequest) (IndividualRegistrationResponse, pkgError.Error)
	GetPreview(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	GetForm3(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)

	StartRenewal(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	StartChangeOfParticulars(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	Submit(ctx context.Context, request SubmitRequest) (string, pkgError.Error)

	GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) ([]ChangeResponse, pkgError.Error)
	CheckNameChanged(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgError.Error)
}

func NewRegistrationServiceImpl(db *internalSql.SqlDB,
	config *config.Config,
	applicationService application.ApplicationServiceImpl,
	addressService addresses.AddressServiceImpl,
	attachmentService attachments.AttachmentServiceImpl,
	docfyService external.DocfyService) RegistrationServiceImpl {

	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		applicationService: applicationService,
		addressService:     addressService,
		attachmentService:  attachmentService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	applicationService application.ApplicationServiceImpl
	addressService     addresses.AddressServiceImpl
	attachmentService  attachments.AttachmentServiceImpl
}

func compareNullUUID(oldUUID, newUUID uuid.NullUUID) bool {
	if !oldUUID.Valid && !newUUID.Valid {
		return true // both are null
	}
	if oldUUID.Valid != newUUID.Valid {
		return false // one is null, other is not
	}
	return oldUUID.UUID == newUUID.UUID
}

func (s service) GetDataCollectionPurpose(ctx context.Context, request httpRequests.PagedRequest) (DataCollectionPurposeResponse, pkgError.Error) {

	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DataCollectionPurposeResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required! "), nil)
	}

	reg, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCollectionPurposeResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number "), request.TrackingNumber)
		}
		return DataCollectionPurposeResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	purpose, err := s.db.GetRegistrationDataCollectionPurposeByRegistrationId(ctx, reg.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCollectionPurposeResponse{}, pkgError.ValidationError[any](errors.New("Purpose for data collection not submitted for this tracking number! "), reg.ID)
		}
	}

	dbLaws, err := s.db.ListRegistrationDataCollectionLawsByRegistrationId(ctx, reg.ID)
	if err != nil {
		return DataCollectionPurposeResponse{}, pkgError.SQLError[any](err, request)
	}

	laws := make([]LawForDataCollectionResponse, len(dbLaws))
	for i, law := range dbLaws {
		laws[i] = LawForDataCollectionResponse{
			Id:      law.ID,
			LawId:   law.LawID,
			LawName: law.LawName,
		}
	}

	return DataCollectionPurposeResponse{
		TrackingNumber:        reg.TrackingNumber,
		Purpose:               parseDataCollectionPurposes(purpose.Purpose),
		LawsForDataCollection: laws,
		RetentionPeriod:       purpose.RetentionPeriod,
		OtherLawDescription: 	utils.SQLNullStringToString(purpose.OtherLawDescription),
	}, nil
}

func (s service) SaveDataCollectionPurpose(ctx context.Context, request DataCollectionPurposeRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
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
	payload, err := marshalDataCollectionPurposes(request.Purpose)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	_, err = qtx.UpsertRegistrationDataCollectionPurpose(ctx, db.UpsertRegistrationDataCollectionPurposeParams{
		RegistrationID:  reg.ID,
		Purpose:         payload,
		RetentionPeriod: request.RetentionPeriod,
		OtherLawDescription:   utils.StringToNullString(request.OtherLawDescription),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	err = qtx.DeleteRegistrationDataCollectionLawByRegistrationId(ctx, reg.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for position, lawId := range request.LawsForDataCollection {
		law, err := qtx.GetLawForDataCollectionById(ctx, utils.StringToUUID(lawId))
		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Failed to find law at position %d:%v", position, err)), request)
		}

		_, err = qtx.CreateRegistrationDataCollectionLaw(ctx, db.CreateRegistrationDataCollectionLawParams{
			RegistrationID: reg.ID,
			LawID:          law.ID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Failed to create data collection position %d:%v", position, err)), request)
		}
	}

	if reg.ApplicationType != db.ApplicationTypeREGISTRATION {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}
		lastCertificate, err := qtx.GetLastCertificateByUserID(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		oldRegistration, _ := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)

		oldPurpose, err := qtx.GetRegistrationDataCollectionPurposeByRegistrationId(ctx, oldRegistration.ID)

		oldPurposes := parseDataCollectionPurposes(oldPurpose.Purpose)
		if !utils.CompareStringSlices(oldPurposes, request.Purpose) {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: reg.ApplicationID,
				Section:       "DATA_COLLECTION_PURPOSE",
				FieldName: "Purpose",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldPurposes,
					NewValue: request.Purpose,
				}),
			})
		}


		if oldPurpose.RetentionPeriod != request.RetentionPeriod {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: reg.ApplicationID,
				Section:       "DATA_COLLECTION_PURPOSE",
				FieldName:     "RetentionPeriod",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldPurpose.RetentionPeriod,
					NewValue: request.RetentionPeriod}),
			})
		}

		oldLaws, _ := qtx.ListRegistrationDataCollectionLawsByRegistrationId(ctx, oldRegistration.ID)
		laws, _ := qtx.ListRegistrationDataCollectionLawsByRegistrationId(ctx, reg.ID)

		oldLawNames := make([]string, len(oldLaws))
		newLawNames := make([]string, len(laws))
		for i, lawName := range oldLaws {
			oldLawNames[i] = lawName.LawName
		}
		for i, lawName := range laws {
			newLawNames[i] = lawName.LawName
		}
		if !utils.CompareStringSlices(oldLawNames, newLawNames) {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: reg.ApplicationID,
				Section:       "DATA_COLLECTION_PURPOSE",
				FieldName:     "Laws",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldLawNames,
					NewValue: newLawNames}),
			})

		}
		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return reg.TrackingNumber, nil
}

func (s service) createDataCollectionChanges(
	ctx context.Context,
	registration db.GetRegistrationByTrackingNumberRow,
	oldRegistration db.GetRegistrationByApplicationIDRow,
	registryID uuid.UUID,
	qtx *db.Queries,
	section, scope string,
	changes []db.CreateChangesMadeBatchParams,
) []db.CreateChangesMadeBatchParams {

	oldData, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: oldRegistration.ID,
		Scope:          scope,
	})
	if err != nil {
		// log + return current changes or handle
	}

	oldMap := make(map[string][]string)
	for _, item := range oldData {
		opts, err := utils.JSONBToStringSlice(item.Options)
		if err != nil {
			// log error
			opts = []string{}
		}
		oldMap[item.Name] = opts
	}

	newData, err := qtx.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          scope,
	})
	if err != nil {
		// log + return current changes
	}

	newMap := make(map[string][]string)
	for _, item := range newData {
		opts, err := utils.JSONBToStringSlice(item.Options)
		if err != nil {
			// log error
			opts = []string{}
		}
		newMap[item.Name] = opts
	}

	// Union of all keys
	allKeys := make(map[string]struct{})
	for k := range oldMap {
		allKeys[k] = struct{}{}
	}
	for k := range newMap {
		allKeys[k] = struct{}{}
	}

	for key := range allKeys {
		oldOpts, oldExists := oldMap[key]
		newOpts, newExists := newMap[key]

		if !oldExists {
			oldOpts = []string{}
		}
		if !newExists {
			newOpts = []string{}
		}

		changed := false

		if !oldExists || !newExists {
			changed = true
		} else if !utils.CompareStringSlices(oldOpts, newOpts) { // or unordered version
			changed = true
		}

		if changed {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    registryID,
				ApplicationID: registration.ApplicationID,
				Section:       section,
				FieldName:     key,
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldOpts,
					NewValue: newOpts,
				}),
			})
		}
	}

	return changes
}

func (s service) SaveChildrenDataCollection(ctx context.Context, request ChildrenDataCategoryRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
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

			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	err = qtx.DeleteRegistrationDataCollectionsByIdAndScope(ctx, db.DeleteRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: reg.ID,
		Scope:          utils.DataCollectionScopeChildren,
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for _, item := range request.DataCategories {

		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		if dataCollection.Scope != utils.DataCollectionScopeChildren {
			return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid data collection scope: %s, its not for children", dataCollection.Scope)), request)
		}

		_, err = qtx.CreateRegistrationDataCollection(ctx, db.CreateRegistrationDataCollectionParams{
			RegistrationID:    reg.ID,
			DataCollectionID:  dataCollection.ID,
			Name:              dataCollection.Name,
			Options:           utils.StringSliceToJsonB(item.Options),
			OtherDataCategory: utils.StringToNullString(item.OtherDataCategory),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save children data collection point: %s", dataCollection.Name)), request)
		}
	}

	if reg.ApplicationType != db.ApplicationTypeREGISTRATION {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}
		lastCertificate, _ := qtx.GetLastCertificateByUserID(ctx, user.ID())

		oldRegistration, _ := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)

		changes = s.createDataCollectionChanges(ctx,
			reg,
			oldRegistration,
			lastCertificate.RegistryID,
			qtx, "CHILDREN_DATA",
			utils.DataCollectionScopeChildren, changes)
		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveDataCategories(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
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

			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	err = qtx.UpdateRegistrationDataSources(ctx, db.UpdateRegistrationDataSourcesParams{
		ID:               reg.ID,
		DataSources:      utils.StringSliceToJsonB(request.DataSources),
		OtherDescription: utils.StringToNullString(request.OtherDescription),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = qtx.DeleteRegistrationDataCollectionsByIdAndScope(ctx, db.DeleteRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: reg.ID,
		Scope:          utils.DataCollectionScopePersonalData,
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for _, item := range request.DataCategories {

		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
			return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid data collection scope: %s", dataCollection.Scope)), request)
		}

		_, err = qtx.CreateRegistrationDataCollection(ctx, db.CreateRegistrationDataCollectionParams{
			RegistrationID:    reg.ID,
			DataCollectionID:  dataCollection.ID,
			Name:              dataCollection.Name,
			OtherDataCategory: utils.StringToNullString(item.OtherDataCategory),
			Options:           utils.StringSliceToJsonB(item.Options),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data collection point: %s", dataCollection.Name)), request)
		}
	}

	if reg.ApplicationType != db.ApplicationTypeREGISTRATION {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}

		lastCertificate, _ := qtx.GetLastCertificateByUserID(ctx, user.ID())

		oldRegistration, _ := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)

		if !utils.CompareJsonStringSlices(oldRegistration.DataSources, reg.DataSources) {
			oldValues, _ := utils.JSONBToStringSlice(oldRegistration.DataSources)
			newValues, _ := utils.JSONBToStringSlice(reg.DataSources)
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: reg.ApplicationID,
				Section:       "DATA_CATEGORIES",
				FieldName:     "Data Sources",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldValues,
					NewValue: newValues,
				})})
		}

		changes = s.createDataCollectionChanges(ctx,
			reg,
			oldRegistration,
			lastCertificate.RegistryID,
			qtx, "DATA_CATEGORIES",
			utils.DataCollectionScopePersonalData, changes)
		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveDpoDetails(ctx context.Context, request DpoDetailsRequest) (string, pkgError.Error) {
	registration, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	villageId := utils.StringToUUID(request.VillageID)
	if request.VillageID != "" {
		err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, villageId, "VILLAGE")
		if err != nil {
			return "", pkgError.ValidationError[DpoDetailsRequest](err, request)
		}
	}
	countryId := utils.StringToUUID(request.CountryID)
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, countryId, "COUNTRY")
	if err != nil {
		return "", pkgError.ValidationError[DpoDetailsRequest](err, request)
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

	dpo, err := qtx.CreateDPODetail(ctx, db.CreateDPODetailParams{
		Email:             request.Email,
		Phone:             request.Phone,
		Type:              request.Type,
		FirstName:         request.FirstName,
		LastName:          request.LastName,
		CountryID:         countryId,
		Address:           utils.StringToNullString(request.AddressDescription),
		YearsOfExperience: request.YearsOfExperience,
		OtherTitles:       utils.StringSliceToJsonB(request.OtherTitles),
		RegistrationID:    registration.ID,
		VillageID:         utils.NullUUID(villageId),
		TitleID:           utils.StringToUUID(request.TitleID),
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.Errorf("Unable to save dpo detail %w", err), request)
	}

	err = qtx.DeleteDPOMembership(ctx, dpo.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to save dpo detail "), request)
	}
	for _, memberShipId := range request.Memberships {
		_, err := qtx.CreateDPOMembership(ctx, db.CreateDPOMembershipParams{
			DpoDetailID:              dpo.ID,
			ProfessionalMembershipID: utils.StringToUUID(memberShipId),
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Unable to save dpo membership "), request)
		}
	}
	err = qtx.DeleteDPOCertification(ctx, dpo.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to save dpo detail "), request)
	}
	for _, certificationId := range request.Certifications {
		_, err := qtx.InsertDPOCertification(ctx, db.InsertDPOCertificationParams{
			DpoDetailID:                 dpo.ID,
			ProfessionalCertificationID: utils.StringToUUID(certificationId),
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Unable to save dpo certificate "), request)
		}
	}
	err = qtx.DeleteDPOQualification(ctx, dpo.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to delete qualification "+err.Error()), request)
	}
	for _, edq := range request.Qualifications {
		_, err := qtx.CreateDPOQualification(ctx, db.CreateDPOQualificationParams{
			DpoDetailID:              dpo.ID,
			EducationQualificationID: utils.StringToUUID(edq.EducationQualificationId),
			Course:                   utils.StringToNullString(edq.Course),
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Unable to save qualification "+err.Error()), request)
		}
	}
	if registration.ApplicationType != db.ApplicationTypeREGISTRATION {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}
		lastCertificate, err := qtx.GetLastCertificateByUserID(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		oldRegistration, err := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		oldDpo, err := qtx.GetDPODetailByRegistrationId(ctx, oldRegistration.ID)

		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Failed to find old dpo details by registration id (changes)"), request)
		}
		if oldDpo.Email != request.Email {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "Email",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldDpo.Email,
					NewValue: request.Email,
				}),
			})
		}

		if oldDpo.Phone != request.Phone {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "Phone",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldDpo.Phone,
					NewValue: request.Phone}),
			})
		}
		if oldDpo.Type != request.Type {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "Type",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldDpo.Type,
					NewValue: request.Type}),
			})
		}
		if oldDpo.FirstName != request.FirstName {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "FirstName",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldDpo.FirstName,
					NewValue: request.FirstName}),
			})
		}
		if oldDpo.LastName != request.LastName {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "LastName",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldDpo.LastName,
					NewValue: request.LastName,
				}),
			})
		}
		if oldDpo.YearsOfExperience != request.YearsOfExperience {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "YearsOfExperience",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldDpo.YearsOfExperience,
					NewValue: request.YearsOfExperience}),
			})
		}
		oldMemberships, err := qtx.ListDPOMembershipsByDPO(ctx, oldDpo.ID)

		newMemberships, err := qtx.ListDPOMembershipsByDPO(ctx, dpo.ID)

		oldMembershipName := make([]string, len(oldMemberships))
		newMembershipName := make([]string, len(newMemberships))
		for i, member := range oldMemberships {
			oldMembershipName[i] = member.MembershipName
		}

		for i, member := range newMemberships {
			newMembershipName[i] = member.MembershipName
		}

		if !utils.CompareStringSlices(oldMembershipName, newMembershipName) {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "Memberships",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldMembershipName,
					NewValue: newMembershipName}),
			})
		}

		oldCertifications, _ := qtx.ListDPOCertificationsByDPO(ctx, oldDpo.ID)
		newCertifications, _ := qtx.ListDPOCertificationsByDPO(ctx, dpo.ID)

		oldCertificationName := make([]string, len(oldCertifications))
		newCertificationName := make([]string, len(newCertifications))
		for i, member := range oldCertifications {
			oldCertificationName[i] = member.CertificationName
		}
		for i, member := range newCertifications {
			newCertificationName[i] = member.CertificationName
		}
		if !utils.CompareStringSlices(oldCertificationName, newCertificationName) {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "Certifications",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldCertificationName,
					NewValue: newCertificationName}),
			})

		}

		oldQualifications, _ := qtx.ListDPOQualificationsByDPO(ctx, oldDpo.ID)
		newQualifications, _ := qtx.ListDPOQualificationsByDPO(ctx, dpo.ID)

		oldQualificationNames := make([]string, len(oldQualifications))
		newQualificationNames := make([]string, len(newQualifications))
		for i, member := range oldQualifications {
			oldQualificationNames[i] = member.QualificationName
		}
		for i, member := range newQualifications {
			newQualificationNames[i] = member.QualificationName
		}
		if !utils.CompareStringSlices(oldQualificationNames, newQualificationNames) {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "DPO_DETAILS",
				FieldName:     "Qualifications",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldCertificationName,
					NewValue: newCertificationName}),
			})
		}
		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) changeMadeToJson(request utils.ChangeMade) pgtype.JSONB {
	marshaled, err := json.Marshal(request)
	if err != nil {
		return pgtype.JSONB{}
	}
	return utils.ByteArrayToJsonB(marshaled)
}
func (s service) SaveRegistrationChanges(ctx context.Context, qtx *db.Queries, registryId uuid.UUID, oldRegistration db.GetRegistrationByApplicationIDRow, registration db.Registration, changes []db.CreateChangesMadeBatchParams) []db.CreateChangesMadeBatchParams {

	if oldRegistration.Type != registration.Type {
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Type",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldRegistration.Type,
				NewValue: registration.Type,
			}),
		})
	}
	if oldRegistration.Email != registration.Email {
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Email",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldRegistration.Email,
				NewValue: registration.Email,
			}),
		})
	}
	if oldRegistration.Phone != registration.Phone {
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Phone",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldRegistration.Phone,
				NewValue: registration.Phone,
			}),
		})
	}

	// FIX 2: Use the null-safe comparison function
	if !compareNullUUID(oldRegistration.ClassificationID, registration.ClassificationID) {
		classification, _ := qtx.GetClassificationById(ctx, registration.ClassificationID.UUID)
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Classification",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldRegistration.Classification,
				NewValue: classification.Description,
			})})
	}

	if oldRegistration.PrimaryRegulatorID != registration.PrimaryRegulatorID {
		primaryRegulator, _ := qtx.GetRegulatorById(ctx, registration.PrimaryRegulatorID.UUID)
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "PrimaryRegulator",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldRegistration.PrimaryRegulatorName,
				NewValue: primaryRegulator.Name,
			})})
	}

	if !compareNullUUID(oldRegistration.SecondaryRegulatorID, registration.SecondaryRegulatorID) {
		oldSecondaryRegulator := ""
		secondaryRegulator := ""
		if oldRegistration.SecondaryRegulatorID.Valid {
			reg, _ := qtx.GetRegulatorById(ctx, oldRegistration.SecondaryRegulatorID.UUID)
			oldSecondaryRegulator = reg.Name
		}

		if registration.SecondaryRegulatorID.Valid {
			reg, _ := qtx.GetRegulatorById(ctx, registration.SecondaryRegulatorID.UUID)
			secondaryRegulator = reg.Name
		}

		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "SecondaryRegulator",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldSecondaryRegulator,
				NewValue: secondaryRegulator,
			})})
	}

	if oldRegistration.IsBanking != registration.IsBanking {
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "IsBanking",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldRegistration.IsBanking,
				NewValue: registration.IsBanking,
			})})
	}
	if !compareNullUUID(oldRegistration.CountryID, registration.CountryID) {
		oldCountryName := ""
		if oldRegistration.CountryID.Valid {
			oldCountry, _ := qtx.GetAdminUnitByID(ctx, oldRegistration.CountryID.UUID)
			oldCountryName = oldCountry.Name
		}
		countryName := ""
		if registration.CountryID.Valid {
			country, _ := qtx.GetAdminUnitByID(ctx, registration.CountryID.UUID)
			countryName = country.Name
		}

		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Country",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldCountryName,
				NewValue: countryName,
			})})

		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Address",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: utils.SQLNullStringToString(oldRegistration.Address),
				NewValue: utils.SQLNullStringToString(registration.Address),
			})})
	}

	if !compareNullUUID(oldRegistration.VillageID, registration.VillageID) {
		// Default/fallback values when address cannot be loaded or was never set
		const fallback = ""

		oldAddr := addresses.AddressResponse{
			Village:   fallback,
			Parish:    fallback,
			SubCounty: fallback,
			County:    fallback,
			District:  fallback,
		}
		newAddr := addresses.AddressResponse{
			Village:   fallback,
			Parish:    fallback,
			SubCounty: fallback,
			County:    fallback,
			District:  fallback,
		}

		// Load old address (if previously set)
		if oldRegistration.VillageID.Valid {
			addr, err := s.addressService.GetAddressFromVillageID(
				ctx, qtx, oldRegistration.VillageID.UUID,
			)
			if err != nil {
				// You decide: log + fallback, or return error
				// For audit trail → fallback + log is usually better
				// log.Printf("failed to load old village address %s: %v", oldRegistration.VillageID.UUID, err)
			} else {
				oldAddr = addr
			}
		}

		// Load new address (if now set)
		if registration.VillageID.Valid {
			addr, err := s.addressService.GetAddressFromVillageID(
				ctx, qtx, registration.VillageID.UUID,
			)
			if err != nil {
				// log.Printf("failed to load new village address %s: %v", registration.VillageID.UUID, err)
			} else {
				newAddr = addr
			}
		}

		// Helper to record a change only if values differ
		recordIfChanged := func(fieldName, oldVal, newVal string) {
			if oldVal != newVal && (oldVal != fallback || newVal != fallback) {
				changes = append(changes, db.CreateChangesMadeBatchParams{
					RegistryID:    registryId,
					ApplicationID: registration.ApplicationID,
					Section:       "INTRODUCTION",
					FieldName:     fieldName,
					Changes: s.changeMadeToJson(utils.ChangeMade{
						OldValue: oldVal,
						NewValue: newVal,
					}),
				})
			}
		}

		// Record changes — only for fields that actually changed
		recordIfChanged("District", oldAddr.District, newAddr.District)
		recordIfChanged("County", oldAddr.County, newAddr.County)
		recordIfChanged("SubCounty", oldAddr.SubCounty, newAddr.SubCounty)
		recordIfChanged("Parish", oldAddr.Parish, newAddr.Parish)
		recordIfChanged("Village", oldAddr.Village, newAddr.Village)
	}
	if oldRegistration.StreetAddress != registration.StreetAddress {
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "StreetAddress",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldRegistration.StreetAddress,
				NewValue: registration.StreetAddress,
			})})
	}
	if oldRegistration.NatureOfBusinessID != registration.NatureOfBusinessID {
		nobName := ""
		if registration.NatureOfBusinessID.Valid {
			nob, _ := qtx.GetNatureOfBusinessById(ctx, registration.NatureOfBusinessID.UUID)
			nobName = nob.Name
		}
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "NatureOfBusiness",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: utils.SQLNullStringToString(oldRegistration.NatureOfBusiness),
				NewValue: nobName,
			})})

	}
	if !compareNullUUID(oldRegistration.NationalityID, registration.NationalityID) {
		oldNationality := ""
		nationality := ""
		if oldRegistration.NationalityID.Valid {
			reg, _ := qtx.GetAdminUnitByID(ctx, oldRegistration.NationalityID.UUID)
			oldNationality = reg.Name
		}

		if registration.NationalityID.Valid {
			reg, _ := qtx.GetAdminUnitByID(ctx, registration.NationalityID.UUID)
			nationality = reg.Name
		}

		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Nationality",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldNationality,
				NewValue: nationality,
			})})
	}

	if !utils.CompareJsonStringSlices(oldRegistration.Category, registration.Category) {
		oldValues, _ := utils.JSONBToStringSlice(oldRegistration.Category)
		newValues, _ := utils.JSONBToStringSlice(registration.Category)
		changes = append(changes, db.CreateChangesMadeBatchParams{
			RegistryID:    registryId,
			ApplicationID: registration.ApplicationID,
			Section:       "INTRODUCTION",
			FieldName:     "Category",
			Changes: s.changeMadeToJson(utils.ChangeMade{
				OldValue: oldValues,
				NewValue: newValues,
			})})
	}
	return changes
}
func (s service) SaveIndividualDetails(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	err = request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[IndividualRegistrationRequest](err, request)
	}

	countryId := utils.StringToUUID(request.CountryID)
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, countryId, "COUNTRY")
	if err != nil {
		return "", pkgError.ValidationError[IndividualRegistrationRequest](err, request)
	}

	villageId := utils.StringToUUID(request.VillageId)
	if request.VillageId != "" {
		err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, villageId, "VILLAGE")
		if err != nil {
			return "", pkgError.ValidationError[IndividualRegistrationRequest](err, request)
		}
	}

	classificationId := utils.StringToUUID(request.ClassificationId)
	natureOfBusinessId := utils.StringToUUID(request.NatureOfBusinessId)
	primaryRegulatorId := utils.StringToUUID(request.PrimaryRegulatorId)
	secondaryRegulatorId := utils.StringToUUID(request.SecondaryRegulatorId)
	nationalityID := utils.StringToUUID(request.NationalityId)
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, nationalityID, "COUNTRY")
	if err != nil {
		return "", pkgError.ValidationError[IndividualRegistrationRequest](err, request)
	}

	classification, err := s.db.GetClassificationById(ctx, classificationId)
	if err != nil {
		return "", pkgError.ValidationError[IndividualRegistrationRequest](errors.New("Selected business classification doesn't exist"), request)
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

	registration, err := qtx.UpsertRegistration(ctx, db.UpsertRegistrationParams{
		ApplicationID:         reg.ApplicationID,
		Email:                 request.Email,
		Phone:                 request.Phone,
		ClassificationID:      utils.NullUUID(classification.ID),
		NatureOfBusinessID:    utils.NullUUID(natureOfBusinessId),
		OtherNatureOfBusiness: utils.StringToNullString(request.OtherNatureOfBusiness),
		CountryID:             utils.NullUUID(countryId),
		Address:               utils.StringToNullString(request.AddressDescription),
		VillageID:             utils.NullUUID(villageId),
		IsBanking:             request.IsBanking,
		NationalityID:         utils.NullUUID(nationalityID),
		StreetAddress:         request.StreetAddress,
		Category:              utils.StringSliceToJsonB(request.Category),
		Type:                  db.RegistrationTypeINDIVIDUAL,
		PrimaryRegulatorID:    utils.NullUUID(primaryRegulatorId),
		SecondaryRegulatorID:  utils.NullUUID(secondaryRegulatorId),
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if reg.ApplicationType == db.ApplicationTypeREGISTRATION {
		if request.IdNumber != "" {
			exists, err := qtx.ExistsIndividualBasicDetailByRegistrationNumber(ctx, db.ExistsIndividualBasicDetailByRegistrationNumberParams{
				RegistrationID: registration.ID,
				IDNumber:       request.IdNumber,
			})
			if err != nil {
				return "", pkgError.SQLError[IndividualRegistrationRequest](err, request)
			}
			if exists {
				return "", pkgError.ValidationError[IndividualRegistrationRequest](errors.New("ID number is already in use"), request)
			}
		}
	} else {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}

		lastCertificate, err := qtx.GetLastCertificateByUserID(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		oldRegistration, err := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		changes = s.SaveRegistrationChanges(ctx, qtx, lastCertificate.RegistryID, oldRegistration, registration, changes)

		oldIndividual, err := qtx.FindIndividualByRegistrationId(ctx, oldRegistration.ID)
		if err != nil {
			return "", pkgError.ValidationError[any](errors.New("Failed to find old individual by registration id (changes)"), request)
		}

		if oldIndividual.IDType != request.IdType {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "IDType",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldIndividual.IDType,
					NewValue: request.IdType,
				}),
			})
		}
		if oldIndividual.IDNumber != request.IdNumber {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "IDNumber",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldIndividual.IDNumber,
					NewValue: request.IdNumber,
				}),
			})

		}
		if oldIndividual.FirstName != request.FirstName {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "FirstName",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldIndividual.FirstName,
					NewValue: request.FirstName,
				}),
			})
		}
		if utils.SQLNullStringToString(oldIndividual.MiddleName) != request.MiddleName {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "MiddleName",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldIndividual.MiddleName,
					NewValue: request.MiddleName,
				}),
			})
		}
		if oldIndividual.LastName != request.LastName {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "LastName",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldIndividual.LastName,
					NewValue: request.LastName,
				}),
			})
		}
		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}

	}
	_, err = qtx.UpsertIndividualBasicDetails(ctx, db.UpsertIndividualBasicDetailsParams{
		RegistrationID: registration.ID,
		IDNumber:       request.IdNumber,
		IDType:         request.IdType,
		FirstName:      request.FirstName,
		MiddleName:     utils.StringToNullString(request.MiddleName),
		LastName:       request.LastName,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return reg.TrackingNumber, nil
}

func (s service) GetUserRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterRegistrations(ctx, user.ID(), request)
}
func (s service) FilterRegistrations(ctx context.Context, userId uuid.UUID, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.ListRegistrationsCount(ctx, db.ListRegistrationsCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasType:   request.Type != "",
		Type:      db.ApplicationType(request.Type),
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != uuid.Nil,
		UserID:    utils.NullUUID(userId),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRegistrations(ctx, db.ListRegistrationsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasType:   request.Type != "",
		Type:      db.ApplicationType(request.Type),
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

	res := make([]RegistrationRowResponse, 0)

	for _, item := range data {
		categories, err := utils.JSONBToStringSlice(item.Category)
		if err != nil {
			return pagination, pkgError.ValidationError[any](err, nil)
		}
		var name string
		if item.Name != nil {
			if nameStr, ok := item.Name.(string); ok {
				name = nameStr
			} else {
				// Handle case where Name is not a string
				name = "" // or some default value
			}
		}
		res = append(res, RegistrationRowResponse{
			ID:                 item.ID.String(),
			Email:              item.Email,
			Name:               name,
			Phone:              item.Phone,
			Category:           categories,
			Type:               string(item.ApplicationType),
			Status:             item.ApplicationStatus,
			StreetAddress:      item.StreetAddress,
			ClassificationId:   utils.NullUUIDToString(item.ClassificationID),
			NatureOfBusinessId: utils.NullUUIDToString(item.NatureOfBusinessID),
			PrimaryRegulatorId: utils.NullUUIDToString(item.PrimaryRegulatorID),
			Handlers:           item.Handlers,
			VillageId:          utils.NullUUIDToString(item.VillageID),
			IsBanking:          item.IsBanking,
			TrackingNumber:     item.TrackingNumber,
			ApplicationId:      item.ApplicationID.String(),
			CreatedAt:          item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:          item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterRegistrations(ctx, uuid.Nil, request)
}

func (s service) SaveEntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	err = request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	countryId := utils.StringToUUID(request.CountryID)
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, countryId, "COUNTRY")
	if err != nil {
		return "", pkgError.ValidationError[EntityRegistrationRequest](err, request)
	}

	villageId := utils.StringToUUID(request.VillageId)
	if request.VillageId != "" {
		err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, villageId, "VILLAGE")
		if err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](err, request)
		}
	}
	classificationId := utils.StringToUUID(request.ClassificationId)
	natureOfBusinessId := utils.StringToUUID(request.NatureOfBusinessId)
	primaryRegulatorId := utils.StringToUUID(request.PrimaryRegulatorId)
	secondaryRegulatorId := utils.StringToUUID(request.SecondaryRegulatorId)

	nationalityID := utils.StringToUUID(request.NationalityId)
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, nationalityID, "COUNTRY")
	if err != nil {
		return "", pkgError.ValidationError[EntityRegistrationRequest](err, request)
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

	registration, err := qtx.UpsertRegistration(ctx, db.UpsertRegistrationParams{
		ApplicationID:         reg.ApplicationID,
		Email:                 request.Email,
		Phone:                 request.Phone,
		ClassificationID:      utils.NullUUID(classificationId),
		NatureOfBusinessID:    utils.NullUUID(natureOfBusinessId),
		OtherNatureOfBusiness: utils.StringToNullString(request.OtherNatureOfBusiness),
		NationalityID:         utils.NullUUID(nationalityID),
		CountryID:             utils.NullUUID(countryId),
		Address:               utils.StringToNullString(request.AddressDescription),
		VillageID:             utils.NullUUID(villageId),
		IsBanking:             request.IsBanking,
		StreetAddress:         request.StreetAddress,
		Category:              utils.StringSliceToJsonB(request.Category),
		Type:                  db.RegistrationTypeENTITY,
		PrimaryRegulatorID:    utils.NullUUID(primaryRegulatorId),
		SecondaryRegulatorID:  utils.NullUUID(secondaryRegulatorId),
	})

	if err != nil {
		return "", pkgError.SQLError[EntityRegistrationRequest](err, request)
	}
	if reg.ApplicationType == db.ApplicationTypeREGISTRATION {
		if request.RegistrationNumber != "" {
			exists, err := qtx.ExistsEntityBasicDetailByRegistrationNumber(ctx,
				db.ExistsEntityBasicDetailByRegistrationNumberParams{
					RegistrationID:     registration.ID,
					RegistrationNumber: utils.StringToNullString(request.RegistrationNumber),
				})
			if err != nil {
				return "", pkgError.SQLError[IndividualRegistrationRequest](err, request)
			}
			if exists {
				return "", pkgError.ValidationError[IndividualRegistrationRequest](errors.New("Entity registration number is already in use"), request)
			}
		}
	} else {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}

		lastCertificate, err := qtx.GetLastCertificateByUserID(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		oldRegistration, err := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		changes = s.SaveRegistrationChanges(ctx, qtx, lastCertificate.RegistryID, oldRegistration, registration, changes)

		oldEntity, err := qtx.FindEntityBasicDetailByRegistrationId(ctx, oldRegistration.ID)
		if err != nil {
			return "", pkgError.ValidationError[any](errors.New("Failed to find old individual by registration id (changes)"), request)
		}

		if oldEntity.EntityType != request.EntityType {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "EntityType",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldEntity.EntityType,
					NewValue: request.EntityType,
				}),
			})
		}
		if utils.SQLNullStringToString(oldEntity.RegistrationNumber) != request.RegistrationNumber {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "RegistrationNumber",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: utils.SQLNullStringToString(oldEntity.RegistrationNumber),
					NewValue: request.RegistrationNumber,
				}),
			})

		}
		if oldEntity.OrganisationName != request.OrganizationName {
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: registration.ApplicationID,
				Section:       "INTRODUCTION",
				FieldName:     "OrganizationName",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldEntity.OrganisationName,
					NewValue: request.OrganizationName,
				}),
			})

		}
		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}

	}

	_, err = qtx.UpsertEntityBasicDetail(ctx, db.UpsertEntityBasicDetailParams{
		EntityType:         request.EntityType,
		RegistrationNumber: utils.StringToNullString(request.RegistrationNumber),
		OrganisationName:   request.OrganizationName,
		RegistrationID:     registration.ID,
	})
	if err != nil {
		return "", pkgError.ValidationError[EntityRegistrationRequest](err, request)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetRegistrationByTrackingNumberRow, error) {

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetRegistrationByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if registration.ApplicationStatus != utils.ApplicationStatusDraft && registration.ApplicationStatus != utils.ApplicationStatusQueried && registration.ApplicationStatus != utils.ApplicationStatusPaymentFailed {
		return db.GetRegistrationByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the registration status is: %s", registration.ApplicationStatus)), nil)
	}

	return registration, nil
}

func (s service) validateDataOption(ctx context.Context, categories utils.SingleDataCategoryRequest) (db.DataCollection, error) {
	item, err := s.db.GetDataCollectionByID(ctx, utils.StringToUUID(categories.ItemId))
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return db.DataCollection{}, pkgError.ValidationError[any](errors.New("Invalid item ID "), err)
		}

		return db.DataCollection{}, pkgError.SQLError[any](err, nil)
	}

	check, missingItems := utils.CheckIfElementsExists(categories.Options, item.Options)
	if !check {
		return db.DataCollection{}, errors.New(fmt.Sprintf("Invalid item(s) '%s' selected for %s", missingItems, item.Name))
	}

	return item, nil
}

func (s service) SaveDataDisclosure(ctx context.Context, request DataDisclosureTransferRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	err = request.validate()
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

			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	err = qtx.DeleteDataDisclosureBodiesAndPurposesByRegistrationID(ctx, reg.ID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for i, disclosureBody := range request.Bodies {
		exists, err := qtx.ExistsDisclosureBodyById(ctx, utils.StringToUUID(disclosureBody.BodyID))
		if !exists {
			return "", pkgError.ValidationError[any](fmt.Errorf("Body with id %s doesn't exist", disclosureBody.BodyID), request)
		}
		exists, err = qtx.ExistsDisclosurePurposeById(ctx, utils.StringToUUID(disclosureBody.PurposeID))
		if !exists {
			return "", pkgError.ValidationError[any](fmt.Errorf("Purpose with id %s doesn't exist", disclosureBody.PurposeID), request)
		}

		_, err = qtx.CreateRegistrationDisclosure(ctx, db.CreateRegistrationDisclosureParams{
			RegistrationID:         reg.ID,
			DisclosureBodyID:       utils.StringToUUID(disclosureBody.BodyID),
			OtherDisclosureBody:    utils.StringToNullString(disclosureBody.OtherBody),
			DisclosurePurposeID:    utils.StringToUUID(disclosureBody.PurposeID),
			OtherDisclosurePurpose: utils.StringToNullString(disclosureBody.OtherPurpose),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure body and purpose at position: %d", i)), request)
		}
	}

	err = qtx.DeleteDataDisclosureCountryPurposeDescriptionByRegistrationID(ctx, reg.ID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for i, disclosureCountry := range request.Countries {
		countryId := utils.StringToUUID(disclosureCountry.CountryID)
		err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, countryId, "COUNTRY")
		if err != nil {
			return "", pkgError.ValidationError[DpoDetailsRequest](err, request)
		}

		_, err = qtx.CreateDataDisclosureCountryPurposeDescription(ctx, db.CreateDataDisclosureCountryPurposeDescriptionParams{
			RegistrationID: reg.ID,
			CountryID:      countryId,
			Description:    utils.StringToNullString(disclosureCountry.Description),
			Purpose:        disclosureCountry.Purpose,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure country at position: %d", i)), request)
		}
	}

	if reg.ApplicationType != db.ApplicationTypeREGISTRATION {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}
		lastCertificate, err := qtx.GetLastCertificateByUserID(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		oldRegistration, _ := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)

		oldBodies, err := qtx.ListRegistrationDisclosuresByRegistrationID(ctx, oldRegistration.ID)

		newBodies, err := qtx.ListRegistrationDisclosuresByRegistrationID(ctx, reg.ID)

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

				changes = append(changes, db.CreateChangesMadeBatchParams{
					RegistryID:    lastCertificate.RegistryID,
					ApplicationID: reg.ApplicationID,
					Section:       "DATA_DISCLOSURE",
					FieldName:     "DisclosureBody",
					Changes: s.changeMadeToJson(utils.ChangeMade{
						OldValue: nil,
						NewValue: fmt.Sprintf("%s (%s)", parts[0], parts[1]),
					}),
				})
			}
		}

		// Find removed bodies
		for key := range oldBodySet {
			if !newBodySet[key] {
				parts := strings.Split(key, "|")

				changes = append(changes, db.CreateChangesMadeBatchParams{
					RegistryID:    lastCertificate.RegistryID,
					ApplicationID: reg.ApplicationID,
					Section:       "DATA_DISCLOSURE",
					FieldName:     "DisclosureBody",
					Changes: s.changeMadeToJson(utils.ChangeMade{
						OldValue: fmt.Sprintf("%s (%s)", parts[0], parts[1]),
						NewValue: nil,
					}),
				})
			}
		}
		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveSecurityMeasures(ctx context.Context, request SecurityMeasuresRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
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

			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	err = qtx.DeleteRegistrationDataCollectionsByIdAndScope(ctx, db.DeleteRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: reg.ID,
		Scope:          utils.DataCollectionScopeSecurityMeasures,
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for _, item := range request.DataCategories {

		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		if dataCollection.Scope != utils.DataCollectionScopeSecurityMeasures {
			return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid data collection scope: %s, its not for SECURITY_MEASURES", dataCollection.Scope)), request)
		}

		_, err = qtx.CreateRegistrationDataCollection(ctx, db.CreateRegistrationDataCollectionParams{
			RegistrationID:    reg.ID,
			DataCollectionID:  dataCollection.ID,
			Name:              dataCollection.Name,
			OtherDataCategory: utils.StringToNullString(item.OtherDataCategory),
			Options:           utils.StringSliceToJsonB(item.Options),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save children data collection point: %s", dataCollection.Name)), request)
		}
	}

	if reg.ApplicationType != db.ApplicationTypeREGISTRATION {
		changes := make([]db.CreateChangesMadeBatchParams, 0)
		var user = auth.User{}
		if err := user.ContextLoad(ctx); err != nil {
			return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
		}

		lastCertificate, _ := qtx.GetLastCertificateByUserID(ctx, user.ID())

		oldRegistration, _ := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)

		if !utils.CompareJsonStringSlices(oldRegistration.DataSources, reg.DataSources) {
			oldValues, _ := utils.JSONBToStringSlice(oldRegistration.DataSources)
			newValues, _ := utils.JSONBToStringSlice(reg.DataSources)
			changes = append(changes, db.CreateChangesMadeBatchParams{
				RegistryID:    lastCertificate.RegistryID,
				ApplicationID: reg.ApplicationID,
				Section:       "DATA_CATEGORIES",
				FieldName:     "Data Sources",
				Changes: s.changeMadeToJson(utils.ChangeMade{
					OldValue: oldValues,
					NewValue: newValues,
				})})
		}

		changes = s.createDataCollectionChanges(ctx,
			reg,
			oldRegistration,
			lastCertificate.RegistryID,
			qtx, "SECURITY_MEASURES",
			utils.DataCollectionScopeSecurityMeasures, changes)

		batch := qtx.CreateChangesMadeBatch(ctx, changes)
		var batchErr error
		batch.Query(func(i int, actions []db.ChangesMade, berr error) {
			if berr != nil {
				fmt.Println("failed batch operation",
					zap.Error(berr),
					zap.Int("batch_index", i))
				batchErr = berr
			}
		})

		if err := batch.Close(); err != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("failed to close batch: %w", err), request)
		}

		if batchErr != nil {
			return "", pkgError.ValidationError[EntityRegistrationRequest](fmt.Errorf("batch operation failed: %w", batchErr), request)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error) {
	_, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	return s.attachmentService.SaveAttachments(ctx, request)
}

func (s service) GetRegistrationResponse(ctx context.Context, request httpRequests.PagedRequest) (RegistrationResponse, pkgError.Error) {

	item, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return RegistrationResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number: "+request.TrackingNumber), nil)
		}

		return RegistrationResponse{}, pkgError.ValidationError[any](err, request)
	}
	categories, err := utils.JSONBToStringSlice(item.Category)
	res := RegistrationResponse{
		ID:                    item.ID.String(),
		ApplicationId:         item.ApplicationID.String(),
		TrackingNumber:        item.TrackingNumber,
		Status:                item.ApplicationStatus,
		Email:                 item.Email,
		Phone:                 item.Phone,
		ClassificationId:      utils.NullUUIDToString(item.ClassificationID),
		PrimaryRegulatorId:    item.PrimaryRegulatorID,
		PrimaryRegulator:      utils.SQLNullStringToString(item.PrimaryRegulatorName),
		SecondaryRegulatorId:  item.SecondaryRegulatorID,
		SecondaryRegulator:    utils.SQLNullStringToString(item.SecondaryRegulatorName),
		IsBanking:             item.IsBanking,
		CountryId:             utils.NullUUIDToString(item.CountryID),
		VillageId:             utils.NullUUIDToString(item.VillageID),
		StreetAddress:         item.StreetAddress,
		Category:              categories,
		NatureOfBusinessId:    utils.NullUUIDToString(item.NatureOfBusinessID),
		NatureOfBusiness:      utils.SQLNullStringToString(item.NatureOfBusiness),
		NationalityId:         utils.NullUUIDToString(item.NationalityID),
		Nationality:           utils.SQLNullStringToString(item.Nationality),
		OtherNatureOfBusiness: utils.SQLNullStringToString(item.OtherNatureOfBusiness),
		Type:                  string(item.Type),
		CreatedAt:             item.ApplicationCreatedAt.Format(time.DateTime),
		UpdatedAt:             item.ApplicationUpdatedAt.Format(time.DateTime),
	}
	if item.Type == db.RegistrationTypeENTITY {
		entity, err := s.db.FindEntityBasicDetailByRegistrationId(ctx, item.ID)
		if err != nil {
			return RegistrationResponse{}, pkgError.ValidationError[any](err, request)
		}
		res.Name = entity.OrganisationName
		res.OrganizationName = entity.OrganisationName
		res.EntityType = entity.EntityType
		res.RegistrationNumber = utils.SQLNullStringToString(entity.RegistrationNumber)

	} else {
		individual, err := s.db.FindIndividualByRegistrationId(ctx, item.ID)
		if err != nil {
			return RegistrationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
		}
		res.IdType = individual.IDType
		res.IdNumber = individual.IDNumber
		res.FirstName = individual.FirstName
		res.LastName = individual.LastName
		res.Name = fmt.Sprintf("%s %s", individual.FirstName, individual.LastName)
	}

	if item.ClassificationID.Valid {
		classificationId := item.ClassificationID.UUID
		classifications := make([]configurations.ClassificationResponse, 0)
		for {
			dbClassification, err := s.db.GetClassificationById(ctx, classificationId)
			if err != nil {
				return RegistrationResponse{}, pkgError.ValidationError[any](err, request)
			}
			classifications = append(classifications, configurations.ClassificationResponse{
				Id:          dbClassification.ID,
				Code:        dbClassification.Code,
				ParentId:    dbClassification.ParentID,
				Status:      dbClassification.Status,
				Description: dbClassification.Description,
			})
			if !dbClassification.ParentID.Valid {
				break
			}
			classificationId = dbClassification.ParentID.UUID
		}
		res.Classifications = classifications
	}
	res.CountryId = utils.NullUUIDToString(item.CountryID)
	res.AddressDescription = utils.SQLNullStringToString(item.Address)
	if item.VillageID.Valid {
		res.Address, err = s.addressService.GetAddressFromVillageID(ctx, s.db.Queries, item.VillageID.UUID)
		if err != nil {
			return RegistrationResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO address"), request)
		}
	} else if item.CountryID.Valid {
		country, err := s.db.GetAdminUnitByID(ctx, item.CountryID.UUID)
		if err != nil {
			return RegistrationResponse{}, pkgError.SQLError[any](errors.New("Error fetching country"), request)
		}
		res.Address = addresses.AddressResponse{
			CountryId: country.ID.String(),
			Country:   country.Name,
			Address:   utils.SQLNullStringToString(item.Address),
		}
	}
	return res, nil
}

func (s service) GetDataDisclosure(ctx context.Context, request httpRequests.PagedRequest) (DataDisclosureTransferResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DataDisclosureTransferResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required! "), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataDisclosureTransferResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number "), request.TrackingNumber)
		}
		return DataDisclosureTransferResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dbBodies, err := s.db.ListRegistrationDisclosuresByRegistrationID(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataDisclosureTransferResponse{}, pkgError.ValidationError[any](errors.New("Purpose for data collection not submitted for this tracking number! "), registration.ID)
		}
	}

	bodies := make([]DisclosureBodyAndPurposeResponse, 0)
	for _, disclosureBody := range dbBodies {
		bodies = append(bodies, DisclosureBodyAndPurposeResponse{
			ID:               disclosureBody.ID,
			BodyID:           disclosureBody.DisclosureBodyID,
			BodyName:         disclosureBody.DisclosureBodyName,
			OtherBodyName:    utils.SQLNullStringToString(disclosureBody.OtherDisclosureBody),
			PurposeID:        disclosureBody.DisclosurePurposeID,
			PurposeName:      disclosureBody.DisclosurePurposeName,
			OtherPurposeName: utils.SQLNullStringToString(disclosureBody.OtherDisclosurePurpose),
		})
	}

	dbCountries, err := s.db.ListDataDisclosureCountryPurposeDescriptionByRegistrationID(ctx, registration.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DataDisclosureTransferResponse{}, pkgError.ValidationError[any](errors.New("Purpose for data collection not submitted for this tracking number! "), registration.ID)
	}

	countries := make([]DisclosureCountryAndPurposeResponse, 0)
	for _, disclosureCountry := range dbCountries {
		countries = append(countries, DisclosureCountryAndPurposeResponse{
			ID:          disclosureCountry.ID,
			CountryID:   disclosureCountry.CountryID,
			CountryName: disclosureCountry.CountryName,
			Description: utils.SQLNullStringToString(disclosureCountry.Description),
			Purpose:     disclosureCountry.Purpose,
		})
	}

	return DataDisclosureTransferResponse{
		TrackingNumber:      registration.TrackingNumber,
		Bodies:              bodies,
		TransferDataOutside: len(countries) > 0,
		Countries:           countries,
	}, nil
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error) {
	return s.attachmentService.GetAttachments(ctx, request)
}

func (s service) GetDataCategories(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return DataCategoryResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dbDataCategories, err := s.db.GetRegistrationDataCollectionsByIdAndScope(ctx, db.GetRegistrationDataCollectionsByIdAndScopeParams{
		RegistrationID: registration.ID,
		Scope:          utils.DataCollectionScopePersonalData,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Data categories not submitted for this tracking number!"), registration.ID)
		}
		return DataCategoryResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dataCategories := make([]utils.SingleDataCategoryResponse, 0)
	for _, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return DataCategoryResponse{}, pkgError.SQLError[any](errors.New("Error parsing data category options"), request)
		}

		dataCategories = append(dataCategories, utils.SingleDataCategoryResponse{
			ItemId:            category.DataCollectionID,
			ItemName:          category.Name,
			Options:           options,
			OtherDataCategory: utils.SQLNullStringToString(category.OtherDataCategory),
		})
	}

	dataSources, err := utils.JSONBToStringSlice(registration.DataSources)
	if err != nil {
		return DataCategoryResponse{}, nil
	}
	return DataCategoryResponse{
		DataSources:      dataSources,
		OtherDescription: utils.SQLNullStringToString(registration.OtherDescription),
		TrackingNumber:   registration.TrackingNumber,
		DataCategories:   dataCategories,
	}, nil
}

func (s service) GetChildrenData(ctx context.Context, request httpRequests.PagedRequest) (ChildrenDataCategoryResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ChildrenDataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	dbChildrenData, err := s.db.GetRegistrationDataCollectionsByTrackingNumberAndScope(ctx, db.GetRegistrationDataCollectionsByTrackingNumberAndScopeParams{
		TrackingNumber: trackingNumber,
		Scope:          utils.DataCollectionScopeChildren,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ChildrenDataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Children data not submitted for this tracking number!"), trackingNumber)
		}
		return ChildrenDataCategoryResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	childrenData := make([]utils.SingleDataCategoryResponse, 0)
	for _, childData := range dbChildrenData {
		options, err := utils.JSONBToStringSlice(childData.Options)
		if err != nil {
			return ChildrenDataCategoryResponse{}, pkgError.SQLError[any](errors.New("Error parsing children data options"), request)
		}

		childrenData = append(childrenData, utils.SingleDataCategoryResponse{
			ItemId:            childData.DataCollectionID,
			ItemName:          childData.Name,
			Options:           options,
			OtherDataCategory: utils.SQLNullStringToString(childData.OtherDataCategory),
		})
	}

	return ChildrenDataCategoryResponse{
		TrackingNumber:       trackingNumber,
		CollectsChildrenData: len(childrenData) > 0,
		DataCategories:       childrenData,
	}, nil
}

func (s service) GetDPODetails(ctx context.Context, request httpRequests.PagedRequest) (DpoDetailsResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DpoDetailsResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	dpoDetails, err := s.db.GetDPODetailByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DpoDetailsResponse{}, pkgError.ValidationError[any](errors.New("DPO details not submitted for this tracking number!"), trackingNumber)
		}
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	// Get memberships
	dbMemberships, err := s.db.ListDPOMembershipsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO memberships"), request)
	}

	memberships := make([]IdName, 0)
	for _, membership := range dbMemberships {
		memberships = append(memberships, IdName{
			ID:   membership.ProfessionalMembershipID.String(),
			Name: membership.MembershipName,
		})
	}

	// Get certifications
	dbCertifications, err := s.db.ListDPOCertificationsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO certifications"), request)
	}

	certifications := make([]IdName, 0)
	for _, cert := range dbCertifications {
		certifications = append(certifications, IdName{
			ID:   cert.ProfessionalCertificationID.String(),
			Name: cert.CertificationName,
		})
	}

	// Get qualifications
	dbQualifications, err := s.db.ListDPOQualificationsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO qualifications"), request)
	}

	qualifications := make([]EducationQualificationsResponse, 0)
	for _, qual := range dbQualifications {
		qualifications = append(qualifications, EducationQualificationsResponse{
			ID:     qual.EducationQualificationID.String(),
			Name:   qual.QualificationName,
			Course: utils.SQLNullStringToString(qual.Course),
		})
	}

	// Parse other titles
	otherTitles, err := utils.JSONBToStringSlice(dpoDetails.OtherTitles)
	if err != nil {
		otherTitles = []string{}
	}
	var addr addresses.AddressResponse
	if dpoDetails.VillageID.Valid {
		addr, err = s.addressService.GetAddressFromVillageID(ctx, s.db.Queries, dpoDetails.VillageID.UUID)
		if err != nil {
			return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO address"), request)
		}
	} else {
		country, err := s.db.GetAdminUnitByID(ctx, dpoDetails.CountryID)
		if err != nil {
			return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching country"), request)
		}
		addr = addresses.AddressResponse{
			CountryId: dpoDetails.CountryID.String(),
			Country:   country.Name,
			Address:   utils.SQLNullStringToString(dpoDetails.Address),
		}
	}

	return DpoDetailsResponse{
		TrackingNumber:     trackingNumber,
		Email:              dpoDetails.Email,
		Phone:              dpoDetails.Phone,
		Type:               dpoDetails.Type,
		FirstName:          dpoDetails.FirstName,
		LastName:           dpoDetails.LastName,
		YearsOfExperience:  dpoDetails.YearsOfExperience,
		OtherTitles:        otherTitles,
		CountryId:          dpoDetails.CountryID.String(),
		AddressDescription: utils.SQLNullStringToString(dpoDetails.Address),
		VillageID:          utils.NullUUIDToString(dpoDetails.VillageID),
		Address:            addr,
		TitleID:            dpoDetails.TitleID.String(),
		TitleName:          dpoDetails.TitleName,
		Memberships:        memberships,
		Certifications:     certifications,
		Qualifications:     qualifications,
	}, nil
}

func (s service) GetSecurityMeasures(ctx context.Context, request httpRequests.PagedRequest) (SecurityMeasuresResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return SecurityMeasuresResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	dbSecurityMeasures, err := s.db.GetRegistrationDataCollectionsByTrackingNumberAndScope(ctx, db.GetRegistrationDataCollectionsByTrackingNumberAndScopeParams{
		TrackingNumber: trackingNumber,
		Scope:          utils.DataCollectionScopeSecurityMeasures,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SecurityMeasuresResponse{}, pkgError.ValidationError[any](errors.New("Security measures not submitted for this tracking number!"), trackingNumber)
		}
		return SecurityMeasuresResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	securityMeasures := make([]utils.SingleDataCategoryResponse, 0)
	for _, measure := range dbSecurityMeasures {
		options, err := utils.JSONBToStringSlice(measure.Options)
		if err != nil {
			return SecurityMeasuresResponse{}, pkgError.SQLError[any](errors.New("Error parsing security measure options"), request)
		}
		if err != nil {
			continue // Skip if we can't determine the scope
		}
		securityMeasures = append(securityMeasures, utils.SingleDataCategoryResponse{
			ItemId:            measure.DataCollectionID,
			ItemName:          measure.Name,
			Options:           options,
			OtherDataCategory: utils.SQLNullStringToString(measure.OtherDataCategory),
		})

	}
	return SecurityMeasuresResponse{
		TrackingNumber: trackingNumber,
		DataCategories: securityMeasures,
	}, nil
}

func (s service) GetEntityDetails(ctx context.Context, request httpRequests.PagedRequest) (EntityRegistrationResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return EntityRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EntityRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return EntityRegistrationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	entity, err := s.db.FindEntityBasicDetailByRegistrationId(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EntityRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Entity details not submitted for this tracking number!"), registration.ID)
		}
		return EntityRegistrationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	return EntityRegistrationResponse{
		ID:                 entity.ID.String(),
		RegistrationNumber: utils.SQLNullStringToString(entity.RegistrationNumber),
		EntityType:         entity.EntityType,
		OrganizationName:   entity.OrganisationName,
	}, nil
}

func (s service) GetIndividualDetails(ctx context.Context, request httpRequests.PagedRequest) (IndividualRegistrationResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return IndividualRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return IndividualRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return IndividualRegistrationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	individual, err := s.db.FindIndividualByRegistrationId(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return IndividualRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Individual details not submitted for this tracking number!"), registration.ID)
		}
		return IndividualRegistrationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	return IndividualRegistrationResponse{
		ID:         individual.ID.String(),
		IdNumber:   individual.IDNumber,
		IdType:     individual.IDType,
		FirstName:  individual.FirstName,
		MiddleName: utils.SQLNullStringToString(individual.MiddleName),
		LastName:   individual.LastName,
	}, nil
}

func (s service) GetPreview(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
	// Generate certificate with dynamic data

	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return "", pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dpo, err := s.GetDPODetails(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dataCategoryResponse := make(map[string]string)
	dataCategories, err := s.GetDataCategories(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for _, sm := range dataCategories.DataCategories {
		dataCategoryResponse[sm.ItemName] = strings.Join(sm.Options, ", ")
	}

	childrenDataResponse := make(map[string]string)
	collectsChildrenData := "No"
	childrenData, err := s.GetChildrenData(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for _, sm := range childrenData.DataCategories {
		childrenDataResponse[sm.ItemName] = strings.Join(sm.Options, ", ")
	}
	if len(childrenDataResponse) > 0 {
		collectsChildrenData = "Yes"
	}

	securityMeasuresResponse := make(map[string]string)

	securityMeasures, err := s.GetSecurityMeasures(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for _, sm := range securityMeasures.DataCategories {
		securityMeasuresResponse[sm.ItemName] = strings.Join(sm.Options, ", ")
	}

	disclosure, err := s.GetDataDisclosure(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	bodies := make([]map[string]string, 0)
	for _, body := range disclosure.Bodies {
		bodies = append(bodies, map[string]string{"BodyName": body.BodyName, "PurposeName": body.PurposeName})
	}

	countries := make([]map[string]string, 0)
	for _, cty := range disclosure.Countries {
		countries = append(countries, map[string]string{"CountryName": cty.CountryName, "PurposeName": cty.Purpose})
	}

	dataCollectionPurpose, err := s.GetDataCollectionPurpose(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	categories, err := utils.JSONBToStringSlice(registration.Category)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	qualifications := make([]string, 0)
	for _, qual := range dpo.Qualifications {
		qualifications = append(qualifications, qual.Name)
	}
	certifications := make([]string, 0)
	for _, cert := range dpo.Certifications {
		certifications = append(certifications, cert.Name)
	}
	memberships := make([]string, 0)
	for _, memb := range dpo.Memberships {
		memberships = append(memberships, memb.Name)
	}
	classifications := make([]string, 0)
	classificationId := registration.ClassificationID
	for {
		classification, err := s.db.GetClassificationById(ctx, classificationId.UUID)
		if err != nil {
			return "", nil
		}
		classifications = append(classifications, classification.Description)
		if !classification.ParentID.Valid {
			break
		}
		classificationId = utils.NullUUID(classification.ParentID.UUID)
	}
	address, err := s.addressService.GetAddressFromVillageID(ctx, s.db.Queries, registration.VillageID.UUID)
	if err != nil {
		return "", pkgError.ValidationError[any](errors.New(err.Error()), request)
	}

	dpoAddress, err := s.addressService.GetAddressFromVillageID(ctx, s.db.Queries, utils.StringToUUID(dpo.VillageID))
	if err != nil {
		return "", pkgError.ValidationError[any](errors.New(err.Error()), request)
	}

	nationality, err := s.db.GetAdminUnitByID(ctx, registration.NationalityID.UUID)
	if err != nil {
		return "", pkgError.ValidationError[any](errors.New(err.Error()), request)
	}

	dataSources, err := utils.JSONBToStringSlice(registration.DataSources)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	body := map[string]interface{}{
		"Organization": map[string]interface{}{
			"IsMobileMoneyAgent": registration.IsBanking,
			"EntityType":         "Private Company Limited by Shares",
			"Classification":     registration.Classification.String,
			"NatureOfBusiness":   registration.NatureOfBusiness.String,
			"Category":           strings.Join(categories, ","),
			"RegistrationNumber": registration.TrackingNumber,
			"Name":               registration.Name,
			"Email":              registration.Email,
			"Phone":              registration.Phone,
		},
		"Business": map[string]string{
			"MainSector":             classifications[2],
			"SubSector":              classifications[1],
			"Activity":               classifications[0],
			"CountryOfIncorporation": nationality.Name,
			"Nature":                 registration.NatureOfBusiness.String,
			"PrimaryRegulator":       registration.PrimaryRegulatorName.String,
		},
		"Address": map[string]string{
			"Country":   address.Country,
			"District":  address.District,
			"County":    address.County,
			"SubCounty": address.SubCounty,
			"Parish":    address.Parish,
			"Village":   address.Village,
			"Street":    registration.StreetAddress,
		},
		"DPO": map[string]interface{}{
			"FirstName": dpo.FirstName,
			"LastName":  dpo.LastName,
			"Email":     dpo.Email,
			"Phone":     dpo.Phone,
			"Address": map[string]string{
				"Country":   dpoAddress.Country,
				"District":  dpoAddress.District,
				"County":    dpoAddress.County,
				"SubCounty": dpoAddress.SubCounty,
				"Parish":    dpoAddress.Parish,
				"Village":   dpoAddress.Village,
			},
			"ProfessionalTitle": dpo.TitleName,
			"OtherTitles":       strings.Join(dpo.OtherTitles, " / "),
			"DPOType":           dpo.Type,
			"Qualifications":    strings.Join(qualifications, " , "),
			"YearsOfExperience": dpo.YearsOfExperience,
			"Certifications":    strings.Join(certifications, " , "),
			"Memberships":       strings.Join(memberships, " , "),
		},
		"DataSources":    dataSources,
		"DataCollection": dataCategoryResponse,
		"ChildrenData": map[string]interface{}{
			"CollectsChildrenData": collectsChildrenData,
			"ChildrenData":         childrenDataResponse,
		},
		"Purpose": map[string]interface{}{
			"Purpose":         dataCollectionPurpose.Purpose,
			"RetentionPeriod": dataCollectionPurpose.RetentionPeriod,
		},
		"Disclosure": map[string]interface{}{
			"Bodies":                 bodies,
			"Countries":              countries,
			"TransfersOutsideUganda": disclosure.TransferDataOutside,
		},
		"Security": securityMeasuresResponse,
		"Documents": map[string]interface{}{
			"HasSecurityPolicy":       true,
			"HasForm3":                true,
			"HasDataProtectionPolicy": true,
		},
	}

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "REGISTRATION_FORM", request.TrackingNumber, body)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return fileName, nil
}

func (s service) GetForm3(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return "", pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	today := time.Now()
	address, err := s.addressService.GetAddressStringFromVillageID(ctx, s.db.Queries, registration.VillageID.UUID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "FORM_3", request.TrackingNumber, map[string]interface{}{
		"data": map[string]string{
			"applicantAddress": registration.StreetAddress + ", " + address,
			"applicantName":    registration.Name.(string),
			"day":              fmt.Sprintf("%d%s", today.Day(), utils.GetDayOrdinal(today.Day())),
			"month":            today.Month().String(),
			"year":             fmt.Sprintf("%d", today.Year()),
		},
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return fileName, nil
}

func (s service) StartRenewal(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
	return s.createRenewal(ctx, db.ApplicationTypeRENEWAL, "RN", request)
}

func (s service) StartChangeOfParticulars(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
	return s.createRenewal(ctx, db.ApplicationTypeCHANGEOFPARTICULARS, "COP", request)
}

func (s service) createRenewal(ctx context.Context, appType db.ApplicationType, prefix string, request httpRequests.PagedRequest) (string, pkgError.Error) {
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
	newApplication, err := qtx.GetApplicationByUserIdStatusAndType(ctx, db.GetApplicationByUserIdStatusAndTypeParams{
		UserID: utils.NullUUID(user.ID()),
		Status: utils.ApplicationStatusDraft,
		Type:   appType,
	})
	if err == nil {
		return newApplication.TrackingNumber, nil
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			newApplication, err = qtx.CreateApplication(ctx, db.CreateApplicationParams{
				Prefix: prefix,
				Type:   appType,
				Status: utils.ApplicationStatusDraft,
				UserID: utils.NullUUID(user.ID()),
			})
			if err != nil {
				return "", pkgError.SQLError[any](err, request)
			}
		} else {
			return "", pkgError.SQLError[any](err, request)
		}
	}

	lastCertificate, err := qtx.GetLastCertificateByUserID(ctx, user.ID())
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	oldRegistration, err := qtx.GetRegistrationByApplicationID(ctx, lastCertificate.ApplicationID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	newRegistration, err := qtx.UpsertRegistration(ctx, db.UpsertRegistrationParams{
		ApplicationID:         newApplication.ID,
		Type:                  oldRegistration.Type,
		Email:                 oldRegistration.Email,
		Phone:                 oldRegistration.Phone,
		ClassificationID:      oldRegistration.ClassificationID,
		PrimaryRegulatorID:    oldRegistration.PrimaryRegulatorID,
		SecondaryRegulatorID:  oldRegistration.SecondaryRegulatorID,
		IsBanking:             oldRegistration.IsBanking,
		CountryID:             oldRegistration.CountryID,
		Address:               oldRegistration.Address,
		VillageID:             oldRegistration.VillageID,
		StreetAddress:         oldRegistration.StreetAddress,
		Category:              oldRegistration.Category,
		NatureOfBusinessID:    oldRegistration.NatureOfBusinessID,
		NationalityID:         oldRegistration.NationalityID,
		OtherDescription:      oldRegistration.OtherDescription,
		OtherNatureOfBusiness: oldRegistration.OtherNatureOfBusiness,
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if oldRegistration.Type == db.RegistrationTypeINDIVIDUAL {
		oldIndividual, err := qtx.FindIndividualByRegistrationId(ctx, oldRegistration.ID)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		_, err = qtx.UpsertIndividualBasicDetails(ctx, db.UpsertIndividualBasicDetailsParams{
			IDNumber:       oldIndividual.IDNumber,
			IDType:         oldIndividual.IDType,
			FirstName:      oldIndividual.FirstName,
			LastName:       oldIndividual.LastName,
			RegistrationID: newRegistration.ID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	} else {
		oldEntity, err := qtx.FindEntityBasicDetailByRegistrationId(ctx, oldRegistration.ID)

		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		_, err = qtx.UpsertEntityBasicDetail(ctx, db.UpsertEntityBasicDetailParams{
			EntityType:         oldEntity.EntityType,
			RegistrationNumber: oldEntity.RegistrationNumber,
			OrganisationName:   oldEntity.OrganisationName,
			RegistrationID:     newRegistration.ID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	}
	oldDpo, err := qtx.GetDPODetailByRegistrationId(ctx, oldRegistration.ID)

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	dpo, err := qtx.CreateDPODetail(ctx, db.CreateDPODetailParams{
		Email:             oldDpo.Email,
		Phone:             oldDpo.Phone,
		Type:              oldDpo.Type,
		FirstName:         oldDpo.FirstName,
		LastName:          oldDpo.LastName,
		YearsOfExperience: oldDpo.YearsOfExperience,
		OtherTitles:       oldDpo.OtherTitles,
		RegistrationID:    newRegistration.ID,
		VillageID:         oldDpo.VillageID,
		CountryID:         oldDpo.CountryID,
		Address:           oldDpo.Address,
		TitleID:           oldDpo.TitleID,
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to save dpo detail "), request)
	}

	memberships, err := qtx.ListDPOMembershipsByDPO(ctx, oldDpo.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	for _, member := range memberships {
		_, err := qtx.CreateDPOMembership(ctx, db.CreateDPOMembershipParams{
			DpoDetailID:              dpo.ID,
			ProfessionalMembershipID: member.ProfessionalMembershipID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Unable to save dpo membership "), request)
		}
	}

	certifications, err := qtx.ListDPOCertificationsByDPO(ctx, oldDpo.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	for _, certification := range certifications {
		_, err := qtx.InsertDPOCertification(ctx, db.InsertDPOCertificationParams{
			DpoDetailID:                 dpo.ID,
			ProfessionalCertificationID: certification.ProfessionalCertificationID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Unable to save dpo certificate "), request)
		}
	}

	qualifications, err := qtx.ListDPOQualificationsByDPO(ctx, oldDpo.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	for _, qualification := range qualifications {
		_, err := qtx.CreateDPOQualification(ctx, db.CreateDPOQualificationParams{
			DpoDetailID:              dpo.ID,
			EducationQualificationID: qualification.EducationQualificationID,
			Course:                   qualification.Course,
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Unable to save qualification "), request)
		}
	}

	err = qtx.UpdateRegistrationDataSources(ctx, db.UpdateRegistrationDataSourcesParams{
		ID:               newRegistration.ID,
		DataSources:      oldRegistration.DataSources,
		OtherDescription: oldRegistration.OtherDescription,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	oldRegistrationDataCollections, err := qtx.GetRegistrationDataCollectionsById(ctx, oldRegistration.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	for _, category := range oldRegistrationDataCollections {
		_, err = qtx.CreateRegistrationDataCollection(ctx, db.CreateRegistrationDataCollectionParams{
			RegistrationID:    newRegistration.ID,
			DataCollectionID:  category.DataCollectionID,
			Name:              category.Name,
			Options:           category.Options,
			OtherDataCategory: category.OtherDataCategory,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data collection point: %s", category.Name)), request)
		}
	}

	oldPurpose, err := qtx.GetRegistrationDataCollectionPurposeByRegistrationId(ctx, oldRegistration.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	_, err = qtx.UpsertRegistrationDataCollectionPurpose(ctx, db.UpsertRegistrationDataCollectionPurposeParams{
		RegistrationID:  newRegistration.ID,
		Purpose:         oldPurpose.Purpose,
		RetentionPeriod: oldPurpose.RetentionPeriod,
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	oldLaws, err := qtx.ListRegistrationDataCollectionLawsByRegistrationId(ctx, oldRegistration.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	for position, law := range oldLaws {
		_, err = qtx.CreateRegistrationDataCollectionLaw(ctx, db.CreateRegistrationDataCollectionLawParams{
			RegistrationID: newRegistration.ID,
			LawID:          law.LawID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Failed to create data collection position %d:%v", position, err)), request)
		}
	}

	bodies, err := qtx.ListRegistrationDisclosuresByRegistrationID(ctx, oldRegistration.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	for i, disclosureBody := range bodies {
		_, err = qtx.CreateRegistrationDisclosure(ctx, db.CreateRegistrationDisclosureParams{
			RegistrationID:      newRegistration.ID,
			DisclosureBodyID:    disclosureBody.DisclosureBodyID,
			DisclosurePurposeID: disclosureBody.DisclosurePurposeID,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure body and purpose at position: %d", i)), request)
		}
	}

	countries, err := qtx.ListDataDisclosureCountryPurposeDescriptionByRegistrationID(ctx, oldRegistration.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for i, disclosureCountry := range countries {
		_, err = qtx.CreateDataDisclosureCountryPurposeDescription(ctx, db.CreateDataDisclosureCountryPurposeDescriptionParams{
			RegistrationID: newRegistration.ID,
			CountryID:      disclosureCountry.CountryID,
			Description:    disclosureCountry.Description,
			Purpose:        disclosureCountry.Purpose,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure country at position: %d", i)), request)
		}
	}

	applicationAttachments, err := qtx.GetAttachmentsByApplicationId(ctx, oldRegistration.ApplicationID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for i, att := range applicationAttachments {
		_, err = qtx.CreateAttachment(ctx, db.CreateAttachmentParams{
			ApplicationID: newApplication.ID,
			FileName:      att.FileName,
			Key:           att.Key,
			MimeType:      att.MimeType,
			Section:       att.Section,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure country at position: %d", i)), request)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return newApplication.TrackingNumber, nil

}

func (s service) Submit(ctx context.Context, request SubmitRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	user, err := utils.ResolveUser(ctx)
	if err != nil {
		return "", pkgError.SQLError[SubmitRequest](err, request)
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

	if _, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		Status: "SUBMITTED",
		ID:     reg.ApplicationID,
	}); err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	var data pgtype.JSONB
	data.Set(nil)

	if _, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: reg.ApplicationID,
		Status:        utils.ApplicationStatusSubmitted,
		Type:          "USER",
		UserID:        utils.NullUUID(user.ID()),
		Data:          data,
		Level:         1,
	}); err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	batch := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: reg.ApplicationID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: reg.ApplicationID, UserType: "LEGAL", ApprovalLevel: 1},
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

func (s service) GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) ([]ChangeResponse, pkgError.Error) {
	changes, err := s.db.GetChangesMadeByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, pkgError.SQLError[any](err, request)
	}

	resp := make([]ChangeResponse, len(changes))
	for i, ch := range changes {
		chm := utils.ChangeMade{}
		err = json.Unmarshal(ch.Changes.Bytes, &chm)
		if err != nil {
			return nil, pkgError.ValidationError[any](err, request)
		}
		resp[i] = ChangeResponse{
			Section:   ch.Section,
			FieldName: ch.FieldName,
			Changes:   chm,
		}
	}
	return resp, nil
}

func (s service) CheckNameChanged(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgError.Error) {
	exists, err := s.db.CheckNameChangedByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return false, pkgError.SQLError[any](err, request)
	}
	return exists, nil
}


func marshalDataCollectionPurposes(purposes []string) (string, error) {
    if purposes == nil {
        purposes = []string{}
    }
    raw, err := json.Marshal(purposes)
    return string(raw), err
}

func parseDataCollectionPurposes(raw string) []string {
    if raw == "" {
        return []string{}
    }
    var purposes []string
    if err := json.Unmarshal([]byte(raw), &purposes); err == nil {
        return purposes
    }
    return []string{raw}
}

