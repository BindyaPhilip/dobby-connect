package complaints

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgtype"

	"github.com/govnet-pdpo/pdpo-core-api/auth"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/adminunitcache"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
)

func formatDate(t time.Time) string {

	day := t.Day()

	return fmt.Sprintf(
		"%d%s %s %d",
		day,
		ordinalSuffix(day),
		t.Format("January"),
		t.Year(),
	)
}

func ordinalSuffix(day int) string {

	if day >= 11 && day <= 13 {
		return "th"
	}

	switch day % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}

type ComplaintsServiceImpl interface {
	CreateComplaint(ctx context.Context, request CreateComplaintRequest) (string, pkgError.Error)
	GetComplaint(ctx context.Context, request httpRequests.PagedRequest) (ComplaintResponse, pkgError.Error)
	CreatePersonMakingComplaint(ctx context.Context, req PersonMakingComplaintRequest) (string, pkgError.Error)
	GetPersonMakingComplaint(ctx context.Context, request httpRequests.PagedRequest) (PersonMakingComplaintResponse, pkgError.Error)
	SavePersonalDataAffected(ctx context.Context, request PersonalDataAffectedRequest) (string, pkgError.Error)
	GetPersonalDataAffected(ctx context.Context, request httpRequests.PagedRequest) ([]utils.SingleDataCategoryResponse, pkgError.Error)

	SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error)
	GenerateComplaintLetter(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	Submit(ctx context.Context, request SubmitComplaintRequest) (string, pkgError.Error)
	ListUserComplaints(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	ListComplaints(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	ListComplaintsUnderInvestigation(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	EscalateComplaint(ctx context.Context, request SubmitComplaintRequest) (string, pkgError.Error)
}

func NewComplaintsServiceImpl(db *internalSql.SqlDB, config *config.Config, addressService addresses.AddressServiceImpl, applicationService application.ApplicationServiceImpl, docfyService external.DocfyService, notificationClient external.NotificationClient, attachmentService attachments.AttachmentServiceImpl) ComplaintsServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		notificationClient: notificationClient,
		addressService:     addressService,
		applicationService: applicationService,
		attachmentService:  attachmentService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
	addressService     addresses.AddressServiceImpl
	applicationService application.ApplicationServiceImpl
	attachmentService  attachments.AttachmentServiceImpl
}

func (s service) CreateComplaint(ctx context.Context, request CreateComplaintRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[CreateComplaintRequest](err, request)
	}

	var orgID uuid.NullUUID
	var orgEmail, orgAddress, orgPhone, orgName sql.NullString
	if request.OrganizationID != "" {
		parsedOrgID := utils.StringToUUID(request.OrganizationID)
		reg, err := s.db.GetRegistryEntityById(ctx, parsedOrgID)
		if err != nil {
			return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("invalid organization"), request)
		}
		orgID = utils.NullUUID(reg.ID)
		orgName = utils.StringToNullString(reg.Name)
		orgEmail = utils.StringToNullString(reg.Email)
		orgAddress = utils.StringToNullString(reg.StreetAddress)
		orgPhone = utils.StringToNullString(reg.Phone)
	} else {
		orgName = utils.StringToNullString(request.OrganizationName)
		orgEmail = utils.StringToNullString(request.OrganizationEmail)
		orgAddress = utils.StringToNullString(request.OrganizationAddress)
		orgPhone = utils.StringToNullString(request.OrganizationPhone)
	}

	var app db.Application

	if request.TrackingNumber != "" {
		app, err = s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("invalid tracking number"), request)
		}
	} else {
		app, err = s.applicationService.CreateApplication(ctx, utils.NullUUID(uuid.Nil), db.ApplicationTypeCOMPLAINT,
			"CP")
		if err != nil {
			return "", pkgError.SQLError[CreateComplaintRequest](err, request)
		}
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

	// Upsert complaint
	cp, err := qtx.UpsertComplaint(ctx, db.UpsertComplaintParams{
		ApplicationID:              app.ID,
		OrganizationID:             orgID,
		Description:                utils.StringToNullString(request.Description),
		OrganizationName:           utils.SQLNullStringToString(orgName),
		OrganizationEmail:          orgEmail,
		OrganizationAddress:        orgAddress,
		OrganizationPhone:          orgPhone,
		IsCustomer:                 request.IsCustomer,
		ComplainedBefore:           request.ComplainedBefore,
		PreviousTrackingNumber:     utils.StringToNullString(request.PreviousTrackingNumber),
		PreviousCommunicationModel: utils.StringToNullString(request.PreviousCommunicationModel),
		PreviousContactFirstName:   utils.StringToNullString(request.PreviousContactFirstName),
		PreviousContactLastName:    utils.StringToNullString(request.PreviousContactLastName),
		PreviousContactEmail:       utils.StringToNullString(request.PreviousContactEmail),
		PreviousContactPhone:       utils.StringToNullString(request.PreviousContactPhone),
	})
	if err != nil {
		return "", pkgError.SQLError[CreateComplaintRequest](err, request)
	}
	err = qtx.DeleteComplaintNaturesByComplaintId(ctx, cp.ID)
	if err != nil {
		return "", pkgError.SQLError[CreateComplaintRequest](err, request)
	}

	for position, nt := range request.Natures {
		dbNature, err := qtx.GetNatureOfComplaintById(ctx, utils.StringToUUID(nt.NatureId))
		if err != nil {
			return "", pkgError.SQLError[CreateComplaintRequest](errors.New(fmt.Sprintf("Failed to find nature of complaint at position %d:%v", position, err)), request)
		}
		_, err = qtx.CreateComplaintNature(ctx, db.CreateComplaintNatureParams{
			ComplaintID:            cp.ID,
			NatureID:               dbNature.ID,
			OtherNatureDescription: utils.StringToNullString(nt.OtherDescription),
		})
		if err != nil {
			return "", pkgError.SQLError[CreateComplaintRequest](errors.New(fmt.Sprintf("Failed to save nature of complaint at position %d:%v", position, err)), request)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
	}

	return app.TrackingNumber, nil
}

func (s service) GetComplaint(ctx context.Context, request httpRequests.PagedRequest) (ComplaintResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplaintResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ComplaintResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), trackingNumber)
		}
		return ComplaintResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	dbNatures, err := s.db.ListComplaintNaturesByComplaintId(ctx, complaint.ID)
	natures := make([]NaturesResponse, len(dbNatures))
	for index, nt := range dbNatures {
		natures[index] = NaturesResponse{
			NatureId:         nt.NatureID,
			NatureName:       nt.Name,
			TypeId:           nt.ComplaintTypeID,
			TypeName:         nt.TypeName,
			OtherDescription: utils.SQLNullStringToString(nt.OtherNatureDescription),
		}
	}

	return ComplaintResponse{
		ID:                         complaint.ID,
		ApplicationID:              complaint.ApplicationID,
		TrackingNumber:             complaint.TrackingNumber,
		Description:                utils.SQLNullStringToString(complaint.Description),
		Natures:                    natures,
		OrganizationID:             complaint.OrganizationID.UUID,
		OrganizationName:           complaint.OrganizationName,
		Status:                     complaint.ApplicationStatus,
		OrganizationEmail:          utils.SQLNullStringToString(complaint.OrganizationEmail),
		OrganizationAddress:        utils.SQLNullStringToString(complaint.OrganizationAddress),
		OrganizationPhone:          utils.SQLNullStringToString(complaint.OrganizationPhone),
		IsCustomer:                 complaint.IsCustomer,
		ComplainedBefore:           complaint.ComplainedBefore,
		PreviousTrackingNumber:     utils.SQLNullStringToString(complaint.PreviousTrackingNumber),
		PreviousCommunicationModel: utils.SQLNullStringToString(complaint.PreviousCommunicationModel),
		PreviousContactFirstName:   utils.SQLNullStringToString(complaint.PreviousContactFirstName),
		PreviousContactLastName:    utils.SQLNullStringToString(complaint.PreviousContactLastName),
		PreviousContactEmail:       utils.SQLNullStringToString(complaint.PreviousContactEmail),
		PreviousContactPhone:       utils.SQLNullStringToString(complaint.PreviousContactPhone),
		Comment:                    utils.SQLNullStringToString(complaint.Comment),
		DppComment:                 utils.SQLNullStringToString(complaint.DppComment),
		DppReportFilename:          utils.SQLNullStringToString(complaint.DppReportFilename),
		CreatedAt:                  complaint.CreatedAt.Format(time.DateTime),
		UpdatedAt:                  complaint.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) CreatePersonMakingComplaint(ctx context.Context, req PersonMakingComplaintRequest) (string, pkgError.Error) {
	err := req.Validate()
	if err != nil {
		return "", pkgError.ValidationError[PersonMakingComplaintRequest](err, req)
	}

	//Get complaint by tracking number
	complaint, err := s.canUpdate(ctx, req.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[string](err, req.TrackingNumber)
	}

	countryId := utils.StringToUUID(req.CountryID)
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, countryId, "COUNTRY")
	if err != nil {
		return "", pkgError.ValidationError[string](err, req)
	}

	villageId := utils.StringToUUID(req.VillageID)
	if req.VillageID != "" {
		err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, villageId, "VILLAGE")
		if err != nil {
			return "", pkgError.ValidationError[string](err, req)
		}
	}
	_, err = s.db.UpsertPersonMakingComplaint(ctx, db.UpsertPersonMakingComplaintParams{
		ComplaintID:         complaint.ID,
		FirstName:           req.FirstName,
		LastName:            req.LastName,
		EmailAddress:        req.EmailAddress,
		PhoneNumber:         req.PhoneNumber,
		AgeBracket:          req.AgeBracket,
		Gender:              req.Gender,
		VillageID:           utils.NullUUID(villageId),
		CountryID:           countryId,
		Address:             utils.StringToNullString(req.Address),
		Street:              req.Street,
		IsIndividual:        req.IsIndividual,
		RepresentativeName:  utils.StringToNullString(req.RepresentativeName),
		LetterOfInstruction: utils.StringToNullString(req.LetterOfInstruction),
	})
	if err != nil {
		return "", pkgError.SQLError[PersonMakingComplaintRequest](err, req)
	}

	return "", nil
}

func (s service) GetPersonMakingComplaint(ctx context.Context, request httpRequests.PagedRequest) (PersonMakingComplaintResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return PersonMakingComplaintResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PersonMakingComplaintResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), trackingNumber)
		}
		return PersonMakingComplaintResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	person, err := s.db.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PersonMakingComplaintResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("person making complaint not found"), trackingNumber)
		}
		return PersonMakingComplaintResponse{}, pkgError.SQLError[string](err, request)
	}
	var addr addresses.AddressResponse
	if person.VillageID.Valid {
		addr, err = s.addressService.GetAddressFromVillageID(ctx, s.db.Queries, person.VillageID.UUID)
		if err != nil {
			return PersonMakingComplaintResponse{}, pkgError.SQLError[any](errors.New("Error fetching person address"), request)
		}
	} else {
		country, err := s.db.GetAdminUnitByID(ctx, person.CountryID)
		if err != nil {
			return PersonMakingComplaintResponse{}, pkgError.SQLError[any](errors.New("Error fetching country"), request)
		}
		addr = addresses.AddressResponse{
			CountryId: person.CountryID.String(),
			Country:   country.Name,
			Address:   utils.SQLNullStringToString(person.Address),
		}
	}

	return PersonMakingComplaintResponse{
		ID:                  person.ID,
		ComplaintID:         person.ComplaintID,
		FirstName:           person.FirstName,
		LastName:            person.LastName,
		EmailAddress:        person.EmailAddress,
		PhoneNumber:         person.PhoneNumber,
		AgeBracket:          person.AgeBracket,
		Gender:              person.Gender,
		VillageID:           utils.NullUUIDToString(person.VillageID),
		AddressDescription:  utils.SQLNullStringToString(person.Address),
		Address:             addr,
		Street:              person.Street,
		IsIndividual:        person.IsIndividual,
		RepresentativeName:  utils.SQLNullStringToString(person.RepresentativeName),
		LetterOfInstruction: utils.SQLNullStringToString(person.LetterOfInstruction),
		CreatedAt:           person.CreatedAt.Format(time.DateTime),
		UpdatedAt:           person.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetComplaintByTrackingNumberRow, error) {

	compliant, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetComplaintByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if compliant.ApplicationStatus != utils.ApplicationStatusDraft && compliant.ApplicationStatus != utils.ApplicationStatusQueried {
		return db.GetComplaintByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the status is: %s", compliant.ApplicationStatus)), nil)
	}

	return compliant, nil
}

func (s service) SavePersonalDataAffected(ctx context.Context, request PersonalDataAffectedRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	complaint, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[string](err, request.TrackingNumber)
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

	// Delete existing personal data affected for this complaint
	if err := qtx.DeletePersonalDataAffectedByComplaintID(ctx, complaint.ID); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to delete existing data: %w", err), request)
	}

	// Insert each data category
	for _, item := range request.DataCategories {
		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
			return "", pkgError.ValidationError[any](fmt.Errorf("invalid data collection scope: %s", dataCollection.Scope), request)
		}

		_, err = qtx.CreatePersonalDataAffected(ctx, db.CreatePersonalDataAffectedParams{
			ComplaintID:       complaint.ID,
			DataCollectionID:  dataCollection.ID,
			Name:              dataCollection.Name,
			Options:           utils.StringSliceToJsonB(item.Options),
			OtherDataCategory: utils.StringToNullString(item.OtherDataCategory),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("unable to save data collection point: %s", dataCollection.Name), request)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetPersonalDataAffected(ctx context.Context, request httpRequests.PagedRequest) ([]utils.SingleDataCategoryResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return []utils.SingleDataCategoryResponse{}, pkgError.ValidationError[any](
			errors.New("tracking number is required"), nil)
	}
	dbDataCategories, err := s.db.GetPersonalDataAffectedByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []utils.SingleDataCategoryResponse{}, pkgError.ValidationError[any](
				errors.New("data categories not submitted for this tracking number"), request)
		}
		return []utils.SingleDataCategoryResponse{}, pkgError.SQLError[any](
			err, request)
	}

	dataCategories := make([]utils.SingleDataCategoryResponse, 0)
	for _, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return []utils.SingleDataCategoryResponse{}, pkgError.SQLError[any](
				errors.New("error parsing data category options"), trackingNumber)
		}

		dataCategories = append(dataCategories, utils.SingleDataCategoryResponse{
			ItemId:            category.DataCollectionID,
			ItemName:          category.Name,
			Options:           options,
			OtherDataCategory: utils.SQLNullStringToString(category.OtherDataCategory),
		})
	}

	return dataCategories, nil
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
func (s service) GenerateComplaintLetter(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return "", pkgError.ValidationError[any](errors.New("Tracking number is required"), nil)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[string](errors.New("Complaint not found"), trackingNumber)
		}
		return "", pkgError.SQLError[string](err, trackingNumber)
	}

	return complaint.FileName.String, nil
}

func (s service) Submit(ctx context.Context, request SubmitComplaintRequest) (string, pkgError.Error) {
	if request.TrackingNumber == "" {
		return "", pkgError.ValidationError[SubmitComplaintRequest](errors.New(
			"tracking number is required"), request)
	}

	complaint, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[string](err, request.TrackingNumber)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](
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
		ID:     complaint.ApplicationID,
		Status: utils.ApplicationStatusSentToOrganization,
	})
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](err, request)
	}

	complaintPerson, err := qtx.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](err, request)
	}

	if complaint.FileName.Valid && complaint.FileName.String != "" {
		return complaint.FileName.String, nil
	}

	person, err := qtx.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[string](errors.New("person making complaint not found"), request)
		}
		return "", pkgError.SQLError[string](err, request)
	}

	var addr string
	if person.VillageID.Valid {
		addr, err = s.addressService.GetAddressStringFromVillageID(ctx, s.db.Queries, person.VillageID.UUID)
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Error fetching person address"), request)
		}
	} else {
		country, err := s.db.GetAdminUnitByID(ctx, person.CountryID)
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("Error fetching country"), request)
		}
		addr = fmt.Sprintf("%s %s", country.Name, utils.SQLNullStringToString(person.Address))

	}

	dataCollections, err := qtx.GetPersonalDataAffectedByComplaintID(ctx, complaint.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", pkgError.SQLError[string](err, request)
	}

	affectedData := make([]map[string]any, len(dataCollections))
	for i, dc := range dataCollections {
		options, err := utils.JSONBToStringSlice(dc.Options)
		if err != nil {
			return "", pkgError.InternalError[string](err, request)
		}
		name := dc.Name
		if name == "Other" {
			name = fmt.Sprintf("%s (%s)", name, utils.SQLNullStringToString(dc.OtherDataCategory))
		}
		affectedData[i] = map[string]any{"Name": dc.Name, "Options": options}
	}

	dbNatures, _ := s.db.ListComplaintNaturesByComplaintId(ctx, complaint.ID)

	natures := make([]string, len(dbNatures))

	types := make([]map[string]string, 0)
	typeSet := make(map[string]struct{}) // dedup set

	for i, dn := range dbNatures {
		if dn.Name == "Other" {
			natures[i] = fmt.Sprintf("%s (%s)", dn.Name, utils.SQLNullStringToString(dn.OtherNatureDescription))
		} else {
			natures[i] = dn.Name
		}
		if _, exists := typeSet[dn.TypeName]; !exists {

			typeSet[dn.TypeName] = struct{}{}

			types = append(types, map[string]string{
				"Name": dn.TypeName,
			})
		}
	}

	complaintData := map[string]any{
		"Complaint": map[string]any{
			"Date":           formatDate(complaint.CreatedAt),
			"TrackingNumber": complaint.TrackingNumber,
			"Description":    utils.SQLNullStringToString(complaint.Description),
			"Types":          types,
			"Natures":        natures,
			"AffectedData":   affectedData,
			"Complainant": map[string]any{
				"Name":       strings.ToUpper(fmt.Sprintf("%s %s", person.FirstName, person.LastName)),
				"Signature":  strings.ToLower(fmt.Sprintf("%s %s", person.FirstName, person.LastName)),
				"IsCustomer": complaint.IsCustomer,
				"Phone":      person.PhoneNumber,
				"Email":      person.EmailAddress,
				"Address":    addr,
			},
			"Organization": map[string]string{
				"Name":    complaint.OrganizationName,
				"Email":   utils.SQLNullStringToString(complaint.OrganizationEmail),
				"Address": utils.SQLNullStringToString(complaint.OrganizationAddress),
				"Phone":   utils.SQLNullStringToString(complaint.OrganizationPhone),
			}},
	}

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "COMPLAINT_LETTER", request.TrackingNumber, complaintData)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	// Update complaint with file name
	updateArg := db.UpdateComplaintFileNameParams{
		ID:       complaint.ID,
		FileName: utils.StringToNullString(fileName),
	}
	err = qtx.UpdateComplaintFileName(ctx, updateArg)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplaintSubmittedCustomer,
		Recipients: []external.Recipient{{
			Email: complaintPerson.EmailAddress,
			Phone: utils.FormatUgandanNumber(complaintPerson.PhoneNumber),
		}},
		Data: map[string]any{
			"trackingNo":       complaint.TrackingNumber,
			"organizationName": complaint.OrganizationName,
			"complainantName":  fmt.Sprintf("%s %s", complaintPerson.FirstName, complaintPerson.LastName),
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName),
		},
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, "Failed to send notification")
	}

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplaintSubmittedOrganization,
		Recipients: []external.Recipient{{
			Email: utils.SQLNullStringToString(complaint.OrganizationEmail),
		}},
		Data: map[string]any{
			"organizationName": complaint.OrganizationName,
			"trackingNo":       complaint.TrackingNumber,
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName),
		},
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, "Failed to send notification")
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](
				errors.New("unable to commit transaction"), request)
	}

	return updatedApp.TrackingNumber, nil
}

func (s service) ListComplaints(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.filterComplaints(ctx, uuid.Nil, request)
}
func (s service) ListUserComplaints(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.filterComplaints(ctx, user.ID(), request)
}

func (s service) filterComplaints(ctx context.Context, userId uuid.UUID, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.CountComplaints(ctx, db.CountComplaintsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != uuid.Nil,
		UserID:    userId,
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListComplaints(ctx, db.ListComplaintsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		EndDate:   endDate,
		HasUserID: userId != uuid.Nil,
		UserID:    userId,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]ListComplaintsResponse, 0)

	for _, c := range data {
		res = append(res, ListComplaintsResponse{
			ID:                c.ComplaintID,
			ApplicationID:     c.ApplicationID,
			TrackingNumber:    c.TrackingNumber,
			ApplicationStatus: c.ApplicationStatus,
			OrganizationName:  c.OrganizationName,
			OrganizationEmail: utils.SQLNullStringToString(c.OrganizationEmail),
			Handlers:          c.Handlers,
			PersonFirstName:   c.FirstName,
			PersonLastName:    c.LastName,
			PersonEmail:       c.PersonEmail,
			PersonPhone:       c.PersonPhone,
			CreatedAt:         c.ComplaintCreatedAt.Format(time.DateTime),
			UpdatedAt:         c.ComplaintUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}
func (s service) ListComplaintsUnderInvestigation(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.CountComplaintsUnderInvestigation(ctx, db.CountComplaintsUnderInvestigationParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListComplaintsUnderInvestigation(ctx, db.ListComplaintsUnderInvestigationParams{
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

	res := make([]ListComplaintsUnderInvestigationResponse, 0)

	for _, c := range data {
		res = append(res, ListComplaintsUnderInvestigationResponse{
			ID:                c.ComplaintID,
			ApplicationID:     c.ApplicationID,
			TrackingNumber:    c.TrackingNumber,
			ApplicationStatus: c.ApplicationStatus,
			OrganizationName:  c.OrganizationName,
			OrganizationEmail: utils.SQLNullStringToString(c.OrganizationEmail),
			Handlers:          c.Handlers,
			PersonFirstName:   c.FirstName,
			PersonLastName:    c.LastName,
			PersonEmail:       c.PersonEmail,
			PersonPhone:       c.PersonPhone,
			DppComment:        utils.SQLNullStringToString(c.DppComment),
			Comment:           utils.SQLNullStringToString(c.Comment),
			DppReportFilename: utils.SQLNullStringToString(c.DppReportFilename),
			CreatedAt:         c.ComplaintCreatedAt.Format(time.DateTime),
			UpdatedAt:         c.ComplaintUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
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

func (s service) EscalateComplaint(ctx context.Context, request SubmitComplaintRequest) (string, pkgError.Error) {
	if request.TrackingNumber == "" {
		return "", pkgError.ValidationError[SubmitComplaintRequest](errors.New(
			"tracking number is required"), request)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[string](err, request.TrackingNumber)
	}

	if complaint.ApplicationStatus != utils.ApplicationStatusSentToOrganization {
		return "", pkgError.ValidationError[any](errors.New("complaint already escalated"), request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](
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
		ID:     complaint.ApplicationID,
		Status: utils.ApplicationStatusSubmitted,
	})
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](err, request)
	}

	var data pgtype.JSONB
	data.Set(nil)
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: complaint.ApplicationID,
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

	//create pending actions
	_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
		ApplicationID: complaint.ApplicationID,
		UserType:      "COMPLIANCE",
		ApprovalLevel: 1,
	})
	if err != nil {
		return "", pkgError.SQLError[SubmitComplaintRequest](err, request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](
				errors.New("unable to commit transaction"), request)
	}

	return updatedApp.TrackingNumber, nil

}
