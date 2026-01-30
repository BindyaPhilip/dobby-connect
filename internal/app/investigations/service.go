package investigations

import (
	"context"
	"github.com/govnet-pdpo/pdpo-core-api/config"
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

	err = s.db.UpdateInvestigationReport(ctx, db.UpdateInvestigationReportParams{
		ApplicationID:     app.ID,
		DppReportFilename: utils.StringToNullString(request.ReportFilename),
		DppComment:        utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	return request.TrackingNumber, nil
}
