package attachments

import (
	"context"
	"path/filepath"

	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/pkg/errors"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/jackc/pgx/v4"
)

type AttachmentServiceImpl interface {
	SaveAttachments(ctx context.Context, request AttachmentUploadRequest) (string, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (AttachmentUploadResponse, pkgError.Error)
}

func NewAttachmentServiceImpl(db *internalSql.SqlDB,
	config *config.Config) AttachmentServiceImpl {

	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) SaveAttachments(ctx context.Context, request AttachmentUploadRequest) (string, pkgError.Error) {
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to start transaction "), request)
	}
	var pkgErr pkgError.Error
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		} else if pkgErr != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)
	app, _ := qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if app.Status != utils.ApplicationStatusDraft && app.Status != utils.ApplicationStatusQueried {
		pkgErr = pkgError.ValidationError[any](errors.New("Application cannot be edited"), request)
		return "", pkgErr
	}
	for _, att := range request.Attachments {
		_, err = qtx.CreateAttachment(ctx, db.CreateAttachmentParams{
			ApplicationID: app.ID,
			Key:           att.Key,
			FileName:      att.FileName,
			MimeType:      filepath.Ext(att.FileName),
			Section:       utils.StringToNullString(""),
		})
		if err != nil {
			pkgErr = pkgError.SQLError[any](err, request)
			return "", pkgErr
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		pkgErr = pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
		return "", pkgErr
	}

	return request.TrackingNumber, nil
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (AttachmentUploadResponse, pkgError.Error) {

	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return AttachmentUploadResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required! "), nil)
	}

	dbAttachments, err := s.db.GetAttachmentsByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AttachmentUploadResponse{}, pkgError.ValidationError[any](errors.New("Attachments not submitted for this tracking number! "), request.TrackingNumber)
		}
	}
	atts := make([]AttachmentResponse, 0)
	for _, attachment := range dbAttachments {
		atts = append(atts, AttachmentResponse{
			ID:       attachment.ID.String(),
			Key:      attachment.Key,
			FileName: attachment.FileName,
		})
	}

	return AttachmentUploadResponse{
		TrackingNumber: request.TrackingNumber,
		Attachments:    atts,
	}, nil
}
