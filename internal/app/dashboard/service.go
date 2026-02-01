package dashboard

import (
	"context"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgErrors "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
)

type DashboardServiceImp interface {
	GetReviewProgress(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetReviewProgressBreakdownRow, pkgErrors.Error)
	GetApplicationKpis(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationKpiRow, pkgErrors.Error)
	GetApplicationByStatus(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationByStatusRow, pkgErrors.Error)
	GetServiceTrends(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetServiceTrendsRow, pkgErrors.Error)
	GetQueriedApplicationsByType(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetQueriedApplicationsByTypeRow, pkgErrors.Error)
	GetCertificateStats(ctx context.Context, request httpRequests.PagedRequest) (db.GetCertificateStatsRow, pkgErrors.Error)
	GetRevenueByService(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetRevenueByServiceRow, pkgErrors.Error)
	GetRevenueTotals(ctx context.Context, request httpRequests.PagedRequest) (db.GetRevenueTotalsRow, pkgErrors.Error)
	GetReviewProgressBreakdown(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetReviewProgressBreakdownRow, pkgErrors.Error)
	GetApplicationAgeAnalysis(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationAgeAnalysisRow, pkgErrors.Error)
	GetCertificatesExpiringSoon(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetCertificatesExpiringSoonRow, pkgErrors.Error)
}

func NewDashboardServiceImpl(db *sql.SqlDB, config *config.Config) DashboardServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) GetRevenueTotals(ctx context.Context, request httpRequests.PagedRequest) (db.GetRevenueTotalsRow, pkgErrors.Error) {
	rp, err := s.db.GetRevenueTotals(ctx)
	if err != nil {
		return db.GetRevenueTotalsRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetReviewProgressBreakdown(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetReviewProgressBreakdownRow, pkgErrors.Error) {
	rp, err := s.db.GetReviewProgressBreakdown(ctx)
	if err != nil {
		return []db.GetReviewProgressBreakdownRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetApplicationAgeAnalysis(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationAgeAnalysisRow, pkgErrors.Error) {
	rp, err := s.db.GetApplicationAgeAnalysis(ctx)
	if err != nil {
		return []db.GetApplicationAgeAnalysisRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetCertificatesExpiringSoon(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetCertificatesExpiringSoonRow, pkgErrors.Error) {
	rp, err := s.db.GetCertificatesExpiringSoon(ctx)
	if err != nil {
		return []db.GetCertificatesExpiringSoonRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetRevenueByService(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetRevenueByServiceRow, pkgErrors.Error) {
	rp, err := s.db.GetRevenueByService(ctx)
	if err != nil {
		return []db.GetRevenueByServiceRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetCertificateStats(ctx context.Context, request httpRequests.PagedRequest) (db.GetCertificateStatsRow, pkgErrors.Error) {
	rp, err := s.db.GetCertificateStats(ctx)
	if err != nil {
		return db.GetCertificateStatsRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetQueriedApplicationsByType(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetQueriedApplicationsByTypeRow, pkgErrors.Error) {
	rp, err := s.db.GetQueriedApplicationsByType(ctx)
	if err != nil {
		return []db.GetQueriedApplicationsByTypeRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetServiceTrends(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetServiceTrendsRow, pkgErrors.Error) {
	rp, err := s.db.GetServiceTrends(ctx)
	if err != nil {
		return []db.GetServiceTrendsRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetReviewProgress(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetReviewProgressBreakdownRow, pkgErrors.Error) {
	rp, err := s.db.GetReviewProgressBreakdown(ctx)
	if err != nil {
		return []db.GetReviewProgressBreakdownRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetApplicationKpis(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationKpiRow, pkgErrors.Error) {
	rp, err := s.db.GetApplicationKpi(ctx)
	if err != nil {
		return []db.GetApplicationKpiRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}

func (s service) GetApplicationByStatus(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationByStatusRow, pkgErrors.Error) {
	rp, err := s.db.GetApplicationByStatus(ctx)
	if err != nil {
		return []db.GetApplicationByStatusRow{}, pkgErrors.SQLError[any](err, request)
	}
	return rp, nil
}
