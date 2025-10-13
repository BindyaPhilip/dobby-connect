package registration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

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
	"github.com/jackc/pgx/v4"
)

type RegistrationServiceImpl interface {
	SaveEntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, pkgError.Error)
	SaveIndividualDetails(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error)
	SaveIndividualDetailsRenewal(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error)
	SaveEntityOrganizationDetailsRenewal(ctx context.Context, request EntityRegistrationRequest) (string, pkgError.Error)
	SaveDpoDetails(ctx context.Context, request DpoDetailsRequest) (string, pkgError.Error)
	SaveDataCategories(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error)
	SaveChildrenDataCollection(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error)
	SaveDataCollectionPurpose(ctx context.Context, request DataCollectionPurposeRequest) (string, pkgError.Error)
	SaveDataDisclosure(ctx context.Context, request DataDisclosureTransferRequest) (string, pkgError.Error)
	SaveSecurityMeasures(ctx context.Context, request SecurityMeasuresRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request AttachmentUploadRequest) (string, pkgError.Error)
	SubmitApplication(ctx context.Context, request SubmitApplicationRequest) (string, pkgError.Error)
	TechnicalApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error)
	LegalApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error)
	DirectorApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error)
	QueryLegalApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error)
	QueryTechnicalApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error)
	QueryDirectorApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error)
	RespondQuery(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error)

	// New get methods - only tracking number as parameter
	GetRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRegistrationResponse(ctx context.Context, request httpRequests.PagedRequest) (RegistrationResponse, pkgError.Error)
	GetDPODetails(ctx context.Context, request httpRequests.PagedRequest) (DpoDetailsResponse, pkgError.Error)
	GetDataCategories(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error)
	GetChildrenData(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error)
	GetDataCollectionPurpose(ctx context.Context, request httpRequests.PagedRequest) (DataCollectionPurposeResponse, pkgError.Error)
	GetDataDisclosure(ctx context.Context, request httpRequests.PagedRequest) (DataDisclosureTransferResponse, pkgError.Error)
	GetSecurityMeasures(ctx context.Context, request httpRequests.PagedRequest) (SecurityMeasuresResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (AttachmentUploadResponse, pkgError.Error)
	GetEntityDetails(ctx context.Context, request httpRequests.PagedRequest) (EntityRegistrationResponse, pkgError.Error)
	GetIndividualDetails(ctx context.Context, request httpRequests.PagedRequest) (IndividualRegistrationResponse, pkgError.Error)
	RetryAccountCreation(ctx context.Context, request RetryAccountCreationRequest) (interface{}, pkgError.Error)
	GetQueryResponse(ctx context.Context, request httpRequests.PagedRequest) ([]QueryResponse, pkgError.Error)
	GetLatestQueryResponse(ctx context.Context, request httpRequests.PagedRequest) (QueryResponse, pkgError.Error)
}

func NewRegistrationServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient) RegistrationServiceImpl {
	if err := initBusinessAccount(db.Queries, context.TODO()); err != nil {
		log.Fatal(err)
	}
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

func (s service) RetryAccountCreation(ctx context.Context, request RetryAccountCreationRequest) (interface{}, pkgError.Error) {

	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("User making request not autenticated. "), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCollectionPurposeResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number, try again"), request.TrackingNumber)
		}
		return nil, pkgError.ValidationError[any](err, request)
	}

	newUserArgs := auth.RegisterUserRequest{
		AccountID: BUSINESS_ACCOUNT_ID, Username: registration.Email, Phone: registration.Phone,
	}
	if registration.Type == db.RegistrationTypeINDIVIDUAL {
		if individual, err := s.db.FindIndividualByRegistrationId(ctx, registration.ID); err == nil {
			newUserArgs.Profile = &auth.ProfileRequest{FirstName: individual.FirstName, LastName: individual.LastName}
		}
	} else if entity, err := s.db.FindEntityBasicDetailByRegistrationId(ctx, registration.ID); err == nil {
		newUserArgs.Profile = &auth.ProfileRequest{FirstName: entity.OrganisationName, LastName: entity.RegistrationNumber}
	}

	if newUserArgs.Profile == nil {
		return "", pkgError.SQLError[any](errors.New("Profile data not set for the registration type"), request)
	}

	data, err := auth.Http(nil).RegisterUser(ctx, newUserArgs)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	return data, nil
}

func (s service) GetDataCollectionPurpose(ctx context.Context, request httpRequests.PagedRequest) (DataCollectionPurposeResponse, pkgError.Error) {

	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DataCollectionPurposeResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required! "), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCollectionPurposeResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number "), request.TrackingNumber)
		}
		return DataCollectionPurposeResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	purpose, err := s.db.GetRegistrationDataCollectionPurposeByRegistrationId(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCollectionPurposeResponse{}, pkgError.ValidationError[any](errors.New("Purpose for data collection not submitted for this tracking number! "), registration.ID)
		}
	}

	law, _ := s.db.GetLawForDataCollectionById(ctx, purpose.LawForDataCollectionID)

	return DataCollectionPurposeResponse{
		TrackingNumber:         registration.TrackingNumber,
		Purpose:                purpose.Purpose,
		LawForDataCollectionId: purpose.LawForDataCollectionID,
		LawForDataCollection:   law.Name,
		TotalRecords:           purpose.TotalRecords,
		PercentageAnnualGrowth: purpose.PercentageAnnualGrowth,
		RetentionPeriod:        purpose.RetentionPeriod,
	}, nil
}

func (s service) SaveDataCollectionPurpose(ctx context.Context, request DataCollectionPurposeRequest) (string, pkgError.Error) {
	registration, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	_, err = s.db.CreateRegistrationDataCollectionPurpose(ctx, db.CreateRegistrationDataCollectionPurposeParams{
		RegistrationID:         registration.ID,
		Purpose:                request.Purpose,
		LawForDataCollectionID: utils.StringToUUID(request.LawForDataCollectionId),
		PercentageAnnualGrowth: request.PercentageAnnualGrowth,
		RetentionPeriod:        request.RetentionPeriod,
		TotalRecords:           request.TotalRecords,
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveChildrenDataCollection(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error) {
	application, err := s.canUpdate(ctx, request.TrackingNumber)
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

	err = qtx.DeleteRegistrationChildrenDataByRegistrationID(ctx, application.ID)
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

		_, err = qtx.CreateRegistrationChildrenData(ctx, db.CreateRegistrationChildrenDataParams{
			RegistrationID:   application.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save children data collection point: %s", dataCollection.Name)), request)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveDataCategories(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error) {
	application, err := s.canUpdate(ctx, request.TrackingNumber)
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

	err = qtx.DeleteRegistrationDataCollectionsByRegistrationID(ctx, application.ID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for _, item := range request.DataCategories {

		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		if dataCollection.Scope != utils.DataCollectionScopeAll {
			return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid data collection scope: %s", dataCollection.Scope)), request)
		}

		_, err = qtx.CreateRegistrationDataCollection(ctx, db.CreateRegistrationDataCollectionParams{
			RegistrationID:   application.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data collection point: %s", dataCollection.Name)), request)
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

	villageId, err := s.processVillageId(ctx, utils.StringToUUID(request.VillageID))
	if err != nil {
		return "", pkgError.ValidationError[any](errors.New("Unable to handle selected village "), request)
	}

	dpo, err := qtx.CreateDPODetail(ctx, db.CreateDPODetailParams{
		Email:             request.Email,
		Phone:             request.Phone,
		Type:              request.Type,
		FirstName:         request.FirstName,
		LastName:          request.LastName,
		YearsOfExperience: sql.NullInt32{Int32: int32(request.YearsOfExperience), Valid: true},
		OtherTitles:       utils.StringSliceToJsonB(request.OtherTitles),
		RegistrationID:    registration.ID,
		VillageID:         villageId,
		TitleID:           utils.StringToUUID(request.TitleID),
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to save dpo detail "), request)
	}

	for _, memberShipId := range request.Memberships {
		_, err := qtx.CreateDPOMembership(ctx, db.CreateDPOMembershipParams{
			DpoDetailID:              dpo.ID,
			ProfessionalMembershipID: utils.StringToUUID(memberShipId),
		})
		if err != nil {
			fmt.Println(err)
			return "", pkgError.SQLError[any](errors.New("Unable to save dpo membership "), request)
		}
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

	for _, qualificationId := range request.Qualifications {
		_, err := qtx.CreateDPOQualification(ctx, db.CreateDPOQualificationParams{
			DpoDetailID:                 dpo.ID,
			ProfessionalQualificationID: utils.StringToUUID(qualificationId),
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Unable to save qualification "), request)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveIndividualDetails(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error) {
	villageId := utils.StringToUUID(request.VillageId)
	villageId_, err := s.processVillageId(ctx, villageId)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	classificationId := utils.StringToUUID(request.ClassificationId)
	natureOfBusinessId := utils.StringToUUID(request.NatureOfBusinessId)
	primaryRegulatorId := utils.StringToUUID(request.PrimaryRegulatorId)

	application, err := s.createApplication(ctx, "REGISTRATION", "RG")
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	registration, err := s.createRegistration(ctx, db.CreateRegistrationParams{
		ApplicationID:      application.ID,
		Email:              request.Email,
		Phone:              request.Phone,
		ClassificationID:   classificationId,
		NatureOfBusinessID: natureOfBusinessId,
		VillageID:          villageId_,
		IsBanking:          request.IsBanking,
		StreetAddress:      request.StreetAddress,
		Category:           request.Category,
		Type:               db.RegistrationTypeINDIVIDUAL,
		PrimaryRegulatorID: uuid.NullUUID{UUID: primaryRegulatorId, Valid: len(request.PrimaryRegulatorId) > 6},
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	byRegNumber, err := s.db.FindIndividualByIdNumber(ctx, request.IdNumber)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, request)
		}
	}

	if byRegNumber.ID != uuid.Nil && registration.ID != byRegNumber.RegistrationID {
		return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Identity number %s already submitted", request.IdNumber)), request)
	}

	byRegId, err := s.db.FindIndividualByRegistrationId(ctx, registration.ID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, nil)
		}
		err := s.createIndividualBasicDetails(ctx, registration.ID, request)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	} else {
		_, err = s.db.UpdateIndividualBasicDetails(ctx, db.UpdateIndividualBasicDetailsParams{
			ID:        byRegId.ID,
			IDNumber:  request.IdNumber,
			IDType:    request.IdType,
			FirstName: request.FirstName,
			LastName:  request.LastName,
		})
	}

	return application.TrackingNumber, nil
}

func (s service) GetRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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
		Column1: request.Search,
		Column2: request.Status,
		Column3: startDate,
		Column4: endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRegistrations(ctx, db.ListRegistrationsParams{
		Column1: request.Search,
		Column2: request.Status,
		Column3: startDate,
		Column4: endDate,
		Column5: limit,
		Column6: (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]RegistrationResponse, 0)

	for _, item := range data {

		var r *uuid.UUID
		if item.PrimaryRegulatorID.Valid {
			r = &item.PrimaryRegulatorID.UUID
		}

		res = append(res, RegistrationResponse{
			Email:              item.Email,
			Phone:              item.Phone,
			Category:           item.Category,
			Type:               item.ApplicationType,
			CreatedAt:          item.ApplicationCreatedAt.Format(time.DateOnly),
			UpdatedAt:          item.BusinessUpdatedAt.Format(time.DateOnly),
			Status:             item.ApplicationStatus,
			StreetAddress:      item.StreetAddress,
			ClassificationId:   item.ClassificationID,
			NatureOfBusinessId: item.NatureOfBusinessID,
			PrimaryRegulatorId: r,
			VillageId:          item.VillageID,
			IsBanking:          item.IsBanking,
			TrackingNumber:     item.TrackingNumber,
			ApplicationId:      item.ApplicationID,
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SaveEntityOrganizationDetails(ctx context.Context, request EntityRegistrationRequest) (string, pkgError.Error) {

	villageId := utils.StringToUUID(request.VillageId)
	villageId_, err := s.processVillageId(ctx, villageId)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	classificationId := utils.StringToUUID(request.ClassificationId)
	natureOfBusinessId := utils.StringToUUID(request.NatureOfBusinessId)
	primaryRegulatorId := utils.StringToUUID(request.PrimaryRegulatorId)

	application, err := s.createApplication(ctx, "REGISTRATION", "RG")
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	registration, err := s.createRegistration(ctx, db.CreateRegistrationParams{
		ApplicationID:      application.ID,
		Email:              request.Email,
		Phone:              request.Phone,
		ClassificationID:   classificationId,
		NatureOfBusinessID: natureOfBusinessId,
		VillageID:          villageId_,
		IsBanking:          request.IsBanking,
		StreetAddress:      request.StreetAddress,
		Category:           request.Category,
		Type:               db.RegistrationTypeENTITY,
		PrimaryRegulatorID: uuid.NullUUID{UUID: primaryRegulatorId, Valid: len(request.PrimaryRegulatorId) > 6},
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	byRegNumber, err := s.db.FindEntityBasicDetailByRegistrationNumber(ctx, request.RegistrationNumber)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, request)
		}
	}

	if byRegNumber.ID != uuid.Nil && registration.ID != byRegNumber.RegistrationID {
		return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Registration number %s already submitted", request.RegistrationNumber)), request)
	}

	byRegId, err := s.db.FindEntityBasicDetailByRegistrationId(ctx, registration.ID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, nil)
		}
		err := s.createEntityBasicDetails(ctx, registration.ID, request)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	} else {
		_, err = s.db.UpdateEntityBasicDetails(ctx, db.UpdateEntityBasicDetailsParams{
			ID:                 byRegId.ID,
			EntityType:         request.EntityType,
			RegistrationNumber: request.RegistrationNumber,
			OrganisationName:   request.OrganizationName,
		})
	}

	return application.TrackingNumber, nil
}

func (s service) SaveIndividualDetailsRenewal(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.AuthError[any](fmt.Errorf("user not authorized"), "Unauthorized")
	}

	registeredEntity, err := s.db.GetRegistryEntityByUserId(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if activeLicense, err := s.db.GetActiveLicenseByRegistryID(ctx, registeredEntity.ID); err == nil && activeLicense.ID != uuid.Nil {
		return "", pkgError.ValidationError[any](errors.New("You already have an active license"), request)
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", pkgError.SQLError[any](err, request)
	}
	villageId := utils.StringToUUID(request.VillageId)
	villageId_, err := s.processVillageId(ctx, villageId)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if registeredEntity.Type != db.RegistrationTypeINDIVIDUAL {
		return "", pkgError.ValidationError[any](errors.New("Cannot change registry type"), request)
	}

	if registeredEntity.RegistrationNumber != request.IdNumber {
		return "", pkgError.ValidationError[any](errors.New("Cannot change your ID number"), request)
	}

	classificationId := utils.StringToUUID(request.ClassificationId)
	natureOfBusinessId := utils.StringToUUID(request.NatureOfBusinessId)
	primaryRegulatorId := utils.StringToUUID(request.PrimaryRegulatorId)

	application, err := s.createApplication(ctx, "RENEWAL", "RN")
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	registration, err := s.createRegistration(ctx, db.CreateRegistrationParams{
		ApplicationID:      application.ID,
		Email:              request.Email,
		Phone:              request.Phone,
		ClassificationID:   classificationId,
		NatureOfBusinessID: natureOfBusinessId,
		VillageID:          villageId_,
		IsBanking:          request.IsBanking,
		StreetAddress:      request.StreetAddress,
		Category:           request.Category,
		Type:               db.RegistrationTypeINDIVIDUAL,
		PrimaryRegulatorID: uuid.NullUUID{UUID: primaryRegulatorId, Valid: len(request.PrimaryRegulatorId) > 6},
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	byRegId, err := s.db.FindIndividualByRegistrationId(ctx, registration.ID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, nil)
		}
		err := s.createIndividualBasicDetails(ctx, registration.ID, request)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	} else {
		_, err = s.db.UpdateIndividualBasicDetails(ctx, db.UpdateIndividualBasicDetailsParams{
			ID:        byRegId.ID,
			IDNumber:  request.IdNumber,
			IDType:    request.IdType,
			FirstName: request.FirstName,
			LastName:  request.LastName,
		})
	}

	return application.TrackingNumber, nil

	return application.TrackingNumber, nil
}

func (s service) SaveEntityOrganizationDetailsRenewal(ctx context.Context, request EntityRegistrationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	registeredEntity, err := s.db.GetRegistryEntityByUserId(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if activeLicense, err := s.db.GetActiveLicenseByRegistryID(ctx, registeredEntity.ID); err == nil && activeLicense.ID != uuid.Nil {
		return "", pkgError.ValidationError[any](errors.New("You already have an active license"), request)
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", pkgError.SQLError[any](err, request)
	}
	villageId := utils.StringToUUID(request.VillageId)
	villageId_, err := s.processVillageId(ctx, villageId)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if registeredEntity.Type != db.RegistrationTypeENTITY {
		return "", pkgError.ValidationError[any](errors.New("Cannot change registry type"), request)
	}

	if registeredEntity.RegistrationNumber != request.RegistrationNumber {
		return "", pkgError.ValidationError[any](errors.New("Cannot change your registration number"), request)
	}

	classificationId := utils.StringToUUID(request.ClassificationId)
	natureOfBusinessId := utils.StringToUUID(request.NatureOfBusinessId)
	primaryRegulatorId := utils.StringToUUID(request.PrimaryRegulatorId)

	application, err := s.createApplication(ctx, "RENEWAL", "RN")
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	registration, err := s.createRegistration(ctx, db.CreateRegistrationParams{
		ApplicationID:      application.ID,
		Email:              request.Email,
		Phone:              request.Phone,
		ClassificationID:   classificationId,
		NatureOfBusinessID: natureOfBusinessId,
		VillageID:          villageId_,
		IsBanking:          request.IsBanking,
		StreetAddress:      request.StreetAddress,
		Category:           request.Category,
		Type:               db.RegistrationTypeENTITY,
		PrimaryRegulatorID: uuid.NullUUID{UUID: primaryRegulatorId, Valid: len(request.PrimaryRegulatorId) > 6},
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	byRegNumber, err := s.db.FindEntityBasicDetailByRegistrationNumber(ctx, request.RegistrationNumber)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, request)
		}
	}

	if byRegNumber.ID != uuid.Nil && registration.ID != byRegNumber.RegistrationID {
		return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Registration number %s already submitted", request.RegistrationNumber)), request)
	}

	byRegId, err := s.db.FindEntityBasicDetailByRegistrationId(ctx, registration.ID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, nil)
		}
		err := s.createEntityBasicDetails(ctx, registration.ID, request)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	} else {
		_, err = s.db.UpdateEntityBasicDetails(ctx, db.UpdateEntityBasicDetailsParams{
			ID:                 byRegId.ID,
			EntityType:         request.EntityType,
			RegistrationNumber: request.RegistrationNumber,
			OrganisationName:   request.OrganizationName,
		})
	}

	return application.TrackingNumber, nil

}

func (s service) createApplication(ctx context.Context, appType, prefix string) (db.Application, error) {

	app, err := s.db.CreateApplication(ctx, db.CreateApplicationParams{
		Prefix: prefix,
		Type:   appType,
		Status: utils.ApplicationStatusDraft,
	})

	if err != nil {
		return db.Application{}, pkgError.SQLError[any](err, nil)
	}

	return app, nil
}

func (s service) createRegistration(ctx context.Context, createRegistrationParams db.CreateRegistrationParams) (db.CreateRegistrationRow, error) {
	data, err := s.db.CreateRegistration(ctx, createRegistrationParams)
	if err != nil {
		return db.CreateRegistrationRow{}, pkgError.SQLError[any](err, nil)
	}

	return data, nil
}

func (s service) processVillageId(ctx context.Context, villageId uuid.UUID) (uuid.UUID, error) {
	data, err := s.db.GetAdminUnitByID(ctx, villageId)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return villageId, nil
		}
		return s.createAdminUnit(ctx, villageId)
	}
	return data.ID, nil
}

func (s service) createAdminUnit(ctx context.Context, villageId uuid.UUID) (uuid.UUID, error) {

	marshal, _ := json.Marshal(villageId)

	fmt.Println("Creating Admin Unit", villageId)

	data, err := s.db.CreateAdminUnit(ctx, db.CreateAdminUnitParams{
		ID:   villageId,
		Name: "Admin Unit " + villageId.String(),
		Type: "VILLAGE",
		Data: pgtype.JSONB{
			Status: pgtype.Present,
			Bytes:  marshal,
		},
	})

	if err != nil {
		return uuid.UUID{}, err
	}

	return data.ID, nil
}

func (s service) createEntityBasicDetails(ctx context.Context, registrationId uuid.UUID, request EntityRegistrationRequest) error {

	_, err := s.db.CreateEntityBasicDetail(ctx, db.CreateEntityBasicDetailParams{
		EntityType:         request.EntityType,
		RegistrationNumber: request.RegistrationNumber,
		OrganisationName:   request.OrganizationName,
		RegistrationID:     registrationId,
	})

	return err
}

func (s service) createIndividualBasicDetails(ctx context.Context, registrationId uuid.UUID, request IndividualRegistrationRequest) error {

	_, err := s.db.CreateIndividualBasicDetails(ctx, db.CreateIndividualBasicDetailsParams{
		RegistrationID: registrationId,
		IDNumber:       request.IdNumber,
		IDType:         request.IdType,
		FirstName:      request.FirstName,
		LastName:       request.LastName,
	})

	return err
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetRegistrationByTrackingNumberRow, error) {

	application, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetRegistrationByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if application.ApplicationStatus != utils.ApplicationStatusDraft && application.ApplicationStatus != utils.ApplicationStatusQueried {
		return db.GetRegistrationByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the application status is: %s", trackingNumber)), nil)
	}

	return application, nil
}

func (s service) validateDataOption(ctx context.Context, categories SingleDataCategoryRequest) (db.GetDataCollectionByIDRow, error) {
	item, err := s.db.GetDataCollectionByID(ctx, utils.StringToUUID(categories.ItemId))
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetDataCollectionByIDRow{}, pkgError.ValidationError[any](errors.New("Invalid item ID "), err)
		}

		return db.GetDataCollectionByIDRow{}, pkgError.SQLError[any](err, nil)
	}

	check, missingItems := checkIfElementsExists(categories.Options, item.Options)
	if !check {
		return db.GetDataCollectionByIDRow{}, errors.New(fmt.Sprintf("Invalid item(s) '%s' selected for %s", missingItems, item.Name))
	}

	return item, nil
}

func (s service) SaveDataDisclosure(ctx context.Context, request DataDisclosureTransferRequest) (string, pkgError.Error) {
	application, err := s.canUpdate(ctx, request.TrackingNumber)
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
			fmt.Println("Rolling back transaction:", err)
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	err = qtx.DeleteDataDisclosureBodiesAndPurposesByRegistrationID(ctx, application.ID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for i, disclosureBody := range request.Bodies {
		exists, err := qtx.ExistsDataDisclosurePersonBodyById(ctx, utils.StringToUUID(disclosureBody.BodyID))
		if !exists {
			return "", pkgError.ValidationError[any](fmt.Errorf("Body with id %s doesn't exist", disclosureBody.BodyID), request)
		}

		exists, err = qtx.ExistsDataDisclosurePurposeById(ctx, utils.StringToUUID(disclosureBody.PurposeID))
		if !exists {
			return "", pkgError.ValidationError[any](fmt.Errorf("Purpose with id %s doesn't exist", disclosureBody.PurposeID), request)
		}

		_, err = qtx.CreateDataDisclosureBodyAndPurpose(ctx, db.CreateDataDisclosureBodyAndPurposeParams{
			RegistrationID:      application.ID,
			DisclosureBodyID:    utils.StringToUUID(disclosureBody.BodyID),
			DisclosurePurposeID: utils.StringToUUID(disclosureBody.PurposeID),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure body and purpose at position: %d", i)), request)
		}
	}

	err = qtx.DeleteDataDisclosureCountryPurposeDescriptionByRegistrationID(ctx, application.ID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for i, disclosureCountry := range request.Countries {
		exists, err := qtx.ExistsAdminUnitById(ctx, utils.StringToUUID(disclosureCountry.CountryID))
		if !exists {
			return "", pkgError.ValidationError[any](fmt.Errorf("Country with id %s doesn't exist", disclosureCountry.CountryID), request)
		}

		_, err = qtx.CreateDataDisclosureCountryPurposeDescription(ctx, db.CreateDataDisclosureCountryPurposeDescriptionParams{
			RegistrationID: application.ID,
			CountryID:      utils.StringToUUID(disclosureCountry.CountryID),
			Description:    utils.StringToNullString(disclosureCountry.Description),
			Purpose:        disclosureCountry.Purpose,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure country at position: %d", i)), request)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveSecurityMeasures(ctx context.Context, request SecurityMeasuresRequest) (string, pkgError.Error) {
	application, err := s.canUpdate(ctx, request.TrackingNumber)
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

	err = qtx.DeleteRegistrationSecurityMeasuresByRegistrationID(ctx, application.ID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for _, item := range request.PhysicalMeasures {

		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}
		if dataCollection.Scope != utils.DataCollectionScopePhysicalMeasures {
			return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid data collection scope: %s, its not for PHYSICAL_SECURITY_MEASURES", dataCollection.Scope)), request)
		}

		_, err = qtx.CreateRegistrationSecurityMeasures(ctx, db.CreateRegistrationSecurityMeasuresParams{
			RegistrationID:   application.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save children data collection point: %s", dataCollection.Name)), request)
		}
	}

	for _, item := range request.SecurityMeasures {

		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		if dataCollection.Scope != utils.DataCollectionScopeSecurityMeasures {
			return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid data collection scope: %s, its not for SECURITY_MEASURES", dataCollection.Scope)), request)
		}

		_, err = qtx.CreateRegistrationSecurityMeasures(ctx, db.CreateRegistrationSecurityMeasuresParams{
			RegistrationID:   application.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save children data collection point: %s", dataCollection.Name)), request)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveAttachments(ctx context.Context, request AttachmentUploadRequest) (string, pkgError.Error) {
	application, err := s.canUpdate(ctx, request.TrackingNumber)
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
	for _, att := range request.Attachments {
		_, err = qtx.CreateAttachment(ctx, db.CreateAttachmentParams{
			RegistrationID: application.ID,
			Key:            att.Key,
			FileName:       att.FileName,
		})
	}
	if err != nil {
		return "", nil
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func checkIfElementsExists(optionsA []string, data pgtype.JSONB) (allExist bool, missing []string) {

	optionsB, err := utils.JSONBToStringSlice(data)
	if err != nil {
		fmt.Println(fmt.Sprintf("Error converting data to JSONB: %s", err))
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

func (s service) GetRegistrationResponse(ctx context.Context, request httpRequests.PagedRequest) (RegistrationResponse, pkgError.Error) {

	item, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return RegistrationResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number: "+request.TrackingNumber), nil)
		}

		return RegistrationResponse{}, pkgError.ValidationError[any](err, request)
	}

	var r *uuid.UUID
	if item.PrimaryRegulatorID.Valid {
		r = &item.PrimaryRegulatorID.UUID
	}

	classification, err := s.db.GetClassificationById(ctx, item.ClassificationID)
	var classificationName *string
	if err != nil {
		classificationName = &classification.Description
	}

	nature, err := s.db.GetNatureOfBusinessById(ctx, item.NatureOfBusinessID)
	var natureName *string
	if err != nil {
		natureName = &nature.Name
	}

	var regulatorName *string
	if item.PrimaryRegulatorID.Valid {
		regulator, err := s.db.GetRegulatorById(ctx, item.PrimaryRegulatorID.UUID)
		if err != nil {
			regulatorName = &regulator.Name
		}
	}

	res := RegistrationResponse{
		Email:              item.Email,
		Phone:              item.Phone,
		Category:           item.Category,
		Type:               string(item.Type),
		CreatedAt:          item.ApplicationCreatedAt.Format(time.DateOnly),
		UpdatedAt:          item.BusinessUpdatedAt.Format(time.DateOnly),
		Status:             item.ApplicationStatus,
		StreetAddress:      item.StreetAddress,
		ClassificationId:   item.ClassificationID,
		NatureOfBusinessId: item.NatureOfBusinessID,
		PrimaryRegulatorId: r,
		Classification:     classificationName,
		VillageId:          item.VillageID,
		IsBanking:          item.IsBanking,
		TrackingNumber:     item.TrackingNumber,
		ApplicationId:      item.ApplicationID,
		NatureOfBusiness:   natureName,
		PrimaryRegulator:   regulatorName,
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

	dbBodies, err := s.db.ListDataDisclosureBodyAndPurposesByRegistrationID(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataDisclosureTransferResponse{}, pkgError.ValidationError[any](errors.New("Purpose for data collection not submitted for this tracking number! "), registration.ID)
		}
	}

	bodies := make([]DisclosureBodyAndPurposeResponse, 0)
	for _, body := range dbBodies {
		bodies = append(bodies, DisclosureBodyAndPurposeResponse{
			ID:        body.ID,
			BodyID:    body.DisclosureBodyID,
			PurposeID: body.DisclosurePurposeID,
		})
	}

	dbCountries, err := s.db.ListDataDisclosureCountryPurposeDescriptionByRegistrationID(ctx, registration.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DataDisclosureTransferResponse{}, pkgError.ValidationError[any](errors.New("Purpose for data collection not submitted for this tracking number! "), registration.ID)
	}

	countries := make([]DisclosureCountryAndPurposeResponse, 0)
	for _, country := range dbCountries {
		countries = append(countries, DisclosureCountryAndPurposeResponse{
			ID:          country.ID,
			Description: country.Description.String,
			Purpose:     country.Purpose,
		})
	}

	return DataDisclosureTransferResponse{
		TrackingNumber:      registration.TrackingNumber,
		Bodies:              bodies,
		TransferDataOutside: len(countries) > 1,
		Countries:           countries,
	}, nil
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (AttachmentUploadResponse, pkgError.Error) {

	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return AttachmentUploadResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required! "), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AttachmentUploadResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number "), request.TrackingNumber)
		}
		return AttachmentUploadResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dbAttachments, err := s.db.GetAttachmentsByRegistrationId(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AttachmentUploadResponse{}, pkgError.ValidationError[any](errors.New("Purpose for data collection not submitted for this tracking number! "), registration.ID)
		}
	}
	attachments := make([]AttachmentResponse, 0)
	for _, attachment := range dbAttachments {
		attachments = append(attachments, AttachmentResponse{
			ID:       attachment.ID,
			Key:      attachment.Key,
			FileName: attachment.FileName,
		})
	}

	return AttachmentUploadResponse{
		TrackingNumber: registration.TrackingNumber,
		Attachments:    attachments,
	}, nil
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

	dbDataCategories, err := s.db.GetRegistrationDataCollectionsByRegistrationID(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Data categories not submitted for this tracking number!"), registration.ID)
		}
		return DataCategoryResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dataCategories := make([]SingleDataCategoryResponse, 0)
	for _, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return DataCategoryResponse{}, pkgError.SQLError[any](errors.New("Error parsing data category options"), request)
		}

		dataCategories = append(dataCategories, SingleDataCategoryResponse{
			ItemId:  category.DataCollectionID.String(),
			Options: options,
		})
	}

	return DataCategoryResponse{
		TrackingNumber: registration.TrackingNumber,
		DataCategories: dataCategories,
	}, nil
}

func (s service) GetChildrenData(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error) {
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

	dbChildrenData, err := s.db.GetRegistrationChildrenDataByRegistrationID(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Children data not submitted for this tracking number!"), registration.ID)
		}
		return DataCategoryResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	childrenData := make([]SingleDataCategoryResponse, 0)
	for _, childData := range dbChildrenData {
		options, err := utils.JSONBToStringSlice(childData.Options)
		if err != nil {
			return DataCategoryResponse{}, pkgError.SQLError[any](errors.New("Error parsing children data options"), request)
		}

		childrenData = append(childrenData, SingleDataCategoryResponse{
			ItemId:  childData.DataCollectionID.String(),
			Options: options,
		})
	}

	return DataCategoryResponse{
		TrackingNumber: registration.TrackingNumber,
		DataCategories: childrenData,
	}, nil
}

func (s service) GetDPODetails(ctx context.Context, request httpRequests.PagedRequest) (DpoDetailsResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DpoDetailsResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DpoDetailsResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dpoDetails, err := s.db.GetDPODetailByRegistrationId(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DpoDetailsResponse{}, pkgError.ValidationError[any](errors.New("DPO details not submitted for this tracking number!"), registration.ID)
		}
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	// Get memberships
	memberships, err := s.db.ListDPOMembershipsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO memberships"), request)
	}

	membershipIDs := make([]string, 0)
	for _, membership := range memberships {
		membershipIDs = append(membershipIDs, membership.ProfessionalMembershipID.String())
	}

	// Get certifications
	certifications, err := s.db.ListDPOCertificationsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO certifications"), request)
	}

	certificationIDs := make([]string, 0)
	for _, cert := range certifications {
		certificationIDs = append(certificationIDs, cert.ProfessionalCertificationID.String())
	}

	// Get qualifications
	qualifications, err := s.db.ListDPOQualificationsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO qualifications"), request)
	}

	qualificationIDs := make([]string, 0)
	for _, qual := range qualifications {
		qualificationIDs = append(qualificationIDs, qual.ProfessionalQualificationID.String())
	}

	// Parse other titles
	otherTitles, err := utils.JSONBToStringSlice(dpoDetails.OtherTitles)
	if err != nil {
		otherTitles = []string{}
	}

	return DpoDetailsResponse{
		TrackingNumber:    registration.TrackingNumber,
		Email:             dpoDetails.Email,
		Phone:             dpoDetails.Phone,
		Type:              dpoDetails.Type,
		FirstName:         dpoDetails.FirstName,
		LastName:          dpoDetails.LastName,
		YearsOfExperience: int(dpoDetails.YearsOfExperience.Int32),
		OtherTitles:       otherTitles,
		VillageID:         dpoDetails.VillageID.String(),
		TitleID:           dpoDetails.TitleID.String(),
		Memberships:       membershipIDs,
		Certifications:    certificationIDs,
		Qualifications:    qualificationIDs,
	}, nil
}

func (s service) GetSecurityMeasures(ctx context.Context, request httpRequests.PagedRequest) (SecurityMeasuresResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return SecurityMeasuresResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SecurityMeasuresResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return SecurityMeasuresResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dbSecurityMeasures, err := s.db.GetRegistrationSecurityMeasuresByRegistrationID(ctx, registration.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SecurityMeasuresResponse{}, pkgError.ValidationError[any](errors.New("Security measures not submitted for this tracking number!"), registration.ID)
		}
		return SecurityMeasuresResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	securityMeasures := make([]SingleDataCategoryResponse, 0)
	physicalMeasures := make([]SingleDataCategoryResponse, 0)

	for _, measure := range dbSecurityMeasures {
		options, err := utils.JSONBToStringSlice(measure.Options)
		if err != nil {
			return SecurityMeasuresResponse{}, pkgError.SQLError[any](errors.New("Error parsing security measure options"), request)
		}

		dataCollection, err := s.db.GetDataCollectionByID(ctx, measure.DataCollectionID)
		if err != nil {
			continue // Skip if we can't determine the scope
		}

		item := SingleDataCategoryResponse{
			ItemId:  measure.DataCollectionID.String(),
			Options: options,
		}

		switch dataCollection.Scope {
		case utils.DataCollectionScopeSecurityMeasures:
			securityMeasures = append(securityMeasures, item)
		case utils.DataCollectionScopePhysicalMeasures:
			physicalMeasures = append(physicalMeasures, item)
		}
	}

	return SecurityMeasuresResponse{
		TrackingNumber:   registration.TrackingNumber,
		SecurityMeasures: securityMeasures,
		PhysicalMeasures: physicalMeasures,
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
		ID:                 entity.ID,
		RegistrationNumber: entity.RegistrationNumber,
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
		ID:        individual.ID,
		IdNumber:  individual.IDNumber,
		IdType:    individual.IDType,
		FirstName: individual.FirstName,
		LastName:  individual.LastName,
	}, nil
}

func (s service) SubmitApplication(ctx context.Context, request SubmitApplicationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	application, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	if application.ApplicationStatus != utils.ApplicationStatusQueried {
		return "", pkgError.ValidationError[any](fmt.Errorf("application is not in queried status"), request)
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
	lastEntry, err := qtx.GetLastEntryByApplicationId(ctx, application.ApplicationID)
	newApplicationStatus := utils.ApplicationStatusAwaitingLegalReview
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.SQLError[any](err, request)
		}
	} else {
		if lastEntry.Type == "TECHNICAL" {
			newApplicationStatus = utils.ApplicationStatusAwaitingTechnicalReview
		}
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     application.ApplicationID,
		Status: newApplicationStatus,
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Updating status error: "+err.Error()), request)
	}

	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: application.ApplicationID,
		Status:        newApplicationStatus,
		Type:          "USER",
		UserID:        user.ID(),
		Data:          data,
		Description:   sql.NullString{String: request.Comment, Valid: len(request.Comment) > 0},
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Creating application status error: "+err.Error()), request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil

}
func (s service) TechnicalApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error) {
	application, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	request.Status = utils.ApplicationStatusApproved

	if application.ApplicationStatus != utils.ApplicationStatusSubmitted && application.ApplicationStatus != utils.ApplicationStatusAwaitingTechnicalReview {
		return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Application status must be submitted or Awaiting technical review not '%s'", application.ApplicationStatus)), request.TrackingNumber)
	}

	checkTech, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
		ApplicationID: application.ApplicationID,
		UserType:      "TECHNICAL",
		Status:        utils.ApplicationStatusApproved,
	})
	if checkTech {
		///TODO Check if it was bounced back by director, other wise block 2nd approval
		return request.TrackingNumber, pkgError.ValidationError[any](errors.New("Technical already approved the application. "), request)
	}

	newApplicationStatus := utils.ApplicationStatusAwaitingLegalReview
	checkLegal, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
		ApplicationID: application.ApplicationID,
		UserType:      "LEGAL",
		Status:        utils.ApplicationStatusApproved,
	})

	if checkLegal {
		newApplicationStatus = utils.ApplicationStatusAwaitingDirectorReview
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

	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: application.ApplicationID,
		Status:        strings.ToUpper(request.Status),
		Type:          "TECHNICAL",
		Data:          data,
		UserID:        utils.StringToUUID(request.UserID),
		Description:   sql.NullString{String: request.Description, Valid: len(request.Description) > 0},
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     application.ApplicationID,
		Status: strings.ToUpper(newApplicationStatus),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction"), request)
	}

	return request.TrackingNumber, nil
}

func (s service) LegalApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	application, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	request.Status = utils.ApplicationStatusApproved

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number! "), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	if application.ApplicationStatus != utils.ApplicationStatusSubmitted && application.ApplicationStatus != utils.ApplicationStatusAwaitingLegalReview {
		return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Application status must be submitted or awaiting legal review not '%s'", application.ApplicationStatus)), request.TrackingNumber)
	}

	checkLegal, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
		ApplicationID: application.ApplicationID,
		UserType:      "LEGAL",
		Status:        utils.ApplicationStatusApproved,
	})
	if checkLegal {
		///TODO Check if it was bounced back by director, other wise block 2nd approval
		return request.TrackingNumber, pkgError.ValidationError[any](errors.New("Legal already approved the application. "), request)
	}

	newApplicationStatus := utils.ApplicationStatusAwaitingTechnicalReview
	checkTech, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
		ApplicationID: application.ApplicationID,
		UserType:      "TECHNICAL",
		Status:        utils.ApplicationStatusApproved,
	})
	if checkTech {
		newApplicationStatus = utils.ApplicationStatusAwaitingDirectorReview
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
	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: application.ApplicationID,
		Status:        strings.ToUpper(request.Status),
		Type:          "LEGAL",
		UserID:        utils.StringToUUID(request.UserID),
		Data:          data,
		Description:   sql.NullString{String: request.Description, Valid: len(request.Description) > 0},
	})

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     application.ApplicationID,
		Status: strings.ToUpper(newApplicationStatus),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) NextTrackingNumberInSequence(ctx context.Context, prefix string, infix string, usage string) (string, error) {
	id, err := s.db.SelectUpdateNextTrackingNumberInSequence(ctx, db.SelectUpdateNextTrackingNumberInSequenceParams{
		Column1:  prefix,
		Column2:  infix,
		SeqUsage: usage,
		Lpad:     4,
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

func formatUgandanNumber(phone string) string {
	// Remove any existing spaces or dashes
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")

	// Remove leading zero if present
	if strings.HasPrefix(cleaned, "0") {
		cleaned = cleaned[1:]
	}

	// Add Uganda country code
	return "+256" + cleaned
}
func (s service) QueryLegalApplication(ctx context.Context, req QueryApplicationRequest) (string, pkgError.Error) {
	return s.QueryApplication(ctx, req, "LEGAL")
}
func (s service) QueryTechnicalApplication(ctx context.Context, req QueryApplicationRequest) (string, pkgError.Error) {
	return s.QueryApplication(ctx, req, "TECHNICAL")
}

func (s service) QueryDirectorApplication(ctx context.Context, req QueryApplicationRequest) (string, pkgError.Error) {
	return s.QueryApplication(ctx, req, "DIRECTOR")
}

func (s service) RespondQuery(ctx context.Context, req QueryApplicationRequest) (string, pkgError.Error) {
	return s.QueryApplication(ctx, req, "USER")
}
func (s service) QueryApplication(ctx context.Context, req QueryApplicationRequest, userType string) (string, pkgError.Error) {
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	applicationID := utils.StringToUUID(req.ApplicationID)
	registration, err := s.db.GetRegistrationByApplicationID(ctx, applicationID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("invalid application id"), req.ApplicationID)
		}
		return "", pkgError.SQLError[any](fmt.Errorf("failed to fetch application: %w", err), req)
	}

	// Validate status before querying
	if registration.ApplicationStatus == utils.ApplicationStatusDraft ||
		registration.ApplicationStatus == utils.ApplicationStatusAwaitingPayment || registration.ApplicationStatus == utils.ApplicationStatusQueried {
		return "", pkgError.ValidationError[any](
			fmt.Errorf("application with status '%s' can't be queried", registration.ApplicationStatus),
			registration.TrackingNumber,
		)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), req)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			fmt.Println("Recovered in QueryApplication:", r)
			panic(r)
		} else if err != nil {
			fmt.Println("Rolling back transaction:", err)
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)
	newStatus := utils.ApplicationStatusQueried

	data, err := json.Marshal(req.Data)

	// 1. Create application status record
	if _, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: applicationID,
		Status:        newStatus,
		Type:          userType,
		UserID:        user.UID,
		Data:          utils.ByteArrayToJsonB(data),
		Description:   sql.NullString{String: req.Comment, Valid: len(req.Comment) > 0},
	}); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to create application status: %w", err), req)
	}

	// 2. Update main application status
	if _, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     applicationID,
		Status: strings.ToUpper(newStatus),
	}); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to update application status: %w", err), req)
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateApplicationQueried,
		Recipients: []external.Recipient{{
			Email: registration.Email,
			Phone: formatUgandanNumber(registration.Phone),
		}},
		Data: map[string]any{
			"trackingNo": registration.TrackingNumber,
		},
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, "Failed to send notification")
	}

	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to commit transaction: %w", err), req)
	}

	return registration.TrackingNumber, nil
}

func (s service) DirectorApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not autenticated"), nil)
	} /*else if !user.HasRealm(auth.REALM_ADMIN) {
		return "", pkgError.InternalError[any](fmt.Errorf("you're not authorized for this action"), nil)
	}*/

	// Get registration first and check for errors
	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("application not found"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](err, request)
	}

	// Validate application status
	if registration.ApplicationStatus != utils.ApplicationStatusAwaitingDirectorReview {
		return "", pkgError.ValidationError[any](errors.New("application status must be awaiting director review"), request.TrackingNumber)
	}

	request.Status = utils.ApplicationStatusApproved

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a named return variable for proper error handling in defer
	var resultErr pkgError.Error
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			fmt.Println("Recovered in f", r)
			panic(r)
		} else if resultErr != nil {
			fmt.Println("Rolling back transaction:", resultErr)
			_ = tx.Rollback(ctx)
		}
	}()

	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	qtx := s.db.WithTx(tx)

	// Create director task
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: registration.ApplicationID,
		Type:          "DIRECTOR",
		Data:          data,
		Status:        request.Status,
		UserID:        utils.StringToUUID(request.UserID),
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	// Update application status
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     registration.ApplicationID,
		Status: utils.ApplicationStatusApproved,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](errors.New("unable to update application status"), request)
		return "", resultErr
	}

	today := time.Now()
	expiry := today.AddDate(1, 0, 0)

	// Get applicant details
	var Name, RegistrationNumber string
	newUserArgs := auth.RegisterUserRequest{
		AccountID: BUSINESS_ACCOUNT_ID, Username: registration.Email, Phone: formatUgandanNumber(registration.Phone),
	}
	if registration.Type == db.RegistrationTypeINDIVIDUAL {
		if individual, err := qtx.FindIndividualByRegistrationId(ctx, registration.ID); err == nil {
			newUserArgs.Profile = &auth.ProfileRequest{FirstName: individual.FirstName, LastName: individual.LastName}
			RegistrationNumber = individual.IDNumber
			Name = fmt.Sprintf("%s %s", individual.FirstName, individual.LastName)
		} else {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", pkgError.ValidationError[any](errors.New("Individual details not found "), request.TrackingNumber)
			}
			resultErr = pkgError.SQLError[any](err, nil)
			return "", resultErr
		}

	} else {
		if entity, err := qtx.FindEntityBasicDetailByRegistrationId(ctx, registration.ID); err == nil {
			Name = entity.OrganisationName
			RegistrationNumber = entity.RegistrationNumber
			newUserArgs.Profile = &auth.ProfileRequest{FirstName: entity.OrganisationName, LastName: entity.RegistrationNumber}
		} else {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", pkgError.ValidationError[any](errors.New("Entity details not found! "), request.TrackingNumber)
			}
			resultErr = pkgError.SQLError[any](err, nil)
			return "", resultErr
		}

	}
	registeredUser, err := auth.Http(nil).RegisterUser(ctx, newUserArgs)

	// Create registry entry
	registry, err := qtx.CreateRegistry(ctx, db.CreateRegistryParams{
		ApplicationID:      registration.ApplicationID,
		UserID:             utils.NullUUID(registeredUser.ID),
		RegistrationNumber: RegistrationNumber,
		Type:               registration.Type,
		Status:             db.RegistryStatusREGISTERED,
		Name:               Name,
		Email:              registration.Email,
		Phone:              formatUgandanNumber(registration.Phone),
		ClassificationID:   registration.ClassificationID,
		PrimaryRegulatorID: registration.PrimaryRegulatorID,
		IsBanking:          registration.IsBanking,
		VillageID:          registration.VillageID,
		StreetAddress:      registration.StreetAddress,
		Category:           registration.Category,
		NatureOfBusinessID: registration.NatureOfBusinessID,
		CommencementDate:   today,
		DateOfEffect:       today,
	})
	if err != nil {
		fmt.Println("Error creating registry entity:", err)
		resultErr = pkgError.SQLError[any](errors.New("unable to create registry entry"), request)
		return "", resultErr
	}

	// Determine registration type for certificate
	registrationType := "Data Collector / Data Processor / Data Controller"
	if registration.Type == db.RegistrationTypeINDIVIDUAL {
		registrationType = "Individual Data Controller"
	}

	// Create license record
	license, err := qtx.CreateLicense(ctx, db.CreateLicenseParams{
		ApplicationID: registration.ApplicationID,
		UserID:        utils.NullUUID(registeredUser.ID),
		RegistryID:    registry.ID,
		IssueDate:     today,
		ExpiryDate:    expiry,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](errors.New("unable to create license record"), request)
		return "", resultErr
	}

	// Generate certificate with dynamic data
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "CERTIFICATE_OF_REGISTRATION", license.LicenseNumber.String, map[string]interface{}{
		"data": map[string]interface{}{
			"img":         "https://govnet-labs-nitau-pdpo.s3.waw.io.cloud.ovh.net/Ivory_Signature.png",
			"actName":     "Data Protection and Privacy Act, 2019",
			"companyName": Name,
			"issueDate": map[string]interface{}{
				"day":     fmt.Sprintf("%d", today.Day()),
				"month":   today.Month().String(),
				"ordinal": getDayOrdinal(today.Day()),
				"year":    fmt.Sprintf("%d", today.Year()),
			},
			"registrationNumber": license.LicenseNumber.String,
			"registrationType":   registrationType,
			"signatoryTitle":     "National Personal Data Protection Director",
			"validityPeriod":     "twelve months",
		},
		"description": fmt.Sprintf("Data Protection and Privacy Act Certificate for %s", Name),
		"folderName":  fmt.Sprintf("PDPO-%s-%d", today.Month().String(), today.Year()),
		"formNo":      "4",
		"meta": map[string]interface{}{
			"certificateType": "Data Protection Registration",
			"year":            fmt.Sprintf("%d", today.Year()),
		},
		"regulationNo": "19(2)",
		"trackingNo":   request.TrackingNumber,
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	newFileName := fmt.Sprintf("signed_%s", fileName)
	fileName, err = s.docfyService.SignDocument(ctx, external.SignDocumentRequest{
		FileKey:      fileName,
		FileName:     newFileName,
		ResponseType: "json",
		PropertyItems: []external.PropertyItem{
			{
				Type:        "qr",
				PropertyKey: fmt.Sprintf("https://docfy.pdpo.labs.govnet.ug/api/storage/preview/%s", newFileName),
				Position:    "TopRight",
				Size:        5},
		}})
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	_, err = qtx.UpdateLicenseFileName(ctx, db.UpdateLicenseFileNameParams{
		Filename: utils.StringToNullString(newFileName),
		ID:       license.ID,
	})
	if err != nil {
		return "", nil
	}

	if newUserArgs.Profile == nil {
		return "", pkgError.SQLError[any](errors.New("Profile data not set! "), request)
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateLicenseApproved,
		Recipients: []external.Recipient{{
			Name:  Name,
			Email: registration.Email,
			Phone: formatUgandanNumber(registration.Phone),
		}},
		Data: map[string]any{
			"name": Name,
		},
		Attachments: []string{fmt.Sprintf("govnet-labs-nitau-pdpo/%s", fileName)},
	})
	if err != nil {
		resultErr = pkgError.SQLError[any](err, request)
		return "", resultErr
	}

	err = tx.Commit(ctx)
	if err != nil {
		fmt.Println("Error registering user:" + err.Error())
		// roll back user
		if er2 := tx.Rollback(ctx); er2 != nil {
			return "", pkgError.SQLError[any](errors.Wrap(err, er2.Error()), request)
		}
	} else if err = tx.Commit(ctx); err != nil {
		resultErr = pkgError.SQLError[any](errors.New("unable to commit transaction"), request)
		return "", resultErr
	}

	return request.TrackingNumber, nil
}

func (s service) GetQueryResponse(ctx context.Context, request httpRequests.PagedRequest) ([]QueryResponse, pkgError.Error) {
	data, err := s.db.ListApplicationStatusByIDAndStatus(ctx, db.ListApplicationStatusByIDAndStatusParams{
		utils.StringToUUID(request.Query.(string)), utils.ApplicationStatusQueried,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]QueryResponse, 0), nil
		}

		return nil, pkgError.SQLError[any](err, nil)
	}

	response := make([]QueryResponse, 0)
	for _, d := range data {
		var data QueryData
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
			Data:          data,
			CreatedAt:     d.CreatedAt.Format(time.DateOnly),
		})
	}

	return response, nil
}

func (s service) GetLatestQueryResponse(ctx context.Context, request httpRequests.PagedRequest) (QueryResponse, pkgError.Error) {
	d, err := s.db.GetLastEntryByApplicationId(ctx, utils.StringToUUID(request.Query.(string)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return QueryResponse{}, nil
		}

		return QueryResponse{}, pkgError.SQLError[any](err, nil)
	}
	var data QueryData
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
		Data:          data,
		CreatedAt:     d.CreatedAt.Format(time.DateOnly),
	}, nil
}

// Helper function to get day ordinal
func getDayOrdinal(day int) string {
	switch day {
	case 1, 21, 31:
		return "st"
	case 2, 22:
		return "nd"
	case 3, 23:
		return "rd"
	default:
		return "th"
	}
}
