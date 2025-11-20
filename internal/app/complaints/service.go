package complaints

import (
	"context"
	"database/sql"
	"fmt"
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

type ComplaintsServiceImpl interface {
	createApplication(ctx context.Context, appType, prefix string) (db.Application, error)
	CreateComplaint(ctx context.Context, request CreateComplaintRequest) (string, pkgError.Error)
	ListComplaintTypes(ctx context.Context, request httpRequests.PagedRequest) ([]ComplaintTypeResponse, pkgError.Error)
	GetComplaintByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetComplaintResponse, pkgError.Error)
	CreatePersonMakingComplaint(ctx context.Context, req CreatePersonMakingComplaintRequest) (string, pkgError.Error)
	GetPersonMakingComplaintByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetPersonMakingComplaintResponse, pkgError.Error)
	SavePersonalDataAffected(ctx context.Context, req PersonalDataAffectedRequest) (string, pkgError.Error)
	GetPersonalDataAffectedByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetPersonalDataAffectedResponse, pkgError.Error)
	CreateComplaintAttachment(ctx context.Context, req CreateComplaintAttachmentRequest) (string, pkgError.Error)
	GetComplaintAttachmentsByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetComplaintAttachmentsResponse, pkgError.Error)
	GenerateComplaintLetter(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	UpdateApplicationStatus(ctx context.Context, request UpdateApplicationStatusRequest) (UpdateApplicationStatusResponse, pkgError.Error)
	ListComplaints(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	ApproveComplaint(ctx context.Context, request ApproveComplaintRequest) (string, pkgError.Error)
}

func NewComplaintsServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient) ComplaintsServiceImpl {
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

const (
	ComplaintCopyToList = "Attorney General, Minister of ICT and National Guidance, Deputy Attorney General, Solicitor General, Permanent Secretary, Ministry of ICT and National Guidance, Chairperson Board of Directors, NITA–U, Executive Director, NITA–U, Complainants"

	ComplaintAppealRights = `Any party aggrieved by this decision may appeal to the Minister of ICT and National Guidance within thirty (30) days from the date of the notice of this decision, as stipulated in Regulation 46 of the Data Protection and Privacy Regulations.`
)

type ListComplaintsPagination httpRequests.Pagination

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

func (s service) CreateComplaint(ctx context.Context, request CreateComplaintRequest) (string, pkgError.Error) {
	if request.ComplaintTypeID == "" {
		return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("complaint_type_id is required"), request)
	}
	complaintTypeID := utils.StringToUUID(request.ComplaintTypeID)

	if _, err := s.db.GetComplaintTypeByID(ctx, complaintTypeID); err != nil {
		return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("invalid complaint type"), request)
	}

	var orgID uuid.NullUUID
	var orgEmail, orgAddress, orgPhone, orgName sql.NullString
	if request.OrganizationID != "" {
		parsedOrgID := utils.StringToUUID(request.OrganizationID)
		reg, err := s.db.GetRegistryEntityById(ctx, parsedOrgID)
		if err != nil {
			return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("invalid organization"), request)
		}
		orgID = uuid.NullUUID{UUID: reg.ID, Valid: true}
		orgName = sql.NullString{String: reg.Name, Valid: reg.Name != ""}
		orgEmail = sql.NullString{String: reg.Email, Valid: reg.Email != ""}
		orgAddress = sql.NullString{String: reg.StreetAddress, Valid: reg.StreetAddress != ""}
		orgPhone = sql.NullString{String: reg.Phone, Valid: reg.Phone != ""}
	} else {
		orgID = uuid.NullUUID{Valid: false}
	}

	if request.ComplainedBefore {
		if request.PreviousTrackingNumber == "" {
			return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("previous_tracking_number is required"), request)
		}
		if request.PreviousCommunicationModel == "" {
			return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("previous_communication_model is required"), request)
		}
		if request.PreviousContactFirstName == "" || request.PreviousContactLastName == "" {
			return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("previous contact first and last name are required"), request)
		}
	}

	var appID uuid.UUID
	var trackingNumber string

	if request.TrackingNumber != "" {
		app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.ValidationError[CreateComplaintRequest](fmt.Errorf("invalid tracking number"), request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
	} else {
		app, err := s.createApplication(ctx, utils.ApplicationTypeComplaint, "CP")
		if err != nil {
			return "", pkgError.SQLError[CreateComplaintRequest](err, request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
	}

	// Upsert complaint
	_, err := s.db.UpsertComplaint(ctx, db.UpsertComplaintParams{
		ApplicationID:              appID,
		ComplaintTypeID:            complaintTypeID,
		OrganizationID:             orgID,
		OrganizationName:           utils.SQLNullStringToString(orgName),
		OrganizationEmail:          orgEmail,
		OrganizationAddress:        orgAddress,
		OrganizationPhone:          orgPhone,
		IsCustomer:                 request.IsCustomer,
		ComplainedBefore:           request.ComplainedBefore,
		PreviousTrackingNumber:     sql.NullString{String: request.PreviousTrackingNumber, Valid: request.PreviousTrackingNumber != ""},
		PreviousCommunicationModel: sql.NullString{String: request.PreviousCommunicationModel, Valid: request.PreviousCommunicationModel != ""},
		PreviousContactFirstName:   sql.NullString{String: request.PreviousContactFirstName, Valid: request.PreviousContactFirstName != ""},
		PreviousContactLastName:    sql.NullString{String: request.PreviousContactLastName, Valid: request.PreviousContactLastName != ""},
		PreviousContactEmail:       sql.NullString{String: request.PreviousContactEmail, Valid: request.PreviousContactEmail != ""},
		PreviousContactPhone:       sql.NullString{String: request.PreviousContactPhone, Valid: request.PreviousContactPhone != ""},
	})
	if err != nil {
		return "", pkgError.SQLError[CreateComplaintRequest](err, request)
	}

	return trackingNumber, nil
}

func (s service) ListComplaintTypes(ctx context.Context, request httpRequests.PagedRequest) ([]ComplaintTypeResponse, pkgError.Error) {
	types, err := s.db.ListComplaintTypes(ctx)
	if err != nil {
		return nil, pkgError.SQLError[any](err, request)
	}

	resp := make([]ComplaintTypeResponse, len(types))
	for i, t := range types {
		resp[i] = ComplaintTypeResponse{
			ID:       t.ID,
			Code:     t.Code,
			Label:    t.Label,
			Editable: t.IsEditable,
		}
	}

	return resp, nil
}

func (s service) GetComplaintByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetComplaintResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return GetComplaintResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetComplaintResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), trackingNumber)
		}
		return GetComplaintResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	return GetComplaintResponse{
		ID:                         complaint.ID,
		TrackingNumber:             complaint.TrackingNumber,
		ComplaintTypeID:            complaint.ComplaintTypeID,
		ComplaintTypeName:          utils.SQLNullStringToString(complaint.ComplaintTypeName),
		OrganizationID:             complaint.OrganizationID.UUID,
		OrganizationName:           complaint.OrganizationName,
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
		CreatedAt:                  complaint.CreatedAt.Format(time.DateTime),
		UpdatedAt:                  complaint.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) CreatePersonMakingComplaint(ctx context.Context, req CreatePersonMakingComplaintRequest) (string, pkgError.Error) {
	if req.TrackingNumber == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), req.TrackingNumber)
	}
	if req.FirstName == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("firstName is required"), req.FirstName)
	}
	if req.LastName == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("lastName is required"), req.LastName)
	}
	if req.EmailAddress == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("emailAddress is required"), req.EmailAddress)
	}
	if req.PhoneNumber == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("phoneNumber is required"), req.PhoneNumber)
	}
	if req.AgeBracket == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("ageBracket is required"), req.AgeBracket)
	}
	if req.Gender == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("gender is required"), req.Gender)
	}
	if req.VillageID == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("villageId is required"), req.VillageID)
	}
	if req.Street == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("street is required"), req.Street)
	}

	validSubmissionTypes := map[string]bool{
		"On my own behalf":    true,
		"As an attorney":      true,
		"As a guardian":       true,
		"As a representative": true,
	}
	if !validSubmissionTypes[req.SubmissionType] {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("invalid submissionType"), req.SubmissionType)
	}

	//Get complaint by tracking number
	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), req.TrackingNumber)
		}
		return "", pkgError.SQLError[string](err, req.TrackingNumber)
	}

	// Upsert person_making_complaint
	_, err = s.db.UpsertPersonMakingComplaint(ctx, db.UpsertPersonMakingComplaintParams{
		ComplaintID:    complaint.ID,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		EmailAddress:   req.EmailAddress,
		PhoneNumber:    req.PhoneNumber,
		AgeBracket:     req.AgeBracket,
		Gender:         req.Gender,
		VillageID:      utils.StringToUUID(req.VillageID),
		Street:         req.Street,
		SubmissionType: req.SubmissionType,
	})
	if err != nil {
		return "", pkgError.SQLError[CreatePersonMakingComplaintRequest](err, req)
	}

	return "", nil
}

func (s service) GetPersonMakingComplaintByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetPersonMakingComplaintResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return GetPersonMakingComplaintResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetPersonMakingComplaintResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), trackingNumber)
		}
		return GetPersonMakingComplaintResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	person, err := s.db.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetPersonMakingComplaintResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("person making complaint not found"), trackingNumber)
		}
		return GetPersonMakingComplaintResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	return GetPersonMakingComplaintResponse{
		ID:             person.ID,
		ComplaintID:    person.ComplaintID,
		FirstName:      person.FirstName,
		LastName:       person.LastName,
		EmailAddress:   person.EmailAddress,
		PhoneNumber:    person.PhoneNumber,
		AgeBracket:     person.AgeBracket,
		Gender:         person.Gender,
		VillageID:      person.VillageID,
		Street:         person.Street,
		SubmissionType: person.SubmissionType,
		CreatedAt:      person.CreatedAt.Format(time.DateTime),
		UpdatedAt:      person.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) SavePersonalDataAffected(ctx context.Context, req PersonalDataAffectedRequest) (string, pkgError.Error) {
	if req.TrackingNumber == "" {
		return "", pkgError.ValidationError[any](fmt.Errorf("trackingNumber is required"), req)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[any](fmt.Errorf("complaint not found"), req.TrackingNumber)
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

	// Delete existing personal data affected for this complaint
	if err := qtx.DeleteComplaintDataCollectionsByComplaintID(ctx, complaint.ID); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to delete existing data: %w", err), req)
	}

	// Insert each data category
	for _, item := range req.PersonalDataAffected {
		dataCollection, err := s.validateDataOption(ctx, item)
		if err != nil {
			return "", pkgError.ValidationError[any](err, req)
		}

		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
			return "", pkgError.ValidationError[any](fmt.Errorf("invalid data collection scope: %s", dataCollection.Scope), req)
		}

		_, err = qtx.CreateComplaintDataCollection(ctx, db.CreateComplaintDataCollectionParams{
			ComplaintID:      complaint.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("unable to save data collection point: %s", dataCollection.Name), req)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), req)
	}

	return req.TrackingNumber, nil
}

func (s service) GetPersonalDataAffectedByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetPersonalDataAffectedResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return GetPersonalDataAffectedResponse{}, pkgError.ValidationError[any](
			errors.New("Tracking number is required!"), nil)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetPersonalDataAffectedResponse{}, pkgError.ValidationError[any](
				errors.New("Invalid tracking number"), trackingNumber)
		}
		return GetPersonalDataAffectedResponse{}, pkgError.SQLError[any](
			errors.New(err.Error()), trackingNumber)
	}

	dbDataCategories, err := s.db.GetComplaintDataCollectionsByComplaintID(ctx, complaint.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetPersonalDataAffectedResponse{}, pkgError.ValidationError[any](
				errors.New("Data categories not submitted for this tracking number!"), complaint.ID)
		}
		return GetPersonalDataAffectedResponse{}, pkgError.SQLError[any](
			errors.New(err.Error()), complaint.ID)
	}

	dataCategories := make([]utils.SingleDataCategoryResponse, 0)
	for _, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return GetPersonalDataAffectedResponse{}, pkgError.SQLError[any](
				errors.New("Error parsing data category options"), trackingNumber)
		}

		dataCategories = append(dataCategories, utils.SingleDataCategoryResponse{
			ItemId:   category.DataCollectionID,
			ItemName: category.Name,
			Options:  options,
		})
	}

	return GetPersonalDataAffectedResponse{
		TrackingNumber:       complaint.TrackingNumber,
		PersonalDataAffected: dataCategories,
	}, nil
}

func (s service) CreateComplaintAttachment(ctx context.Context, req CreateComplaintAttachmentRequest) (string, pkgError.Error) {

	if req.TrackingNumber == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), req.TrackingNumber)
	}
	if req.Key == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("key is required"), req.Key)
	}
	if req.FileName == "" {
		return "", pkgError.ValidationError[string](
			fmt.Errorf("fileName is required"), req.FileName)
	}

	// Get complaint by tracking number
	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, req.TrackingNumber)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), req.TrackingNumber)
		}
		return "", pkgError.SQLError[string](err, req.TrackingNumber)
	}

	// Insert or update attachment
	_, err = s.db.UpsertComplaintAttachment(ctx, db.UpsertComplaintAttachmentParams{
		ComplaintID: complaint.ID,
		Key:         req.Key,
		FileName:    req.FileName,
	})
	if err != nil {
		return "", pkgError.SQLError[CreateComplaintAttachmentRequest](err, req)
	}

	return complaint.TrackingNumber, nil
}

func (s service) GetComplaintAttachmentsByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (GetComplaintAttachmentsResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return GetComplaintAttachmentsResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetComplaintAttachmentsResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), trackingNumber)
		}
		return GetComplaintAttachmentsResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	// Get attachments for this complaint
	attachments, err := s.db.GetComplaintAttachmentsByComplaintID(ctx, complaint.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetComplaintAttachmentsResponse{
				TrackingNumber: trackingNumber,
				Attachments:    []ComplaintAttachmentResponse{},
			}, nil
		}
		return GetComplaintAttachmentsResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	res := make([]ComplaintAttachmentResponse, 0, len(attachments))
	for _, a := range attachments {
		res = append(res, ComplaintAttachmentResponse{
			ID:        a.ID,
			Key:       a.Key,
			FileName:  a.FileName,
			CreatedAt: a.CreatedAt.Format(time.DateTime),
			UpdatedAt: a.UpdatedAt.Format(time.DateTime),
		})
	}

	return GetComplaintAttachmentsResponse{
		TrackingNumber: complaint.TrackingNumber,
		Attachments:    res,
	}, nil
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

	if complaint.FileName.Valid && complaint.FileName.String != "" {
		return complaint.FileName.String, nil
	}

	person, err := s.db.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", pkgError.NotFoundError[string](errors.New("Person making complaint not found"), trackingNumber)
		}
		return "", pkgError.SQLError[string](err, trackingNumber)
	}

	dataCollections, err := s.db.GetComplaintDataCollectionsByComplaintID(ctx, complaint.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", pkgError.SQLError[string](err, trackingNumber)
	}

	affectedData := make([]string, 0)
	for _, dc := range dataCollections {
		affectedData = append(affectedData, dc.Name)
	}

	// Construct the JSON body
	body := map[string]interface{}{
		"Date": time.Now().Format("2nd January 2006"),
		"Complainant": map[string]interface{}{
			"Reason":  "HANDLING OF MY PERSONAL DATA IN YOUR POSSESSION",
			"Name":    fmt.Sprintf("%s %s", person.FirstName, person.LastName),
			"Address": person.Street,
			"Occupation": func() string {
				if complaint.IsCustomer {
					return "Customer"
				} else {
					return "Representative"
				}
			}(),
			"Phone": person.PhoneNumber,
		},
		"AffectedData": affectedData,
	}

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "COMPLAINT_LETTER", trackingNumber, body)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	// Update complaint with file name
	updateArg := db.UpdateComplaintFileNameParams{
		ID:       complaint.ID,
		FileName: sql.NullString{String: fileName, Valid: true},
	}
	err = s.db.UpdateComplaintFileName(ctx, updateArg)
	if err != nil {
		return "", pkgError.SQLError[string](err, trackingNumber)
	}
	return fileName, nil
}

func (s service) UpdateApplicationStatus(ctx context.Context, request UpdateApplicationStatusRequest) (UpdateApplicationStatusResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return UpdateApplicationStatusResponse{},
			pkgError.ValidationError[UpdateApplicationStatusRequest](errors.New(
				"tracking number is required"), request)
	}

	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UpdateApplicationStatusResponse{}, pkgError.NotFoundError[string](errors.New(
				"Application not found"), request.TrackingNumber)
		}
		return UpdateApplicationStatusResponse{}, pkgError.SQLError[UpdateApplicationStatusRequest](err, request)
	}

	_, err = s.db.GetComplaintByApplicationID(ctx, app.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UpdateApplicationStatusResponse{},
				pkgError.ValidationError[UpdateApplicationStatusRequest](errors.New(
					"Application is not associated with a complaint"), request)
		}
		return UpdateApplicationStatusResponse{},
			pkgError.SQLError[UpdateApplicationStatusRequest](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return UpdateApplicationStatusResponse{},
			pkgError.SQLError[UpdateApplicationStatusRequest](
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
		ID:     app.ID,
		Status: utils.ApplicationStatusSubmitted,
	})
	if err != nil {
		return UpdateApplicationStatusResponse{},
			pkgError.SQLError[UpdateApplicationStatusRequest](err, request)
	}

	//create pending actions
	_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
		ApplicationID: app.ID,
		UserType:      "COMPLIANCE",
		ApprovalLevel: 1,
	})
	if err != nil {
		return UpdateApplicationStatusResponse{},
			pkgError.SQLError[UpdateApplicationStatusRequest](err, request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return UpdateApplicationStatusResponse{},
			pkgError.SQLError[UpdateApplicationStatusRequest](
				errors.New("unable to commit transaction"), request)
	}

	return UpdateApplicationStatusResponse{
		TrackingNumber: updatedApp.TrackingNumber,
		Status:         updatedApp.Status,
	}, nil
}

func (s service) ListComplaints(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

	limit := int(request.Limit)
	if limit <= 0 {
		limit = 10
	}
	page := int(request.Page)
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	// Build query parameters
	params := db.ListComplaintsParams{
		Column1: request.TrackingNumber,
		Column2: request.Search,
		Column3: request.Status,
		Column4: request.Type, // org name filter
		Limit:   int32(limit),
		Offset:  int32(offset),
	}

	complaints, err := s.db.ListComplaints(ctx, params)
	if err != nil {
		return httpRequests.Pagination{}, pkgError.SQLError[any](err, request)
	}

	countParams := db.CountComplaintsParams{
		Column1: request.TrackingNumber,
		Column2: request.Search,
		Column3: request.Status,
		Column4: request.Type,
	}

	totalRows, err := s.db.CountComplaints(ctx, countParams)
	if err != nil {
		return httpRequests.Pagination{}, pkgError.SQLError[any](err, request)
	}

	totalPages := int(math.Ceil(float64(totalRows) / float64(limit)))

	rows := make([]ListComplaintsResponse, len(complaints))
	for i, c := range complaints {
		rows[i] = ListComplaintsResponse{
			ComplaintID:          c.ComplaintID,
			ApplicationID:        c.ApplicationID,
			TrackingNumber:       c.TrackingNumber,
			ApplicationStatus:    c.ApplicationStatus,
			ComplaintTypeCode:    c.ComplaintTypeCode,
			ComplaintTypeLabel:   c.ComplaintTypeLabel,
			ComplaintCreatedAt:   c.ComplaintCreatedAt.Format(time.DateTime),
			ComplaintUpdatedAt:   c.ComplaintUpdatedAt.Format(time.DateTime),
			OrganizationName:     c.OrganizationName,
			OrganizationEmail:    utils.SQLNullStringToString(c.OrganizationEmail),
			PersonFirstName:      utils.SQLNullStringToString(c.FirstName),
			PersonLastName:       utils.SQLNullStringToString(c.LastName),
			PersonEmail:          utils.SQLNullStringToString(c.PersonEmail),
			PersonPhone:          utils.SQLNullStringToString(c.PersonPhone),
			PersonSubmissionType: utils.SQLNullStringToString(c.SubmissionType),
		}
	}

	return httpRequests.Pagination{
		Limit:      limit,
		Page:       page,
		TotalRows:  totalRows,
		TotalPages: totalPages,
		Rows:       rows,
	}, nil
}

func (s service) ApproveComplaint(ctx context.Context, request ApproveComplaintRequest) (string, pkgError.Error) {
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
		_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
			ApplicationID: task.ApplicationID,
			ApprovalLevel: 2,
			UserType:      string(task.Type),
		})
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to create level-2 pending action"), request)
		}
		err = tx.Commit(ctx)
		return app.TrackingNumber, nil
	}

	// Load signature
	signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("missing director signature"), request)
	}

	// Fetch complaint
	complaint, err := s.db.GetComplaintByApplicationID(ctx, app.ID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("complaint not found"), request)
	}

	// Fetch person making complaint
	person, err := qtx.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to load complainant details"), request)
	}

	approvalTime := time.Now()
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx,
		"COMPLAINT_DECISION",
		app.TrackingNumber,
		map[string]any{
			"Cover": map[string]any{
				"Ref":            app.TrackingNumber,
				"Date":           approvalTime.Format("2nd January 2006"),
				"Recipient":      complaint.OrganizationName,
				"AddressLine1":   complaint.OrganizationAddress,
				"AddressLine2":   complaint.OrganizationAddress,
				"Complainant":    fmt.Sprintf("%s %s", person.FirstName, person.LastName),
				"Respondent":     complaint.OrganizationName,
				"SignatoryName":  user.FirstName,
				"SignatoryTitle": "National Director",
				"CopyTo":         ComplaintCopyToList,
			},
			"Decision": map[string]any{
				"ComplaintNumber":   app.TrackingNumber,
				"Complainants":      fmt.Sprintf("%s %s", person.FirstName, person.LastName),
				"ComplainantsCount": "one",
				"Respondent":        complaint.OrganizationName,
				"ComplaintDate":     complaint.CreatedAt,
				"BackgroundFacts":   request.LetterContent.BackgroundFacts,
				"Issues":            request.LetterContent.Issues,
				"ResolvedIssues":    request.LetterContent.ResolvedIssues,
				"Declarations":      request.LetterContent.Declarations,
				"Orders":            request.LetterContent.Orders,
				"AppealRights":      ComplaintAppealRights,
				"DecisionDate":      approvalTime.Format("2"),
				"DecisionMonth":     approvalTime.Format("January"),
				"DecisionYear":      approvalTime.Format("2006"),
				"SignatoryName":     user.FirstName,
				"SignatoryTitle":    "National Director",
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

	err = qtx.UpdateComplaintDecisionFileName(ctx, db.UpdateComplaintDecisionFileNameParams{
		ID:               complaint.ID,
		DecisionFilename: utils.StringToNullString(fileName),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to update complaint decision file"), request)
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
			Name:  fmt.Sprintf("%s %s", person.FirstName, person.LastName),
			Email: person.EmailAddress,
			Phone: formatUgandanNumber(person.PhoneNumber),
		}},
		Data: map[string]any{
			"name": fmt.Sprintf("%s %s", person.FirstName, person.LastName),
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Minio.Bucket, fileName),
		},
	})

	return app.TrackingNumber, nil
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

func formatUgandanNumber(phone string) string {
	// Remove any existing spaces or dashes
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")

	// Remove leading zero if present
	if strings.HasPrefix(cleaned, "0") {
		cleaned = cleaned[1:]
	} else if strings.HasPrefix(cleaned, "+256") {
		return cleaned
	} else if strings.HasPrefix(cleaned, "256") {
		return "+" + cleaned
	}

	// Add Uganda country code
	return "+256" + cleaned
}
