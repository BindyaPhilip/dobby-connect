package registration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/notifications"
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
	SaveIndividualOrganizationDetails(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error)
	SaveDpoDetails(ctx context.Context, request DpoDetailsRequest) (string, pkgError.Error)
	SaveDataCategories(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error)
	SaveChildrenDataCollection(ctx context.Context, request DataCategoryRequest) (string, pkgError.Error)
	SaveDataCollectionPurpose(ctx context.Context, request DataCollectionPurposeRequest) (string, pkgError.Error)
	SaveDataDisclosure(ctx context.Context, request DataDisclosureTransferRequest) (string, pkgError.Error)
	SaveSecurityMeasures(ctx context.Context, request SecurityMeasuresRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request AttachmentUploadRequest) (string, pkgError.Error)

	// New get methods - only tracking number as parameter
	GetRegistrations(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRegistrationResponse(ctx context.Context, request httpRequests.PagedRequest) (RegistrationResponse, pkgError.Error)
	GetDPODetails(ctx context.Context, request httpRequests.PagedRequest) (DpoDetailsResponse, pkgError.Error)
	GetDataCategories(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error)
	GetChildrenData(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error)
	GetDataCollectionPurpose(ctx context.Context, request httpRequests.PagedRequest) (DataCollectionPurposeResponse, pkgError.Error)
	GetDataDisclosure(ctx context.Context, request httpRequests.PagedRequest) (DataDisclosureTransferResponse, pkgError.Error)
	GetSecurityMeasures(ctx context.Context, request httpRequests.PagedRequest) (SecurityMeasuresResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (AttachmentUploadRequest, pkgError.Error)
}

func NewRegistrationServiceImpl(db *internalSql.SqlDB, config *config.Config) RegistrationServiceImpl {
	return &service{
		db:       db,
		config:   config,
		notifier: notifications.NewNotificationServiceImpl(db, config),
	}
}

type service struct {
	db       *internalSql.SqlDB
	config   *config.Config
	notifier notifications.NotificationServiceImpl
}

func (s service) DataCollectionPurpose(ctx context.Context, request httpRequests.PagedRequest) (DataCollectionPurposeResponse, pkgError.Error) {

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
			fmt.Println("Recovered in f", r)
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

func (s service) SaveIndividualOrganizationDetails(ctx context.Context, request IndividualRegistrationRequest) (string, pkgError.Error) {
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
		Column2: startDate,
		Column3: endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListRegistrations(ctx, db.ListRegistrationsParams{
		Column1: request.Search,
		Column2: startDate,
		Column3: endDate,
		Column4: limit,
		Column5: (page - 1) * limit,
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
		Status: utils.StatusDraft,
	})

	if err != nil {
		return db.Application{}, pkgError.SQLError[any](err, nil)
	}

	return app, nil
}

func (s service) createRegistration(ctx context.Context, createRegistrationParams db.CreateRegistrationParams) (db.Registration, error) {
	data, err := s.db.CreateRegistration(ctx, createRegistrationParams)
	if err != nil {
		return db.Registration{}, pkgError.SQLError[any](err, nil)
	}

	return db.Registration{
		ApplicationID:      data.ApplicationID,
		VillageID:          data.VillageID,
		ClassificationID:   data.ClassificationID,
		NatureOfBusinessID: data.NatureOfBusinessID,
		IsBanking:          data.IsBanking,
		StreetAddress:      data.StreetAddress,
		Category:           data.Category,
		ID:                 data.ID,
		UpdatedAt:          data.UpdatedAt,
		Phone:              data.Phone,
		Email:              data.Email,
		PrimaryRegulatorID: data.PrimaryRegulatorID,
	}, nil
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

	if application.ApplicationStatus != utils.StatusDraft && application.ApplicationStatus != utils.StatusQueried {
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
			fmt.Println("Recovered in f", r)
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
			return "", pkgError.ValidationError[any](err, request)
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
			return "", pkgError.ValidationError[any](err, request)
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
			fmt.Println("Recovered in f", r)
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
			fmt.Println("Recovered in f", r)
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
		return RegistrationResponse{}, pkgError.ValidationError[any](err, request)
	}
	var r *uuid.UUID
	if item.PrimaryRegulatorID.Valid {
		r = &item.PrimaryRegulatorID.UUID
	}
	res := RegistrationResponse{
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
	}
	return res, nil
}

func (s service) GetDPODetails(ctx context.Context, request httpRequests.PagedRequest) (DpoDetailsResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) GetDataCollectionPurpose(ctx context.Context, request httpRequests.PagedRequest) (DataCollectionPurposeResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) GetDataDisclosure(ctx context.Context, request httpRequests.PagedRequest) (DataDisclosureTransferResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) GetSecurityMeasures(ctx context.Context, request httpRequests.PagedRequest) (SecurityMeasuresResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (AttachmentUploadRequest, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) GetDataCategories(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) GetChildrenData(ctx context.Context, request httpRequests.PagedRequest) (DataCategoryResponse, pkgError.Error) {
	//TODO implement me
	panic("implement me")
}
