package complaints

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/adminunitcache"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4"
	"math"
	"time"
)

type ComplaintsServiceImpl interface {
	CreateComplaint(ctx context.Context, request CreateComplaintRequest) (string, pkgError.Error)
	GetComplaint(ctx context.Context, request httpRequests.PagedRequest) (ComplaintResponse, pkgError.Error)
	CreatePersonMakingComplaint(ctx context.Context, req PersonMakingComplaintRequest) (string, pkgError.Error)
	GetPersonMakingComplaint(ctx context.Context, request httpRequests.PagedRequest) (PersonMakingComplaintResponse, pkgError.Error)
	SavePersonalDataAffected(ctx context.Context, request PersonalDataAffectedRequest) (string, pkgError.Error)
	GetPersonalDataAffected(ctx context.Context, request httpRequests.PagedRequest) ([]utils.SingleDataCategoryResponse, pkgError.Error)
	CreateComplaintAttachment(ctx context.Context, req ComplaintAttachmentRequest) (string, pkgError.Error)
	GetComplaintAttachments(ctx context.Context, request httpRequests.PagedRequest) (ComplaintAttachmentsResponse, pkgError.Error)
	GenerateComplaintLetter(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	Submit(ctx context.Context, request SubmitComplaintRequest) (string, pkgError.Error)
	ListComplaints(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	ApproveComplaint(ctx context.Context, request ApproveComplaintRequest) (string, pkgError.Error)
	EscalateComplaint(ctx context.Context, request SubmitComplaintRequest) (string, pkgError.Error)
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
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[CreateComplaintRequest](err, request)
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
		orgID = uuid.NullUUID{UUID: reg.ID}
		orgName = utils.StringToNullString(reg.Name)
		orgEmail = utils.StringToNullString(reg.Email)
		orgAddress = utils.StringToNullString(reg.StreetAddress)
		orgPhone = utils.StringToNullString(reg.Phone)
	} else {
		orgID = uuid.NullUUID{Valid: false}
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
		app, err = s.createApplication(ctx, utils.ApplicationTypeComplaint, "CP")
		if err != nil {
			return "", pkgError.SQLError[CreateComplaintRequest](err, request)
		}
	}

	// Upsert complaint
	_, err = s.db.UpsertComplaint(ctx, db.UpsertComplaintParams{
		ApplicationID:              app.ID,
		ComplaintTypeID:            complaintTypeID,
		OrganizationID:             orgID,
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

	return ComplaintResponse{
		ID:                         complaint.ID,
		ApplicationID:              complaint.ApplicationID,
		TrackingNumber:             complaint.TrackingNumber,
		ComplaintTypeID:            complaint.ComplaintTypeID,
		ComplaintTypeName:          utils.SQLNullStringToString(complaint.ComplaintTypeName),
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

	villageId := utils.StringToUUID(req.VillageID)
	err = adminunitcache.CacheAdminUnit(ctx, s.db, s.config, villageId)
	if err != nil {
		return "", pkgError.ValidationError[PersonMakingComplaintRequest](err, req)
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
		VillageID:      villageId,
		Street:         req.Street,
		SubmissionType: req.SubmissionType,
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
		return PersonMakingComplaintResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	return PersonMakingComplaintResponse{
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

		_, err = qtx.CreateComplaintDataCollection(ctx, db.CreateComplaintDataCollectionParams{
			ComplaintID:      complaint.ID,
			DataCollectionID: dataCollection.ID,
			Name:             dataCollection.Name,
			Options:          utils.StringSliceToJsonB(item.Options),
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
			errors.New("Tracking number is required!"), nil)
	}
	dbDataCategories, err := s.db.GetPersonalDataAffectedByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []utils.SingleDataCategoryResponse{}, pkgError.ValidationError[any](
				errors.New("Data categories not submitted for this tracking number!"), request)
		}
		return []utils.SingleDataCategoryResponse{}, pkgError.SQLError[any](
			err, request)
	}

	dataCategories := make([]utils.SingleDataCategoryResponse, 0)
	for _, category := range dbDataCategories {
		options, err := utils.JSONBToStringSlice(category.Options)
		if err != nil {
			return []utils.SingleDataCategoryResponse{}, pkgError.SQLError[any](
				errors.New("Error parsing data category options"), trackingNumber)
		}

		dataCategories = append(dataCategories, utils.SingleDataCategoryResponse{
			ItemId:   category.DataCollectionID,
			ItemName: category.Name,
			Options:  options,
		})
	}

	return dataCategories, nil
}

func (s service) CreateComplaintAttachment(ctx context.Context, request ComplaintAttachmentRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	complaint, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[string](err, request.TrackingNumber)
	}

	// Insert or update attachment
	_, err = s.db.UpsertComplaintAttachment(ctx, db.UpsertComplaintAttachmentParams{
		ComplaintID: complaint.ID,
		Key:         request.Key,
		FileName:    request.FileName,
	})
	if err != nil {
		return "", pkgError.SQLError[ComplaintAttachmentRequest](err, request)
	}

	return complaint.TrackingNumber, nil
}

func (s service) GetComplaintAttachments(ctx context.Context, request httpRequests.PagedRequest) (ComplaintAttachmentsResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplaintAttachmentsResponse{}, pkgError.ValidationError[string](
			fmt.Errorf("trackingNumber is required"), trackingNumber)
	}

	complaint, err := s.db.GetComplaintByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ComplaintAttachmentsResponse{}, pkgError.NotFoundError[string](
				fmt.Errorf("complaint not found"), trackingNumber)
		}
		return ComplaintAttachmentsResponse{}, pkgError.SQLError[string](err, trackingNumber)
	}

	// Get attachments for this complaint
	attachments, err := s.db.GetComplaintAttachmentsByComplaintID(ctx, complaint.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ComplaintAttachmentsResponse{
				TrackingNumber: trackingNumber,
				Attachments:    []ComplaintAttachmentResponse{},
			}, nil
		}
		return ComplaintAttachmentsResponse{}, pkgError.SQLError[string](err, trackingNumber)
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

	return ComplaintAttachmentsResponse{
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

	dataCollections, err := qtx.GetPersonalDataAffectedByComplaintID(ctx, complaint.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", pkgError.SQLError[string](err, request)
	}

	affectedData := make([]map[string]any, 0)
	for _, dc := range dataCollections {
		options, err := utils.JSONBToStringSlice(dc.Options)
		if err != nil {
			return "", pkgError.InternalError[string](err, request)
		}
		affectedData = append(affectedData, map[string]any{"Name": dc.Name, "Options": options})
	}

	// Construct the JSON body
	body := map[string]interface{}{
		"Date": time.Now().Format("2nd January 2006"),
		"Complainant": map[string]interface{}{
			"Reason":         "HANDLING OF MY PERSONAL DATA IN YOUR POSSESSION",
			"Name":           fmt.Sprintf("%s %s", person.FirstName, person.LastName),
			"Address":        person.Street,
			"TrackingNumber": complaint.TrackingNumber,
			"Occupation": func() string {
				if complaint.IsCustomer {
					return "customer"
				} else {
					return "not a customer"
				}
			}(),
			"Phone": person.PhoneNumber,
		},
		"AffectedData": affectedData,
	}

	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "COMPLAINT_LETTER", request.TrackingNumber, body)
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
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]ListComplaintsResponse, 0)

	for _, c := range data {
		res = append(res, ListComplaintsResponse{
			ID:                   c.ComplaintID,
			ApplicationID:        c.ApplicationID,
			TrackingNumber:       c.TrackingNumber,
			ApplicationStatus:    c.ApplicationStatus,
			ComplaintTypeCode:    c.ComplaintTypeCode,
			ComplaintTypeLabel:   c.ComplaintTypeLabel,
			OrganizationName:     c.OrganizationName,
			OrganizationEmail:    utils.SQLNullStringToString(c.OrganizationEmail),
			PersonFirstName:      c.FirstName,
			PersonLastName:       c.LastName,
			PersonEmail:          c.PersonEmail,
			PersonPhone:          c.PersonPhone,
			PersonSubmissionType: c.SubmissionType,
			CreatedAt:            c.ComplaintCreatedAt.Format(time.DateTime),
			UpdatedAt:            c.ComplaintUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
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
		"COMPLAINTS_DECISION",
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
				"Complainants":      []string{fmt.Sprintf("%s %s", person.FirstName, person.LastName)},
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
			Phone: utils.FormatUgandanNumber(person.PhoneNumber),
		}},
		Data: map[string]any{
			"name": fmt.Sprintf("%s %s", person.FirstName, person.LastName),
		},
		Attachments: []string{
			fmt.Sprintf("%s/%s", s.config.Storage.Bucket, fileName),
		},
	})

	return app.TrackingNumber, nil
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

	//create pending actions
	_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
		ApplicationID: complaint.ApplicationID,
		UserType:      "COMPLIANCE",
		ApprovalLevel: 1,
	})
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](err, request)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "",
			pkgError.SQLError[SubmitComplaintRequest](
				errors.New("unable to commit transaction"), request)
	}

	return updatedApp.TrackingNumber, nil

}
