package investigations

import (
	"context"
	"fmt"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/pkg/errors"
)

type InvestigationServiceImpl interface {
	SubmitDppReport(ctx context.Context, request ReportRequest) (string, pkgError.Error)
}

func NewInvestigationServiceImpl(db *internalSql.SqlDB, config *config.Config) InvestigationServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) SubmitDppReport(ctx context.Context, request ReportRequest) (string, pkgError.Error) {
	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if request.ReportFilename == "" {
		return "", pkgError.ValidationError[ReportRequest](errors.New("Report is required"), request)
	}

	if app.Type != db.ApplicationTypeCOMPLAINT && app.Type != db.ApplicationTypeBREACH {
		return "", pkgError.ValidationError[ReportRequest](errors.New("Report can only be submitted for breaches and complaints"), request)
	}
	if app.Status != utils.ApplicationStatusEscalatedToDpp && app.Status != utils.ApplicationStatusEscalatedToCID {
		return "", pkgError.ValidationError[ReportRequest](errors.New("Investigation is not escalated to DPP"), request)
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

	err = qtx.UpdateInvestigationReport(ctx, db.UpdateInvestigationReportParams{
		ApplicationID:     app.ID,
		DppReportFilename: utils.StringToNullString(request.ReportFilename),
		DppComment:        utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	_, err = qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
		ApplicationID: app.ID,
		ApprovalLevel: 2,
		UserType:      "COMPLIANCE",
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusUnderReview,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	user, err := utils.ResolveUser(ctx)
	if err != nil {
		fmt.Println(err.Error())
		return app.TrackingNumber, nil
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

	return app.TrackingNumber, nil
}
