package registration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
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
	SaveDpoDetails(ctx context.Context, request DpoDetailsRequest) (string, pkgError.Error)
	SaveDataCategories(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error)
	SaveChildrenDataCollection(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error)
	SaveDataCollectionPurpose(ctx context.Context, request DataCollectionPurposeRequest) (string, pkgError.Error)
	SaveDataDisclosure(ctx context.Context, request DataDisclosureTransferRequest) (string, pkgError.Error)
	SaveSecurityMeasures(ctx context.Context, request SecurityMeasuresRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request AttachmentUploadRequest) (string, pkgError.Error)
	SubmitApplication(ctx context.Context, request SubmitApplicationRequest) (string, pkgError.Error)
	ApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error)

	RespondQuery(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error)

	// New get methods - only tracking number as parameter
	GetRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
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
	GetPreview(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	GetForm3(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	SaveDeclaration(ctx context.Context, req DeclarationRequest) (string, pkgError.Error)
	GetDeclaration(ctx context.Context, request httpRequests.PagedRequest) (DeclarationResponse, pkgError.Error)
}

func NewRegistrationServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient) RegistrationServiceImpl {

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
		Username: registration.Email,
		Phone:    registration.Phone,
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

	return DataCollectionPurposeResponse{
		TrackingNumber:         registration.TrackingNumber,
		Purpose:                purpose.Purpose,
		LawForDataCollectionId: purpose.LawForDataCollectionID,
		LawForDataCollection:   purpose.LawName,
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

		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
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

	var applicationID uuid.UUID
	var trackingNumber string
	if request.TrackingNumber == "" {
		application, err := s.createApplication(ctx, utils.ApplicationTypeRegistration, "RG")
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		applicationID = application.ID
		trackingNumber = application.TrackingNumber
	} else {
		application, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		applicationID = application.ID
		trackingNumber = application.TrackingNumber
	}

	registration, err := s.db.UpsertRegistration(ctx, db.UpsertRegistrationParams{
		ApplicationID:      applicationID,
		Email:              request.Email,
		Phone:              request.Phone,
		ClassificationID:   classificationId,
		NatureOfBusinessID: natureOfBusinessId,
		VillageID:          villageId_,
		IsBanking:          request.IsBanking,
		StreetAddress:      request.StreetAddress,
		Category:           utils.StringSliceToJsonB(request.Category),
		Type:               db.RegistrationTypeINDIVIDUAL,
		PrimaryRegulatorID: uuid.NullUUID{UUID: primaryRegulatorId, Valid: len(request.PrimaryRegulatorId) > 6},
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	//FIXME: We could not pass here because we couldn't create another entity details for renewal
	//byRegNumber, err := s.db.FindIndividualByIdNumber(ctx, request.IdNumber)
	//if err != nil {
	//	if !errors.Is(err, pgx.ErrNoRows) {
	//		return "", pkgError.SQLError[any](err, request)
	//	}
	//}
	//
	//if byRegNumber.ID != uuid.Nil && registration.ID != byRegNumber.RegistrationID {
	//	return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Identity number %s already submitted", request.IdNumber)), request)
	//}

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

	return trackingNumber, nil
}

func (s service) GetUserRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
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

	count, err := s.db.ListRegistrationsCount(ctx, db.ListRegistrationsCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasType:   request.Type != "",
		Type:      request.Type,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: true,
		UserID:    utils.NullUUID(user.ID()),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRegistrations(ctx, db.ListRegistrationsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasType:   request.Type != "",
		Type:      request.Type,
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

	res := make([]RegistrationResponse, 0)

	for _, item := range data {
		categories, err := utils.JSONBToStringSlice(item.Category)
		if err != nil {
			return pagination, pkgError.ValidationError[any](err, nil)
		}
		res = append(res, RegistrationResponse{
			ID:                 item.ID,
			Email:              item.Email,
			Name:               item.Name.(string),
			Phone:              item.Phone,
			Category:           categories,
			Type:               item.ApplicationType,
			Status:             item.ApplicationStatus,
			StreetAddress:      item.StreetAddress,
			ClassificationId:   item.ClassificationID,
			NatureOfBusinessId: item.NatureOfBusinessID,
			PrimaryRegulatorId: item.PrimaryRegulatorID.UUID,
			VillageId:          item.VillageID,
			IsBanking:          item.IsBanking,
			TrackingNumber:     item.TrackingNumber,
			ApplicationId:      item.ApplicationID,
			CreatedAt:          item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:          item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetDeclaration(ctx context.Context, request httpRequests.PagedRequest) (DeclarationResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DeclarationResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	declarant, err := s.db.FindRegistrationDeclarationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DeclarationResponse{}, pkgError.ValidationError[any](errors.New("Individual details not submitted for this tracking number!"), trackingNumber)
		}
		return DeclarationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	return DeclarationResponse{
		ID:                    declarant.ID,
		DeclarantName:         declarant.DeclarantName,
		PersonSubmittingName:  declarant.PersonSubmittingName,
		PersonSubmittingTitle: declarant.PersonSubmittingTitle,
		DateSubmitted:         declarant.DateSubmitted.Format(time.DateOnly),
	}, nil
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
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasType:   request.Type != "",
		Type:      request.Type,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: request.UserId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(request.UserId)),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRegistrations(ctx, db.ListRegistrationsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasType:   request.Type != "",
		Type:      request.Type,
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

	res := make([]RegistrationResponse, 0)

	for _, item := range data {
		categories, err := utils.JSONBToStringSlice(item.Category)
		if err != nil {
			return pagination, pkgError.ValidationError[any](err, nil)
		}
		res = append(res, RegistrationResponse{
			ID:                 item.ID,
			Email:              item.Email,
			Name:               item.Name.(string),
			Phone:              item.Phone,
			Category:           categories,
			Type:               item.ApplicationType,
			Status:             item.ApplicationStatus,
			StreetAddress:      item.StreetAddress,
			ClassificationId:   item.ClassificationID,
			NatureOfBusinessId: item.NatureOfBusinessID,
			PrimaryRegulatorId: item.PrimaryRegulatorID.UUID,
			VillageId:          item.VillageID,
			IsBanking:          item.IsBanking,
			TrackingNumber:     item.TrackingNumber,
			ApplicationId:      item.ApplicationID,
			CreatedAt:          item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:          item.ApplicationUpdatedAt.Format(time.DateTime),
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

	var applicationID uuid.UUID
	var trackingNumber string
	if request.TrackingNumber == "" {
		application, err := s.createApplication(ctx, utils.ApplicationTypeRegistration, "RG")
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		applicationID = application.ID
		trackingNumber = application.TrackingNumber
	} else {
		application, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)

		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		applicationID = application.ID
		trackingNumber = application.TrackingNumber
	}

	registration, err := s.db.UpsertRegistration(ctx, db.UpsertRegistrationParams{
		ApplicationID:      applicationID,
		Email:              request.Email,
		Phone:              request.Phone,
		ClassificationID:   classificationId,
		NatureOfBusinessID: natureOfBusinessId,
		VillageID:          villageId_,
		IsBanking:          request.IsBanking,
		StreetAddress:      request.StreetAddress,
		Category:           utils.StringSliceToJsonB(request.Category),
		Type:               db.RegistrationTypeENTITY,
		PrimaryRegulatorID: uuid.NullUUID{UUID: primaryRegulatorId, Valid: len(request.PrimaryRegulatorId) > 6},
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	//FIXME: We could not pass here because we couldn't create another entity details for renewal

	//byRegNumber, err := s.db.FindEntityBasicDetailByRegistrationNumber(ctx, request.RegistrationNumber)
	//if err != nil {
	//	if !errors.Is(err, pgx.ErrNoRows) {
	//		return "", pkgError.SQLError[any](err, request)
	//	}
	//}
	//
	//if byRegNumber.ID != uuid.Nil && registration.ID != byRegNumber.RegistrationID {
	//	return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Registration number %s already submitted", request.RegistrationNumber)), request)
	//}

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

	return trackingNumber, nil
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

	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetRegistrationByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if registration.ApplicationStatus != utils.ApplicationStatusDraft && registration.ApplicationStatus != utils.ApplicationStatusQueried {
		return db.GetRegistrationByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the registration status is: %s", registration.ApplicationStatus)), nil)
	}

	return registration, nil
}

func (s service) validateDataOption(ctx context.Context, categories SingleDataCategoryRequest) (db.DataCollection, error) {
	item, err := s.db.GetDataCollectionByID(ctx, utils.StringToUUID(categories.ItemId))
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return db.DataCollection{}, pkgError.ValidationError[any](errors.New("Invalid item ID "), err)
		}

		return db.DataCollection{}, pkgError.SQLError[any](err, nil)
	}

	check, missingItems := checkIfElementsExists(categories.Options, item.Options)
	if !check {
		return db.DataCollection{}, errors.New(fmt.Sprintf("Invalid item(s) '%s' selected for %s", missingItems, item.Name))
	}

	return item, nil
}

func (s service) SaveDeclaration(ctx context.Context, request DeclarationRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = s.db.UpsertRegistrationDeclaration(ctx, db.UpsertRegistrationDeclarationParams{
		RegistrationID:        reg.ID,
		DeclarantName:         request.DeclarantName,
		PersonSubmittingName:  request.PersonSubmittingName,
		PersonSubmittingTitle: request.PersonSubmittingTitle,
		DateSubmitted:         utils.StringToTime(request.DateSubmitted),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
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
		countryID, err := s.processVillageId(ctx, utils.StringToUUID(disclosureCountry.CountryID))
		if err != nil {
			return "", pkgError.ValidationError[any](errors.New("Unable to handle selected village "), request)
		}

		_, err = qtx.CreateDataDisclosureCountryPurposeDescription(ctx, db.CreateDataDisclosureCountryPurposeDescriptionParams{
			RegistrationID: application.ID,
			CountryID:      countryID,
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
	registrationByTrackingNumberRow, err := s.canUpdate(ctx, request.TrackingNumber)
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
			ApplicationID: registrationByTrackingNumberRow.ApplicationID,
			Key:           att.Key,
			FileName:      att.FileName,
			MimeType:      filepath.Ext(att.FileName),
			Section:       utils.StringToNullString(""),
		})
		if err != nil {

			return "", pkgError.ValidationError[any](err, request)
		}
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

	categories, err := utils.JSONBToStringSlice(item.Category)

	res := RegistrationResponse{
		ID:                 item.ID,
		ApplicationId:      item.ApplicationID,
		Name:               item.Name.(string),
		TrackingNumber:     item.TrackingNumber,
		Status:             item.ApplicationStatus,
		Email:              item.Email,
		Phone:              item.Phone,
		ClassificationId:   item.ClassificationID,
		Classification:     item.Classification,
		PrimaryRegulatorId: item.PrimaryRegulatorID.UUID,
		PrimaryRegulator:   item.PrimaryRegulatorName,
		IsBanking:          item.IsBanking,
		VillageId:          item.VillageID,
		Village:            item.Village,
		StreetAddress:      item.StreetAddress,
		Category:           categories,
		NatureOfBusinessId: item.NatureOfBusinessID,
		NatureOfBusiness:   item.NatureOfBusiness,
		Type:               string(item.Type),
		CreatedAt:          item.ApplicationCreatedAt.Format(time.DateTime),
		UpdatedAt:          item.ApplicationUpdatedAt.Format(time.DateTime),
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
	for _, disclosureBody := range dbBodies {
		bodies = append(bodies, DisclosureBodyAndPurposeResponse{
			ID:          disclosureBody.ID,
			BodyID:      disclosureBody.DisclosureBodyID,
			BodyName:    disclosureBody.DisclosureBodyName,
			PurposeID:   disclosureBody.DisclosurePurposeID,
			PurposeName: disclosureBody.DisclosurePurposeName,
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

	dbAttachments, err := s.db.GetAttachmentsByApplicationId(ctx, registration.ApplicationID)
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
			ItemId:   category.DataCollectionID.String(),
			ItemName: category.Name,
			Options:  options,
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

	dbChildrenData, err := s.db.GetRegistrationChildrenDataByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DataCategoryResponse{}, pkgError.ValidationError[any](errors.New("Children data not submitted for this tracking number!"), trackingNumber)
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
			ItemId:   childData.DataCollectionID.String(),
			ItemName: childData.Name,
			Options:  options,
		})
	}

	return DataCategoryResponse{
		TrackingNumber: trackingNumber,
		DataCategories: childrenData,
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
		TrackingNumber:    trackingNumber,
		Email:             dpoDetails.Email,
		Phone:             dpoDetails.Phone,
		Type:              dpoDetails.Type,
		FirstName:         dpoDetails.FirstName,
		LastName:          dpoDetails.LastName,
		YearsOfExperience: int(dpoDetails.YearsOfExperience.Int32),
		OtherTitles:       otherTitles,
		VillageID:         dpoDetails.VillageID,
		TitleID:           dpoDetails.TitleID,
		TitleName:         dpoDetails.TitleName,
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

	dbSecurityMeasures, err := s.db.GetRegistrationSecurityMeasuresByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SecurityMeasuresResponse{}, pkgError.ValidationError[any](errors.New("Security measures not submitted for this tracking number!"), trackingNumber)
		}
		return SecurityMeasuresResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	securityMeasures := make([]SingleDataCategoryResponse, 0)
	for _, measure := range dbSecurityMeasures {
		options, err := utils.JSONBToStringSlice(measure.Options)
		if err != nil {
			return SecurityMeasuresResponse{}, pkgError.SQLError[any](errors.New("Error parsing security measure options"), request)
		}
		if err != nil {
			continue // Skip if we can't determine the scope
		}
		securityMeasures = append(securityMeasures, SingleDataCategoryResponse{
			ItemId:   measure.DataCollectionID.String(),
			ItemName: measure.Name,
			Options:  options,
		})

	}
	return SecurityMeasuresResponse{
		TrackingNumber:   trackingNumber,
		SecurityMeasures: securityMeasures,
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

func (s service) ApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error) {
	//registrationByTrackingNumber, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
	//
	//_, err = s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
	//	ApplicationID: registrationByTrackingNumber.ApplicationID,
	//	UserType:      request.UserType,
	//	Status:        utils.ApplicationStatusApproved,
	//})
	//
	//newApplicationStatus := utils.ApplicationStatusAwaitingLegalReview
	//checkLegal, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
	//	ApplicationID: registrationByTrackingNumber.ApplicationID,
	//	UserType:      request.UserType,
	//	Status:        utils.ApplicationStatusApproved,
	//})
	//
	//if checkLegal {
	//	newApplicationStatus = utils.ApplicationStatusAwaitingDirectorReview
	//}
	//

	//
	//var data pgtype.JSONB
	//err = data.Set(nil)
	//if err != nil {
	//	return "", pkgError.ValidationError[any](err, request)
	//}
	//
	//_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
	//	ApplicationID: registrationByTrackingNumber.ApplicationID,
	//	Status:        strings.ToUpper(request.Status),
	//	Type:          "TECHNICAL",
	//	Data:          data,
	//	UserID:        utils.StringToUUID(request.UserID),
	//	Description:   sql.NullString{String: request.Description, Valid: len(request.Description) > 0},
	//})
	//if err != nil {
	//	return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
	//}

	//_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
	//	ID:     registrationByTrackingNumber.ApplicationID,
	//	Status: strings.ToUpper(newApplicationStatus),
	//})
	//if err != nil {
	//	return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
	//}
	//
	//err = tx.Commit(ctx)
	//if err != nil {
	//	return "", pkgError.SQLError[any](err, request)
	//}

	return "", nil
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
			Phone: utils.FormatUgandanNumber(registration.Phone),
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

	dataCategoryResponse := make(map[string][]string)
	dataCategories, err := s.GetDataCategories(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for _, sm := range dataCategories.DataCategories {
		dataCategoryResponse[sm.ItemName] = append(dataCategoryResponse[sm.ItemName], sm.Options...)
	}

	childrenDataResponse := make(map[string][]string)
	collectsChildrenData := "No"
	childrenData, err := s.GetChildrenData(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for _, sm := range childrenData.DataCategories {
		childrenDataResponse[sm.ItemName] = append(childrenDataResponse[sm.ItemName], sm.Options...)
	}
	if len(childrenDataResponse) > 0 {
		collectsChildrenData = "Yes"
	}

	securityMeasuresResponse := make(map[string][]string)

	securityMeasures, err := s.GetSecurityMeasures(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	for _, sm := range securityMeasures.SecurityMeasures {
		securityMeasuresResponse[sm.ItemName] = append(securityMeasuresResponse[sm.ItemName], sm.Options...)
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
		countries = append(countries, map[string]string{"CountryName": cty.CountryID.String(), "PurposeName": cty.Purpose})
	}

	dataCollectionPurpose, err := s.GetDataCollectionPurpose(ctx, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	body := map[string]interface{}{
		"Organization": map[string]interface{}{
			"IsMobileMoneyAgent": registration.IsBanking,
			"EntityType":         "Private Company Limited by Shares",
			"Classification":     registration.Classification,
			"NatureOfBusiness":   registration.NatureOfBusiness,
			"Category":           registration.Category,
			"RegistrationNumber": registration.TrackingNumber,
			"Name":               registration.Name,
			"Email":              registration.Email,
			"Phone":              registration.Phone,
		},
		"Business": map[string]interface{}{
			"MainSector":             "Information and Communication",
			"SubSector":              "Software Development",
			"Activity":               "AI-powered data analytics for public sector",
			"CountryOfIncorporation": "Uganda",
			"Nature":                 registration.NatureOfBusiness,
			"PrimaryRegulator":       registration.PrimaryRegulatorName,
		},
		"Address": map[string]interface{}{
			"Country":   "Uganda",
			"District":  "Kampala",
			"County":    "Central",
			"SubCounty": "Kampala Central",
			"Parish":    "Kampala Parish",
			"Village":   "Nakasero",
			"Street":    "Plot 123, Lumumba Avenue",
		},
		"DPO": map[string]interface{}{
			"FirstName": dpo.FirstName,
			"LastName":  dpo.LastName,
			"Email":     dpo.Email,
			"Phone":     dpo.Phone,
			"Address": map[string]interface{}{
				"Country":   "Uganda",
				"District":  "Kampala",
				"County":    "Central",
				"SubCounty": "Kampala Central",
				"Parish":    "Kampala Parish",
				"Village":   "Nakasero",
			},
			"ProfessionalTitle": dpo.TitleName,
			"OtherTitles":       strings.Join(dpo.OtherTitles, " / "),
			"DPOType":           dpo.Type,
			"Qualifications":    strings.Join(dpo.Qualifications, " , "),
			"YearsOfExperience": dpo.YearsOfExperience,
			"Certifications":    strings.Join(dpo.Certifications, " , "),
			"Memberships":       strings.Join(dpo.Memberships, " , "),
		},
		"DataCollection": dataCategoryResponse,
		"ChildrenData": map[string]interface{}{
			"CollectsChildrenData": collectsChildrenData,
			"ChildrenData":         childrenDataResponse,
		},
		"Purpose": map[string]interface{}{
			"Purpose":         dataCollectionPurpose.Purpose,
			"Law":             dataCollectionPurpose.LawForDataCollection,
			"RetentionPeriod": dataCollectionPurpose.RetentionPeriod,
			"AnnualGrowth":    dataCollectionPurpose.PercentageAnnualGrowth,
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
	fmt.Println(body)

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "REGISTRATION_FORM", request.TrackingNumber, map[string]interface{}{
		"Organization": map[string]interface{}{
			"IsMobileMoneyAgent": registration.IsBanking,
			"EntityType":         "Private Company Limited by Shares",
			"Classification":     registration.Classification,
			"NatureOfBusiness":   registration.NatureOfBusiness,
			"Category":           registration.Category,
			"RegistrationNumber": registration.TrackingNumber,
			"Name":               registration.Name,
			"Email":              registration.Email,
			"Phone":              registration.Phone,
		},
		"Business": map[string]interface{}{
			"MainSector":             "Information and Communication",
			"SubSector":              "Software Development",
			"Activity":               "AI-powered data analytics for public sector",
			"CountryOfIncorporation": "Uganda",
			"Nature":                 registration.NatureOfBusiness,
			"PrimaryRegulator":       registration.PrimaryRegulatorName,
		},
		"Address": map[string]interface{}{
			"Country":   "Uganda",
			"District":  "Kampala",
			"County":    "Central",
			"SubCounty": "Kampala Central",
			"Parish":    "Kampala Parish",
			"Village":   "Nakasero",
			"Street":    "Plot 123, Lumumba Avenue",
		},
		"DPO": map[string]interface{}{
			"FirstName": dpo.FirstName,
			"LastName":  dpo.LastName,
			"Email":     dpo.Email,
			"Phone":     dpo.Phone,
			"Address": map[string]interface{}{
				"Country":   "Uganda",
				"District":  "Kampala",
				"County":    "Central",
				"SubCounty": "Kampala Central",
				"Parish":    "Kampala Parish",
				"Village":   "Nakasero",
			},
			"ProfessionalTitle": dpo.TitleName,
			"OtherTitles":       strings.Join(dpo.OtherTitles, " / "),
			"DPOType":           dpo.Type,
			"Qualifications":    strings.Join(dpo.Qualifications, " , "),
			"YearsOfExperience": dpo.YearsOfExperience,
			"Certifications":    strings.Join(dpo.Certifications, " , "),
			"Memberships":       strings.Join(dpo.Memberships, " , "),
		},
		"DataCollection": dataCategoryResponse,
		"ChildrenData": map[string]interface{}{
			"CollectsChildrenData": collectsChildrenData,
			"ChildrenData":         childrenDataResponse,
		},
		"Purpose": map[string]interface{}{
			"Purpose":         dataCollectionPurpose.Purpose,
			"Law":             dataCollectionPurpose.LawForDataCollection,
			"RetentionPeriod": dataCollectionPurpose.RetentionPeriod,
			"AnnualGrowth":    dataCollectionPurpose.PercentageAnnualGrowth,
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
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return fileName, nil
}

func (s service) GetForm3(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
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

	today := time.Now()

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "FORM_3", request.TrackingNumber, map[string]interface{}{
		"data": map[string]string{
			"applicantAddress": registration.StreetAddress,
			"applicantName":    registration.Name.(string),
			"day":              fmt.Sprintf("%d%s", today.Day(), getDayOrdinal(today.Day())),
			"month":            today.Month().String(),
			"year":             fmt.Sprintf("%d", today.Year()),
		},
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return fileName, nil
}

//func (s service) DirectorApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error) {
//	var user = auth.User{}
//	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
//		return "", pkgError.InternalError[any](fmt.Errorf("user not autenticated"), nil)
//	} /*else if !user.HasRealm(auth.REALM_ADMIN) {
//		return "", pkgError.InternalError[any](fmt.Errorf("you're not authorized for this action"), nil)
//	}*/
//
//	signature, err := s.db.FindActiveSignaturesByUserId(ctx, user.ID())
//	if err != nil {
//		if errors.Is(err, pgx.ErrNoRows) {
//			return "", pkgError.ValidationError[any](fmt.Errorf("No signature configured for you! "), nil)
//		}
//
//		return "", pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil)
//	}
//
//	// Get registration first and check for errors
//	registration, err := s.db.GetRegistrationByTrackingNumber(ctx, request.TrackingNumber)
//	if err != nil {
//		if errors.Is(err, pgx.ErrNoRows) {
//			return "", pkgError.ValidationError[any](errors.New("application not found"), request.TrackingNumber)
//		}
//		return "", pkgError.SQLError[any](err, request)
//	}
//
//	// Validate application status
//	if registration.ApplicationStatus != utils.ApplicationStatusAwaitingDirectorReview {
//		return "", pkgError.ValidationError[any](errors.New("application status must be awaiting director review"), request.TrackingNumber)
//	}
//
//	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
//	}
//
//	// Use a named return variable for proper error handling in defer
//	var resultErr pkgError.Error
//	defer func() {
//		if r := recover(); r != nil {
//			_ = tx.Rollback(ctx)
//			fmt.Println("Recovered in f", r)
//			panic(r)
//		} else if resultErr != nil {
//			fmt.Println("Rolling back transaction:", resultErr)
//			_ = tx.Rollback(ctx)
//		}
//	}()
//
//	var data pgtype.JSONB
//	err = data.Set(nil)
//	if err != nil {
//		return "", pkgError.ValidationError[any](err, request)
//	}
//
//	qtx := s.db.WithTx(tx)
//
//	// Create director task
//	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
//		ApplicationID: registration.ApplicationID,
//		Type:          "DIRECTOR",
//		Data:          data,
//		Status:        request.Status,
//		UserID:        utils.StringToUUID(request.UserID),
//	})
//	if err != nil {
//		resultErr = pkgError.SQLError[any](err, request)
//		return "", resultErr
//	}
//
//	// Update application status
//	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
//		ID:     registration.ApplicationID,
//		Status: utils.ApplicationStatusApproved,
//	})
//	if err != nil {
//		resultErr = pkgError.SQLError[any](err, request)
//		return "", resultErr
//	}
//
//	startDate := time.Now()
//
//	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
//	if err != nil {
//		return "", pkgError.SQLError[any](err, request)
//	}
//
//	// Get applicant details
//	var Name, RegistrationNumber string
//
//	if registration.Type == db.RegistrationTypeINDIVIDUAL {
//		if individual, err := qtx.FindIndividualByRegistrationId(ctx, registration.ID); err == nil {
//			RegistrationNumber = individual.IDNumber
//			Name = fmt.Sprintf("%s %s", individual.FirstName, individual.LastName)
//		} else {
//			if errors.Is(err, pgx.ErrNoRows) {
//				return "", pkgError.ValidationError[any](errors.New("Individual details not found "), request.TrackingNumber)
//			}
//			resultErr = pkgError.SQLError[any](err, nil)
//			return "", resultErr
//		}
//
//	} else {
//		if entity, err := qtx.FindEntityBasicDetailByRegistrationId(ctx, registration.ID); err == nil {
//			Name = entity.OrganisationName
//			RegistrationNumber = entity.RegistrationNumber
//
//		} else {
//			if errors.Is(err, pgx.ErrNoRows) {
//				return "", pkgError.ValidationError[any](errors.New("Entity details not found! "), request.TrackingNumber)
//			}
//			resultErr = pkgError.SQLError[any](err, nil)
//			return "", resultErr
//		}
//
//	}
//	var (
//		registryID    uuid.UUID
//		userID        uuid.NullUUID
//		LicenseNumber string
//	)
//
//	if app.Type == utils.ApplicationTypeRegistration {
//		account, err := qtx.GetAccountByApplicationID(ctx, registration.ApplicationID)
//		// Create registry entry
//		registry, err := qtx.CreateRegistry(ctx, db.CreateRegistryParams{
//			ApplicationID:      registration.ApplicationID,
//			UserID:             utils.NullUUID(account.UserID),
//			RegistrationNumber: RegistrationNumber,
//			Type:               registration.Type,
//			Status:             db.RegistryStatusREGISTERED,
//			Name:               Name,
//			Email:              registration.Email,
//			Phone:              utils.FormatUgandanNumber(registration.Phone),
//			ClassificationID:   registration.ClassificationID,
//			PrimaryRegulatorID: registration.PrimaryRegulatorID,
//			IsBanking:          registration.IsBanking,
//			VillageID:          registration.VillageID,
//			StreetAddress:      registration.StreetAddress,
//			Category:           registration.Category,
//			NatureOfBusinessID: registration.NatureOfBusinessID,
//			CommencementDate:   startDate,
//			DateOfEffect:       startDate,
//		})
//		registryID = registry.ID
//		userID = registry.UserID
//		LicenseNumber = registry.PdpoRegistrationNumber
//
//		if err != nil {
//			return "", pkgError.SQLError[any](err, request)
//		}
//
//	} else {
//		registry, err := qtx.UpdateRegistryByRegistrationNumber(ctx, db.UpdateRegistryByRegistrationNumberParams{
//			ApplicationID:      app.ID,
//			RegistrationNumber: RegistrationNumber,
//			Status:             db.RegistryStatusREGISTERED,
//			Name:               Name,
//			Email:              registration.Email,
//			Phone:              utils.FormatUgandanNumber(registration.Phone),
//			ClassificationID:   registration.ClassificationID,
//			PrimaryRegulatorID: registration.PrimaryRegulatorID,
//			IsBanking:          registration.IsBanking,
//			VillageID:          registration.VillageID,
//			StreetAddress:      registration.StreetAddress,
//			Category:           registration.Category,
//			NatureOfBusinessID: registration.NatureOfBusinessID,
//		})
//		registryID = registry.ID
//		userID = registry.UserID
//		LicenseNumber = registry.PdpoRegistrationNumber
//
//		if err != nil {
//			return "", pkgError.SQLError[any](err, request)
//		}
//
//		last, err := qtx.GetLicenseByApplicationID(ctx, registry.ApplicationID)
//		if err != nil {
//			return "", pkgError.SQLError[any](err, request)
//		}
//		startDate = last.ExpiryDate
//	}
//
//	// Create license record
//	license, err := qtx.CreateLicense(ctx, db.CreateLicenseParams{
//		ApplicationID: app.ID,
//		UserID:        userID,
//		LicenseNumber: utils.StringToNullString(LicenseNumber),
//		RegistryID:    registryID,
//		IssueDate:     startDate,
//		ExpiryDate:    startDate.AddDate(1, 0, 0),
//	})
//	if err != nil {
//		resultErr = pkgError.SQLError[any](err, request)
//		return "", resultErr
//	}
//	categories, err := utils.JSONBToStringSlice(registration.Category)
//	if err != nil {
//		resultErr = pkgError.ValidationError[any](err, request)
//		return "", resultErr
//	}
//
//	// Generate certificate with dynamic data
//	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "CERTIFICATE_OF_REGISTRATION", license.LicenseNumber.String, map[string]interface{}{
//		"data": map[string]interface{}{
//			"img":         fmt.Sprintf("%s/storage/preview?fileName=%s", s.config.App.Docfy.BaseUrl, signature.FileName),
//			"actName":     "Data Protection and Privacy Act, 2019",
//			"companyName": Name,
//			"issueDate": map[string]interface{}{
//				"day":     fmt.Sprintf("%d", startDate.Day()),
//				"month":   startDate.Month().String(),
//				"ordinal": getDayOrdinal(startDate.Day()),
//				"year":    fmt.Sprintf("%d", startDate.Year()),
//			},
//			"registrationNumber": LicenseNumber,
//			"registrationType":   strings.Join(categories, " / "),
//			"signatoryTitle":     "National Personal Data Protection Director",
//			"validityPeriod":     "twelve months",
//		},
//		"description": fmt.Sprintf("Data Protection and Privacy Act Certificate for %s", Name),
//		"folderName":  fmt.Sprintf("PDPO-%s-%d", startDate.Month().String(), startDate.Year()),
//		"formNo":      "4",
//		"meta": map[string]interface{}{
//			"certificateType": "Data Protection Registration",
//			"year":            fmt.Sprintf("%d", startDate.Year()),
//		},
//		"regulationNo": "19(2)",
//		"trackingNo":   request.TrackingNumber,
//	})
//	if err != nil {
//		resultErr = pkgError.SQLError[any](err, request)
//		return "", resultErr
//	}
//
//	newFileName := fmt.Sprintf("signed_%s", fileName)
//	fileName, err = s.docfyService.SignDocument(ctx, external.SignDocumentRequest{
//		FileKey:      fileName,
//		FileName:     newFileName,
//		ResponseType: "json",
//		PropertyItems: []external.PropertyItem{
//			{
//				Type:        "qr",
//				PropertyKey: fmt.Sprintf("%s/storage/preview/%s", s.config.App.Docfy.BaseUrl, newFileName),
//				Position:    "TopRight",
//				Size:        5},
//		}})
//	if err != nil {
//		return "", pkgError.SQLError[any](err, request)
//	}
//
//	_, err = qtx.UpdateLicenseFileName(ctx, db.UpdateLicenseFileNameParams{
//		Filename: utils.StringToNullString(newFileName),
//		ID:       license.ID,
//	})
//	if err != nil {
//		return "", pkgError.SQLError[any](err, request)
//	}
//
//	err = s.notificationClient.Send(ctx, external.NotificationPayload{
//		Template: external.TemplateLicenseApproved,
//		Recipients: []external.Recipient{{
//			Name:  Name,
//			Email: registration.Email,
//			Phone: utils.FormatUgandanNumber(registration.Phone),
//		}},
//		Data: map[string]any{
//			"name": Name,
//		},
//		Attachments: []string{fmt.Sprintf("govnet-labs-nitau-pdpo/%s", fileName)},
//	})
//	if err != nil {
//		resultErr = pkgError.SQLError[any](err, request)
//		return "", resultErr
//	}
//
//	err = tx.Commit(ctx)
//	if err != nil {
//		fmt.Println("Error committing transaction:" + err.Error())
//		if er2 := tx.Rollback(ctx); er2 != nil {
//			return "", pkgError.SQLError[any](errors.Wrap(err, er2.Error()), request)
//		}
//		return "", pkgError.SQLError[any](err, request)
//	}
//
//	return request.TrackingNumber, nil
//}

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
