package applicationattachments

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type AttachmentService struct {
	cfg       *config.Config
	db        *sql.SqlDB
	fileStore files_store.FileStore
}

func NewAttachmentService(
	cfg *config.Config,
	db *sql.SqlDB,
	fileStore files_store.FileStore,
) *AttachmentService {
	return &AttachmentService{
		cfg:       cfg,
		db:        db,
		fileStore: fileStore,
	}
}

func (s AttachmentService) GetAttachmentsByNo(ctx context.Context, userId uuid.UUID, no string) (utils.SuccessApiResponse, error) {
	var res utils.SuccessApiResponse
	txdb := s.db
	application, err := txdb.GetApplicationByNo(ctx, no)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return res, err
	}

	if err == pgx.ErrNoRows {
		return res, imserrors.ApiBadRequestError{Message: "application not found"}
	}

	if application.UserID != userId {
		isAdmin, err := txdb.IsActiveAdmin(ctx, userId)
		if err != nil {
			return res, imserrors.ForbiddenError()
		}
		if !isAdmin {
			return res, imserrors.ForbiddenError()
		}
	}

	attachments, err := txdb.GetAttachmentsByApplicationId(ctx, application.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return res, err
	}

	pathExpiry := time.Now().Add(time.Hour * 24 * 7).Unix()

	attachmentResponses := make([]AttachmentResponse, len(attachments))

	uploaded := make(map[string]bool)

	for i, attachment := range attachments {
		token, err := utils.GenerateTimeBasedTokenOfStrings("attachments", pathExpiry, attachment.FileName, attachment.Purpose, attachment.MimeType)
		if err != nil {
			return res, err
		}
		path := fmt.Sprintf("/files?attachments=%s", token)
		attachmentResponses[i] = AttachmentResponse{
			Position:     i,
			Id:           attachment.ID,
			FileName:     attachment.FileName,
			DownloadPath: path,
			FileType:     attachment.MimeType,
			Purpose:      attachment.Purpose,
			Description:  attachment.Description,
			CreatedAt:    utils.ImsDateTimeSecond{Time: attachment.CreatedAt},
			UpdatedAt:    utils.ImsDateTimeSecond{Time: attachment.UpdatedAt},
		}
		uploaded[attachment.Purpose] = true
	}

	requiredAttachments, err := GetRequiredAttachments(ctx, txdb, application, uploaded)
	if err != nil {
		return res, err
	}

	response := ApplicationAttachmentsResponse{
		TrackingNumber:      application.No,
		Type:                application.Type,
		Attachments:         attachmentResponses,
		RequiredAttachments: requiredAttachments,
	}

	res.Status = http.StatusOK
	res.Message = "attachments retrieved successfully"
	res.Data = response
	return res, nil
}

func (s AttachmentService) CreateAttachment(ctx context.Context, userId uuid.UUID, req AttachmentRequest) (utils.SuccessApiResponse, error) {
	var res utils.SuccessApiResponse

	ctx, txdb, rollback, commit, err := s.db.StartTransaction(ctx)
	if err != nil {
		return res, err
	}
	defer rollback(ctx)

	application, err := txdb.GetApplicationByNo(ctx, req.TrackingNumber)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return res, err
	}

	if application.ID == uuid.Nil {
		return res, imserrors.ApiBadRequestError{
			Message: "application not found",
		}
	}

	isAdmin, err := txdb.IsActiveAdmin(ctx, userId)
	if err != nil {
		return res, imserrors.ForbiddenError()
	}

	if isAdmin && application.Type == db.ImsApplicationTypeCOOPERATIVE {

		if application.Status != db.ImsApplicationStatusDCORECEIVED {
			return res, imserrors.ForbiddenError()
		}

		isAssigned, err := txdb.IsApplicationAssignedToUser(ctx, db.IsApplicationAssignedToUserParams{
			ApplicationTaskToken: utils.NewNullableUUID(application.ID),
			UserID:               userId,
		})
		if err != nil {
			return res, err
		}

		if !isAssigned {
			return res, imserrors.ForbiddenError()
		}

		if req.Purpose != string(CoopRegistrationAttachmentDCOTrainingAttendence) && req.Purpose != string(RequiredAttachmentTypeExtraAttachment) {
			return res, imserrors.ApiBadRequestError{
				Message: "only DCO training attendence and/or extra attachments are allowed at this stage",
			}
		}

	} else {

		if application.UserID != userId {
			return res, imserrors.ForbiddenError()
		}

		if application.Status != db.ImsApplicationStatusDRAFT && application.Status != db.ImsApplicationStatusINITIALIZED {
			return res, imserrors.ApiBadRequestError{
				Message: fmt.Sprintf("cannot update application with status %s", application.Status),
			}
		}
	}

	purpose := req.Purpose
	attachmentType := req.Purpose
	if purpose == string(RequiredAttachmentTypeExtraAttachment) {
		purpose = purpose + strconv.FormatInt(time.Now().Unix(), 10)
	}

	fileExtension := strings.Split(req.File.Filename, ".")

	existing, err := txdb.GetAttachmentByApplicationIdAndPurpose(ctx, db.GetAttachmentByApplicationIdAndPurposeParams{
		ApplicationID: application.ID,
		Purpose:       purpose,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return res, err
	}

	file, err := req.File.Open()
	if err != nil {
		return res, err
	}
	defer file.Close()

	var buf bytes.Buffer
	_, err = io.Copy(&buf, file)

	if err != nil {
		return res, err
	}
	contentType := http.DetectContentType(buf.Bytes())
	if contentType != "application/pdf" {
		return res, imserrors.ApiBadRequestError{
			Message: "attachment must be a pdf",
		}
	}

	fileName := fmt.Sprintf("%s.%s", uuid.New().String(), fileExtension[len(fileExtension)-1])
	if existing.ID != uuid.Nil {
		fileName = existing.FileName
		err = txdb.UpdateAttachment(ctx, db.UpdateAttachmentParams{
			ID:          existing.ID,
			Description: req.Description,
			FileName:    fileName,
			MimeType:    contentType,
			UserID:      userId,
		})
		if err != nil {
			return res, err
		}
	} else {

		_, err = txdb.CreateAttachment(ctx, db.CreateAttachmentParams{
			ApplicationID:  application.ID,
			UserID:         application.UserID,
			FileName:       fileName,
			MimeType:       contentType,
			Purpose:        purpose,
			AttachmentType: attachmentType,
			Description:    req.Description,
		})
		if err != nil {
			return res, err
		}

	}

	err = txdb.UpdateApplicationLastEditedStep(ctx, db.UpdateApplicationLastEditedStepParams{
		ID:             application.ID,
		LastEditedStep: utils.NewNullableString("ATTACHMENTS"),
	})
	if err != nil {
		return res, err
	}

	err = s.fileStore.UploadFile(ctx, fileName, contentType, &buf)
	if err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "attachment created successfully"
	res.Data = req.TrackingNumber
	return res, commit(ctx)
}

func (s *AttachmentService) DeleteAttachment(ctx context.Context, userID uuid.UUID, trackingNumber string, req DeleteAttachmentRequest) (utils.SuccessApiResponse, error) {
	var res utils.SuccessApiResponse
	ctx, txdb, rollback, commit, err := s.db.StartTransaction(ctx)
	if err != nil {
		return res, err
	}
	defer rollback(ctx)

	application, err := txdb.GetApplicationByNoAndUserId(ctx, db.GetApplicationByNoAndUserIdParams{
		UserID: userID,
		No:     trackingNumber,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return res, err
	}

	if err == pgx.ErrNoRows {
		return res, imserrors.ApiBadRequestError{
			Message: "application not found",
		}
	}

	if application.Status != db.ImsApplicationStatusDRAFT && application.Status != db.ImsApplicationStatusQUERIED && application.Status != db.ImsApplicationStatusINITIALIZED {
		return res, imserrors.ApiBadRequestError{
			Message: fmt.Sprintf("cannot update application with status %s", application.Status),
		}
	}

	err = txdb.DeleteAttachmentByApplicationIdAndPurpose(ctx, db.DeleteAttachmentByApplicationIdAndPurposeParams{
		ApplicationID: application.ID,
		Purpose:       req.Purpose,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return res, err
	}

	if err == pgx.ErrNoRows {
		return res, imserrors.ApiBadRequestError{
			Message: "attachment not found",
		}
	}

	res.Status = http.StatusOK
	res.Message = "attachment deleted successfully"
	res.Data = trackingNumber
	return res, commit(ctx)
}
