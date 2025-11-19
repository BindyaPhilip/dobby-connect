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
	SaveChildrenDataCollection(ctx context.Context, request ChildrenDataCategoryRequest) (string, pkgError.Error)
	SaveDataCollectionPurpose(ctx context.Context, request DataCollectionPurposeRequest) (string, pkgError.Error)
	SaveDataDisclosure(ctx context.Context, request DataDisclosureTransferRequest) (string, pkgError.Error)
	SaveSecurityMeasures(ctx context.Context, request SecurityMeasuresRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request AttachmentUploadRequest) (string, pkgError.Error)
	SubmitApplication(ctx context.Context, request SubmitApplicationRequest) (string, pkgError.Error)
	ApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error)

	// New get methods - only tracking number as parameter
	GetRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRegistrationResponse(ctx context.Context, request httpRequests.PagedRequest) (RegistrationResponse, pkgError.Error)
	GetDPODetails(ctx context.Context, request httpRequests.PagedRequest) (DpoDetailsResponse, pkgError.Error)
	GetDataCategories(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error)
	GetChildrenData(ctx context.Context, request httpRequests.PagedRequest) (ChildrenDataCategoryResponse, pkgError.Error)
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
	QueryApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error)
	GetFees(ctx context.Context, request httpRequests.PagedRequest) (FeesResponse, pkgError.Error)
	GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) (ChangesMade, pkgError.Error)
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

func (s service) GetFees(ctx context.Context, request httpRequests.PagedRequest) (FeesResponse, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return FeesResponse{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return FeesResponse{}, pkgError.ValidationError[any](err, request)
	}

	// For registration: fixed 100,000 for 1 year
	if reg.ApplicationType == utils.ApplicationTypeRegistration {
		return FeesResponse{
			Amount: 100000,
			Years:  1,
		}, nil
	}

	// For renewal: calculate years since last license expiry
	lastLicense, err := s.db.GetLastLicenseByUserID(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return FeesResponse{}, pkgError.SQLError[any](err, request)
	}

	startDate := lastLicense.ExpiryDate
	today := time.Now()

	// Calculate years since expiry
	years := calculateYearsSinceExpiry(startDate, today)

	// Ensure minimum 1 year
	if years < 1 {
		years = 1
	}

	amount := years * 100000

	return FeesResponse{
		Amount: float64(amount),
		Years:  years,
	}, nil
}

// calculateYearsSinceExpiry calculates full years between expiry date and today
func calculateYearsSinceExpiry(expiryDate, today time.Time) int {
	// If expiry date is in the future, return 1 year minimum
	if expiryDate.After(today) {
		return 1
	}

	years := today.Year() - expiryDate.Year()

	// Adjust if the anniversary month/day hasn't occurred this year yet
	todayMonth := today.Month()
	expiryMonth := expiryDate.Month()

	if todayMonth < expiryMonth || (todayMonth == expiryMonth && today.Day() < expiryDate.Day()) {
		years--
	}

	return years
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

	err = qtx.DeleteRegistrationChildrenDataByRegistrationID(ctx, reg.ID)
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
			RegistrationID:   reg.ID,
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

	dataSources, err := json.Marshal(request.DataSources)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	err = qtx.UpdateRegistrationDataSources(ctx, db.UpdateRegistrationDataSourcesParams{
		ID:               reg.ID,
		DataSources:      utils.ByteArrayToJsonB(dataSources),
		OtherDescription: utils.StringToNullString(request.OtherDescription),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = qtx.DeleteRegistrationDataCollectionsByRegistrationID(ctx, reg.ID)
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
			RegistrationID:   reg.ID,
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
		return "", pkgError.ValidationError[any](errors.New("No tracking number provided"), request)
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
		return "", pkgError.ValidationError[any](errors.New("No tracking number provided"), request)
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

	app, err := s.db.GetApplicationByUserIdStatusAndType(ctx, db.GetApplicationByUserIdStatusAndTypeParams{
		UserID: utils.NullUUID(user.ID()),
		Status: utils.ApplicationStatusDraft,
		Type:   appType,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			app, err = s.db.CreateApplication(ctx, db.CreateApplicationParams{
				Prefix: prefix,
				Type:   appType,
				Status: utils.ApplicationStatusDraft,
				UserID: utils.NullUUID(user.ID()),
			})
			if err != nil {
				return db.Application{}, pkgError.SQLError[any](err, nil)
			}
		}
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

func (s service) validateDataOption(ctx context.Context, categories utils.SingleDataCategoryRequest) (db.DataCollection, error) {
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
		fmt.Println(disclosureBody.BodyID)
		exists, err := qtx.ExistsDataDisclosurePersonBodyById(ctx, utils.StringToUUID(disclosureBody.BodyID))
		if !exists {
			return "", pkgError.ValidationError[any](fmt.Errorf("Body with id %s doesn't exist", disclosureBody.BodyID), request)
		}
		fmt.Println("Check purpose exists")
		fmt.Println(disclosureBody.PurposeID)
		exists, err = qtx.ExistsDataDisclosurePurposeById(ctx, utils.StringToUUID(disclosureBody.PurposeID))
		if !exists {
			return "", pkgError.ValidationError[any](fmt.Errorf("Purpose with id %s doesn't exist", disclosureBody.PurposeID), request)
		}

		dataDisclosure, err := qtx.CreateDataDisclosureBodyAndPurpose(ctx, db.CreateDataDisclosureBodyAndPurposeParams{
			RegistrationID:      reg.ID,
			DisclosureBodyID:    utils.StringToUUID(disclosureBody.BodyID),
			DisclosurePurposeID: utils.StringToUUID(disclosureBody.PurposeID),
		})
		fmt.Println(dataDisclosure)

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save data disclosure body and purpose at position: %d", i)), request)
		}
	}

	err = qtx.DeleteDataDisclosureCountryPurposeDescriptionByRegistrationID(ctx, reg.ID)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	for i, disclosureCountry := range request.Countries {
		s.processVillageId(ctx, utils.StringToUUID(disclosureCountry.CountryID))
		_, err = qtx.CreateDataDisclosureCountryPurposeDescription(ctx, db.CreateDataDisclosureCountryPurposeDescriptionParams{
			RegistrationID: reg.ID,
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
	fmt.Println(dbBodies)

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
	fmt.Println(dbCountries)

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

	dataCategories := make([]utils.SingleDataCategoryResponse, 0)
	for _, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return DataCategoryResponse{}, pkgError.SQLError[any](errors.New("Error parsing data category options"), request)
		}

		dataCategories = append(dataCategories, utils.SingleDataCategoryResponse{
			ItemId:   category.DataCollectionID,
			ItemName: category.Name,
			Options:  options,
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

	dbChildrenData, err := s.db.GetRegistrationChildrenDataByTrackingNumber(ctx, trackingNumber)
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
			ItemId:   childData.DataCollectionID,
			ItemName: childData.Name,
			Options:  options,
		})
	}

	return ChildrenDataCategoryResponse{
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
	dbMemberships, err := s.db.ListDPOMembershipsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO memberships"), request)
	}

	memberships := make([]IdName, 0)
	for _, membership := range dbMemberships {
		memberships = append(memberships, IdName{
			ID:   membership.ProfessionalMembershipID,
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
			ID:   cert.ProfessionalCertificationID,
			Name: cert.CertificationName,
		})
	}

	// Get qualifications
	dbQualifications, err := s.db.ListDPOQualificationsByDPO(ctx, dpoDetails.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return DpoDetailsResponse{}, pkgError.SQLError[any](errors.New("Error fetching DPO qualifications"), request)
	}

	qualifications := make([]IdName, 0)
	for _, qual := range dbQualifications {
		qualifications = append(qualifications, IdName{
			ID:   qual.ProfessionalQualificationID,
			Name: qual.QualificationName,
		})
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
		Memberships:       memberships,
		Certifications:    certifications,
		Qualifications:    qualifications,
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
			ItemId:   measure.DataCollectionID,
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

			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)
	newApplicationStatus := utils.ApplicationStatusSubmitted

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
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Creating application status error: "+err.Error()), request)
	}

	queriedTasks, err := qtx.FindQueriedTasksForApplication(ctx, application.ApplicationID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	for _, queried := range queriedTasks {
		_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
			ApplicationID: application.ApplicationID,
			ApprovalLevel: queried.ApprovalLevel,
			UserType:      string(queried.Type),
		})
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Creating pending actions error: "+err.Error()), request)
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil

}

func (s service) ApproveApplication(ctx context.Context, request ApproveApplicationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not autenticated"), nil)
	}
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}

	// Use a named return value for proper rollback handling
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskID))
	if err != nil {

		return "", pkgError.SQLError[any](errors.New("Find application task queue by id"), request)
	}
	if task.ToUserID.UUID != user.ID() {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task does not belong to user"), nil)
	}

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
	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {

		return "", pkgError.SQLError[any](err, request)
	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusUnderReview,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to update application status to under review"), request)
	}
	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("Failed to update tasks to Approved"), request)
	}
	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusApproved,
		Type:          string(task.Type),
		Data:          data,
		UserID:        task.ToUserID.UUID,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("Unable to update task status "), request)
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

	} else {

		signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", pkgError.ValidationError[any](fmt.Errorf("No signature configured for you! "), nil)
			}

			return "", pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil)
		}

		// Get registration first and check for errors

		registration, err := s.db.GetRegistrationByApplicationID(ctx, task.ApplicationID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", pkgError.ValidationError[any](errors.New("registration not found"), request)
			}
			return "", pkgError.SQLError[any](err, request)
		}

		startDate := time.Now()

		var (
			registryID    uuid.UUID
			userID        uuid.NullUUID
			LicenseNumber string
		)
		name := registration.Name.(string)
		regNo := registration.RegistrationNumber.(string)

		if app.Type == utils.ApplicationTypeRegistration {
			account, err := qtx.GetAccountByApplicationID(ctx, registration.ApplicationID)
			if err != nil {
				return "", pkgError.SQLError[any](err, request) // ADD ERROR HANDLING
			}
			registry, err := qtx.CreateRegistry(ctx, db.CreateRegistryParams{
				ApplicationID:      registration.ApplicationID,
				UserID:             utils.NullUUID(account.UserID),
				RegistrationNumber: regNo,
				Type:               registration.Type,
				Status:             db.RegistryStatusREGISTERED,
				Name:               name,
				Email:              registration.Email,
				Phone:              utils.FormatUgandanNumber(registration.Phone),
				ClassificationID:   registration.ClassificationID,
				PrimaryRegulatorID: registration.PrimaryRegulatorID,
				IsBanking:          registration.IsBanking,
				VillageID:          registration.VillageID,
				StreetAddress:      registration.StreetAddress,
				Category:           registration.Category,
				NatureOfBusinessID: registration.NatureOfBusinessID,
				CommencementDate:   startDate,
				DateOfEffect:       startDate,
			})
			registryID = registry.ID
			userID = registry.UserID
			LicenseNumber = registry.PdpoRegistrationNumber

			if err != nil {
				return "", pkgError.SQLError[any](err, request)
			}

		} else {

			currenctLicense, err := qtx.GetLastLicenseByUserID(ctx, app.UserID)
			if err != nil {
				return "", pkgError.SQLError[any](errors.New("Failed to get current license by user"), request)
			}
			dbRegistry, err := qtx.GetRegistryEntityById(ctx, currenctLicense.RegistryID)
			if err != nil {
				return "", pkgError.SQLError[any](err, request)
			}

			registry, err := qtx.UpdateRegistryByRegistrationNumber(ctx, db.UpdateRegistryByRegistrationNumberParams{
				ApplicationID:      app.ID,
				RegistrationNumber: dbRegistry.RegistrationNumber,
				Status:             db.RegistryStatusREGISTERED,
				Name:               name,
				Email:              registration.Email,
				Phone:              utils.FormatUgandanNumber(registration.Phone),
				ClassificationID:   registration.ClassificationID,
				PrimaryRegulatorID: registration.PrimaryRegulatorID,
				IsBanking:          registration.IsBanking,
				VillageID:          registration.VillageID,
				StreetAddress:      registration.StreetAddress,
				Category:           registration.Category,
				NatureOfBusinessID: registration.NatureOfBusinessID,
			})
			registryID = registry.ID
			userID = registry.UserID
			LicenseNumber = registry.PdpoRegistrationNumber

			changesMade := make([]ChangeMade, 0)
			organizationSection := "Organization Details"
			if dbRegistry.Name != registration.Name {
				changesMade = append(changesMade, ChangeMade{
					Section:   organizationSection,
					FieldName: "name",
					OldValue:  dbRegistry.Name,
					NewValue:  registration.Name.(string),
				})
			}
			if dbRegistry.Email != registration.Email {
				changesMade = append(changesMade, ChangeMade{
					Section:   organizationSection,
					FieldName: "email",
					OldValue:  dbRegistry.Email,
					NewValue:  registration.Email,
				})
			}
			if dbRegistry.StreetAddress != registration.StreetAddress {
				changesMade = append(changesMade, ChangeMade{
					Section:   organizationSection,
					FieldName: "streetAddress",
					OldValue:  dbRegistry.StreetAddress,
					NewValue:  registration.StreetAddress,
				})
			}
			if dbRegistry.Phone != registration.Phone {
				changesMade = append(changesMade, ChangeMade{
					Section:   organizationSection,
					FieldName: "phone",
					OldValue:  dbRegistry.Phone,
					NewValue:  registration.Phone,
				})
			}
			if dbRegistry.RegistrationNumber != registration.RegistrationNumber {
				changesMade = append(changesMade, ChangeMade{
					Section:   organizationSection,
					FieldName: "registrationNumber",
					OldValue:  dbRegistry.RegistrationNumber,
					NewValue:  registration.RegistrationNumber,
				})
			}
			if dbRegistry.PrimaryRegulatorID != registration.PrimaryRegulatorID {
				changesMade = append(changesMade, ChangeMade{
					Section:   organizationSection,
					FieldName: "primaryRegulatorName",
					OldValue:  dbRegistry.PrimaryRegulatorID,
					NewValue:  registration.PrimaryRegulatorID,
				})
			}
			if len(changesMade) > 0 {
				savedChanges, err := json.Marshal(changesMade)

				if err != nil {
					return "", pkgError.SQLError[any](err, request)
				}

				_, err = qtx.CreateChangeMade(ctx, db.CreateChangeMadeParams{
					RegistryID:    dbRegistry.ID,
					ApplicationID: app.ID,
					Changes:       utils.ByteArrayToJsonB(savedChanges),
				})
				if err != nil {
					return "", pkgError.SQLError[any](err, request)
				}
			}

			if err != nil {
				return "", pkgError.SQLError[any](err, request)
			}

			last, err := qtx.GetLastLicenseByRegistryID(ctx, registryID)

			if err != nil {
				return "", pkgError.SQLError[any](err, request)
			}
			startDate = last.ExpiryDate
		}
		_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			ID:     app.ID,
			Status: utils.ApplicationStatusApproved,
		})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		// Create license record
		license, err := qtx.CreateLicense(ctx, db.CreateLicenseParams{
			ApplicationID: app.ID,
			UserID:        userID,
			LicenseNumber: utils.StringToNullString(LicenseNumber),
			RegistryID:    registryID,
			IssueDate:     startDate,
			ExpiryDate:    startDate.AddDate(1, 0, 0),
		})

		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		categories, err := utils.JSONBToStringSlice(registration.Category)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		// Generate certificate with dynamic data
		fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "CERTIFICATE_OF_REGISTRATION", license.LicenseNumber.String, map[string]interface{}{
			"data": map[string]interface{}{
				"img":         fmt.Sprintf("%s/storage/preview?fileName=%s", s.config.App.Docfy.BaseUrl, signature.FileName),
				"actName":     "Data Protection and Privacy Act, 2019",
				"companyName": registration.Name,
				"issueDate": map[string]interface{}{
					"day":     fmt.Sprintf("%d", startDate.Day()),
					"month":   startDate.Month().String(),
					"ordinal": getDayOrdinal(startDate.Day()),
					"year":    fmt.Sprintf("%d", startDate.Year()),
				},
				"registrationNumber": LicenseNumber,
				"registrationType":   strings.Join(categories, " / "),
				"signatoryTitle":     "National Personal Data Protection Director",
				"validityPeriod":     "twelve months",
			},
			"description": fmt.Sprintf("Data Protection and Privacy Act Certificate for %s", name),
			"folderName":  fmt.Sprintf("PDPO-%s-%d", startDate.Month().String(), startDate.Year()),
			"formNo":      "4",
			"meta": map[string]interface{}{
				"certificateType": "Data Protection Registration",
				"year":            fmt.Sprintf("%d", startDate.Year()),
			},
			"regulationNo": "19(2)",
			"trackingNo":   app.TrackingNumber,
		})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		newFileName := fmt.Sprintf("signed_%s", fileName)
		fileName, err = s.docfyService.SignDocument(ctx, external.SignDocumentRequest{
			FileKey:      fileName,
			FileName:     newFileName,
			ResponseType: "json",
			PropertyItems: []external.PropertyItem{
				{
					Type:        "qr",
					PropertyKey: fmt.Sprintf("%s/storage/preview/%s", s.config.App.Docfy.BaseUrl, newFileName),
					Position:    "TopRight",
					Size:        5},
			}})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		_, err = qtx.UpdateLicenseFileName(ctx, db.UpdateLicenseFileNameParams{
			Filename: utils.StringToNullString(newFileName),
			ID:       license.ID,
		})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

		err = s.notificationClient.Send(ctx, external.NotificationPayload{
			Template: external.TemplateLicenseApproved,
			Recipients: []external.Recipient{{
				Name:  name,
				Email: registration.Email,
				Phone: utils.FormatUgandanNumber(registration.Phone),
			}},
			Data: map[string]any{
				"name": name,
			},
			Attachments: []string{fmt.Sprintf("%s/%s", s.config.Storage.Minio.Bucket, fileName)},
		})
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	return app.TrackingNumber, nil
}

func (s service) QueryApplication(ctx context.Context, request QueryApplicationRequest) (string, pkgError.Error) {
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}

	// Use a named return value for proper rollback handling
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskID))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if task.ToUserID.UUID != user.ID() {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task does not belong to user"), nil)
	}
	if task.Status != db.ApplicationTaskQueueStatusASSIGNED {
		return "", pkgError.ValidationError[any](fmt.Errorf("task is not ASSIGNED"), nil)
	}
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
	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusQueried,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusQUERIED,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	data, err := json.Marshal(request.Data)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusQueried,
		Type:          string(task.Type),
		Data:          utils.ByteArrayToJsonB(data),
		UserID:        task.ToUserID.UUID,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to update task status "), request)
	}
	registration, err := qtx.GetRegistrationByApplicationID(ctx, app.ID)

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
		return "", pkgError.SQLError[any](fmt.Errorf("failed to commit transaction: %w", err), request)
	}
	return app.TrackingNumber, nil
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
	for _, sm := range securityMeasures.SecurityMeasures {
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
		countries = append(countries, map[string]string{"CountryName": cty.CountryID.String(), "PurposeName": cty.Purpose})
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
		classification, err := s.db.GetClassificationById(ctx, classificationId)
		if err != nil {
			return "", nil
		}
		classifications = append(classifications, classification.Description)
		if !classification.ParentID.Valid {
			break
		}
		classificationId = classification.ParentID.UUID
	}

	dataSources, err := utils.JSONBToStringSlice(registration.DataSources)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	body := map[string]interface{}{
		"Organization": map[string]interface{}{
			"IsMobileMoneyAgent": registration.IsBanking,
			"EntityType":         "Private Company Limited by Shares",
			"Classification":     registration.Classification,
			"NatureOfBusiness":   registration.NatureOfBusiness,
			"Category":           strings.Join(categories, ","),
			"RegistrationNumber": registration.TrackingNumber,
			"Name":               registration.Name,
			"Email":              registration.Email,
			"Phone":              registration.Phone,
		},
		"Business": map[string]interface{}{
			"MainSector":             classifications[2],
			"SubSector":              classifications[1],
			"Activity":               classifications[0],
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

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "REGISTRATION_FORM", request.TrackingNumber, body)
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

func (s service) GetChangesMade(ctx context.Context, request httpRequests.PagedRequest) (ChangesMade, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return ChangesMade{}, pkgError.InternalError[any](fmt.Errorf("User making request not autenticated. "), nil)
	}
	registry, err := s.db.GetRegistryEntityByUserId(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return ChangesMade{}, pkgError.SQLError[any](err, nil)
	}
	changes, err := s.db.GetChangesMadeByRegistryID(ctx, registry.ID)
	if err != nil {
		return ChangesMade{}, pkgError.SQLError[any](err, nil)
	}
	data := make([]ChangeMade, 0)
	for _, change := range changes {
		var changeMade ChangeMade
		err := json.Unmarshal(change.Changes.Bytes, &changeMade)
		if err != nil {
			return ChangesMade{}, nil
		}
		data = append(data, changeMade)
	}
	return ChangesMade{
		Changes: data,
	}, nil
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
