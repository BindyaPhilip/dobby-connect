package dashboard

//
//
//import (
//"context"
//"github.com/govnet-pdpo/pdpo-core-api/config"
//"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
//"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
//pkgErrors "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
//"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
//
//)
//
//type ServiceImp interface {
//	GetReviewProgress(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetReviewProgressBreakdownRow, pkgErrors.Error)
//	GetApplicationKpis(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationKpiRow, pkgErrors.Error)
//}
//
//func NewConfigurationsServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
//	return &service{
//		db:     db,
//		config: config,
//	}
//}
//
//type service struct {
//	db     *sql.SqlDB
//	config *config.Config
//}
//
//func (s service) GetReviewProgress(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetReviewProgressBreakdownRow, pkgErrors.Error) {
//	rp, err := s.db.GetReviewProgressBreakdown(ctx)
//	if err != nil{
//		return []db.GetReviewProgressBreakdownRow{}, pkgErrors.SQLError[any](err, request)
//	}
//	return rp, nil
//}
//
//
//func (s service) GetApplicationKpis(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationKpiRow, pkgErrors.Error) {
//	rp, err := s.db.GetApplicationKpi(ctx)
//	if err != nil{
//		return []db.GetApplicationKpiRow{}, pkgErrors.SQLError[any](err, request)
//	}
//	return rp, nil
//}
//func (s service) GetApplicationKpis(ctx context.Context, request httpRequests.PagedRequest) ([]db.GetApplicationKpiRow, pkgErrors.Error) {
//	rp, err := s.db.Get(ctx)
//	if err != nil{
//		return []db.GetApplicationKpiRow{}, pkgErrors.SQLError[any](err, request)
//	}
//	return rp, nil
//}
//
