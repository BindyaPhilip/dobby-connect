package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
	"github.com/pkg/errors"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
)

type BillingServiceImpl interface {
	GenerateBill(ctx context.Context, request httpRequests.PagedRequest) (BillResponse, pkgError.Error)
	GeneratePublicBill(ctx context.Context, request httpRequests.PagedRequest) (BillResponse, pkgError.Error)
}

func NewBillingServiceImpl(db *internalSql.SqlDB, config *config.Config) BillingServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) GenerateBill(ctx context.Context, request httpRequests.PagedRequest) (BillResponse, pkgError.Error) {
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil {
		return BillResponse{}, pkgError.InternalError[any](
			fmt.Errorf("user not authorized: %w", err), nil,
		)
	}

	existingBill, err := s.db.GetBillByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return BillResponse{}, pkgError.ValidationError[any](err, request)
	}
	if err == nil {
		if handled, response, managedErr := s.ensureBillIsCurrent(ctx, request, existingBill); managedErr != nil {
			return BillResponse{}, managedErr
		} else if handled {
			return response, nil
		}
		// fall through to the existing cached response builder if nothing changed
		dbItems, err := s.db.GetBillItemsByBillID(ctx, existingBill.ID)
		if err != nil {
			return BillResponse{}, pkgError.SQLError[any](err, request)
		}
		items := make([]BillItemResponse, len(dbItems))
		for i, item := range dbItems {
			items[i] = BillItemResponse{
				ID:        item.ID,
				BillID:    item.BillID,
				Name:      item.Name,
				Code:      item.Code,
				Quantity:  item.Quantity,
				UnitCost:  utils.NumericToFloat64(item.UnitCost),
				Total:     utils.NumericToFloat64(item.Total),
				CreatedAt: item.CreatedAt.Format(time.DateTime),
				UpdatedAt: item.UpdatedAt.Format(time.DateTime),
			}
		}
		return BillResponse{
			ID:            existingBill.ID,
			ApplicationID: existingBill.ApplicationID,
			TaxHeadID:     existingBill.TaxHeadID,
			TaxHeadName:   existingBill.TaxHeadName,
			TaxHeadCode:   existingBill.TaxHeadCode,
			GrandTotal:    utils.NumericToFloat64(existingBill.GrandTotal),
			Currency:      existingBill.Currency,
			Items:         items,
			CreatedAt:     existingBill.CreatedAt.Format(time.DateTime),
			UpdatedAt:     existingBill.UpdatedAt.Format(time.DateTime),
		}, nil
	}

	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return BillResponse{}, pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](
			fmt.Errorf("unable to start transaction: %w", err), request,
		)
	}

	// Important: always rollback unless we explicitly commit
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		}
		// If we reach here and err != nil → rollback
		// If no panic and err == nil → we must have committed earlier
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)
	quantity := int64(1)
	hasSurCharge := false

	if app.Type == db.ApplicationTypeRENEWAL {
		lastCert, err := qtx.GetLastCertificateByUserID(ctx, user.ID())
		if err != nil {
			return BillResponse{}, pkgError.SQLError[any](err, request)
		}
		years := calculateYearsSinceExpiry(lastCert.ExpiryDate, time.Now())
		if years >= 1 {
			quantity = int64(years)
		}
	} else if app.Type == db.ApplicationTypeDOCUMENTCERTIFICATION {
		item, err := s.db.GetCertificationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return BillResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
			}
		}
		if item.CertificationType == db.CertificationTypeEXTRACTFROMREGISTRY {
			sections, err := utils.JSONBToStringSlice(utils.ByteArrayToJsonB(item.Sections.Bytes))
			if err != nil {
				sections = []string{}
			}
			quantity = int64(len(sections))
		}
	}

	// ────────────────────────────────────────────────
	// Load costs & tax head
	// ────────────────────────────────────────────────
	serviceCosts, err := qtx.GetServiceCostsByApplicationType(ctx, db.GetServiceCostsByApplicationTypeParams{
		ApplicationType: app.Type,
		HasSurcharge:    hasSurCharge,
	})
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	if len(serviceCosts) == 0 {
		return BillResponse{}, pkgError.ValidationError[any](
			fmt.Errorf("no service costs defined for application type %v", app.Type),
			request,
		)
	}

	taxHead, err := qtx.GetApplicationTaxHeadByApplicationType(ctx, app.Type)
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	// ────────────────────────────────────────────────
	// Create main bill record
	// ────────────────────────────────────────────────
	bill, err := qtx.CreateBill(ctx, db.CreateBillParams{
		ApplicationID: app.ID,
		Currency:      "UGX",
		Rate:          1,
		TaxHeadID:     taxHead.TaxHeadID,
	})
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	// ────────────────────────────────────────────────
	// Create bill items & calculate totals
	// ────────────────────────────────────────────────
	items := make([]BillItemResponse, len(serviceCosts))
	var grandTotal float64
	for i, sc := range serviceCosts {
		item, err := qtx.CreateBillItem(ctx, db.CreateBillItemParams{
			BillID:   bill.ID,
			Name:     sc.Name,
			Code:     sc.Code,
			Quantity: quantity,
			UnitCost: sc.Amount,
		})
		if err != nil {
			return BillResponse{}, pkgError.SQLError[any](err, request)
		}
		items[i] = BillItemResponse{
			ID:        item.ID,
			BillID:    item.BillID,
			Name:      item.Name,
			Code:      item.Code,
			Quantity:  item.Quantity,
			UnitCost:  utils.NumericToFloat64(item.UnitCost),
			Total:     utils.NumericToFloat64(item.Total),
			CreatedAt: item.CreatedAt.Format(time.DateTime),
			UpdatedAt: item.UpdatedAt.Format(time.DateTime),
		}

		grandTotal += float64(quantity) * utils.NumericToFloat64(sc.Amount)
	}

	// ────────────────────────────────────────────────
	// Finalize bill (update totals, status, etc.)
	// Very important step missing in original code!
	// ────────────────────────────────────────────────
	updatedBill, err := qtx.UpdateBillTotals(ctx, db.UpdateBillTotalsParams{
		ID:         bill.ID,
		GrandTotal: utils.FloatToNumeric(grandTotal),
	})
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	// ────────────────────────────────────────────────
	// Commit only if everything succeeded
	// ────────────────────────────────────────────────
	if err = tx.Commit(ctx); err != nil {
		return BillResponse{}, pkgError.SQLError[any](
			fmt.Errorf("failed to commit transaction: %w", err), request,
		)
	}

	// Success path — err is still nil here
	return BillResponse{
		ID:            updatedBill.ID,
		ApplicationID: updatedBill.ApplicationID,
		TaxHeadID:     updatedBill.TaxHeadID,
		TaxHeadName:   taxHead.TaxHeadName,
		TaxHeadCode:   taxHead.TaxHeadCode,
		GrandTotal:    utils.NumericToFloat64(updatedBill.GrandTotal),
		Currency:      updatedBill.Currency,
		Items:         items,
		CreatedAt:     updatedBill.CreatedAt.Format(time.DateTime),
		UpdatedAt:     updatedBill.UpdatedAt.Format(time.DateTime),
	}, nil
}

// calculateYearsSinceExpiry calculates full years between expiry date and today
func calculateYearsSinceExpiry(expiryDate, today time.Time) int {
	// If expiry date is in the future, return 1 year minimum
	if expiryDate.After(today) {
		return 1
	}

	years := today.Year() - expiryDate.Year()

	// Adjust if the anniversary month/day hasn't occurred this year yet
	todayMonth := today.Month()
	expiryMonth := expiryDate.Month()

	if todayMonth < expiryMonth || (todayMonth == expiryMonth && today.Day() < expiryDate.Day()) {
		years--
	}

	return years
}

// handle generation of bill from the public
func (s service) GeneratePublicBill(ctx context.Context, request httpRequests.PagedRequest) (BillResponse, pkgError.Error) {
	existingBill, err := s.db.GetBillByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return BillResponse{}, pkgError.ValidationError[any](err, request)
	}
	if err == nil {
		if handled, response, managedErr := s.ensureBillIsCurrent(ctx, request, existingBill); managedErr != nil {
			return BillResponse{}, managedErr
		} else if handled {
			return response, nil
		}
		dbItems, err := s.db.GetBillItemsByBillID(ctx, existingBill.ID)
		if err != nil {
			return BillResponse{}, pkgError.SQLError[any](err, request)
		}
		items := make([]BillItemResponse, len(dbItems))
		for i, item := range dbItems {
			items[i] = BillItemResponse{
				ID:        item.ID,
				BillID:    item.BillID,
				Name:      item.Name,
				Code:      item.Code,
				Quantity:  item.Quantity,
				UnitCost:  utils.NumericToFloat64(item.UnitCost),
				Total:     utils.NumericToFloat64(item.Total),
				CreatedAt: item.CreatedAt.Format(time.DateTime),
				UpdatedAt: item.UpdatedAt.Format(time.DateTime),
			}
		}
		return BillResponse{
			ID:            existingBill.ID,
			ApplicationID: existingBill.ApplicationID,
			TaxHeadID:     existingBill.TaxHeadID,
			TaxHeadName:   existingBill.TaxHeadName,
			TaxHeadCode:   existingBill.TaxHeadCode,
			GrandTotal:    utils.NumericToFloat64(existingBill.GrandTotal),
			Currency:      existingBill.Currency,
			Items:         items,
			CreatedAt:     existingBill.CreatedAt.Format(time.DateTime),
			UpdatedAt:     existingBill.UpdatedAt.Format(time.DateTime),
		}, nil
	}

	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return BillResponse{}, pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](
			fmt.Errorf("unable to start transaction: %w", err), request,
		)
	}

	// Important: always rollback unless we explicitly commit
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		}
		// If we reach here and err != nil → rollback
		// If no panic and err == nil → we must have committed earlier
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)
	quantity := int64(1)

	if app.Type == db.ApplicationTypeDOCUMENTCERTIFICATION {
		item, err := s.db.GetCertificationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return BillResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
			}
		}
		if item.CertificationType == db.CertificationTypeEXTRACTFROMREGISTRY {
			sections, err := utils.JSONBToStringSlice(utils.ByteArrayToJsonB(item.Sections.Bytes))
			if err != nil {
				sections = []string{}
			}
			quantity = int64(len(sections))
		}
	}

	// ────────────────────────────────────────────────
	// Load costs & tax head
	// ────────────────────────────────────────────────
	serviceCosts, err := qtx.GetServiceCostsByApplicationType(ctx, db.GetServiceCostsByApplicationTypeParams{
		ApplicationType: app.Type,
		HasSurcharge:    false,
	})
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	if len(serviceCosts) == 0 {
		return BillResponse{}, pkgError.ValidationError[any](
			fmt.Errorf("no service costs defined for application type %v", app.Type),
			request,
		)
	}

	taxHead, err := qtx.GetApplicationTaxHeadByApplicationType(ctx, app.Type)
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	// ────────────────────────────────────────────────
	// Create main bill record
	// ────────────────────────────────────────────────
	bill, err := qtx.CreateBill(ctx, db.CreateBillParams{
		ApplicationID: app.ID,
		Currency:      "UGX",
		Rate:          1,
		TaxHeadID:     taxHead.TaxHeadID,
	})
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	// ────────────────────────────────────────────────
	// Create bill items & calculate totals
	// ────────────────────────────────────────────────
	items := make([]BillItemResponse, len(serviceCosts))
	var grandTotal float64
	for i, sc := range serviceCosts {
		item, err := qtx.CreateBillItem(ctx, db.CreateBillItemParams{
			BillID:   bill.ID,
			Name:     sc.Name,
			Code:     sc.Code,
			Quantity: quantity,
			UnitCost: sc.Amount,
		})
		if err != nil {
			return BillResponse{}, pkgError.SQLError[any](err, request)
		}
		items[i] = BillItemResponse{
			ID:        item.ID,
			BillID:    item.BillID,
			Name:      item.Name,
			Code:      item.Code,
			Quantity:  item.Quantity,
			UnitCost:  utils.NumericToFloat64(item.UnitCost),
			Total:     utils.NumericToFloat64(item.Total),
			CreatedAt: item.CreatedAt.Format(time.DateTime),
			UpdatedAt: item.UpdatedAt.Format(time.DateTime),
		}

		grandTotal += float64(quantity) * utils.NumericToFloat64(sc.Amount)
	}

	// ────────────────────────────────────────────────
	// Finalize bill (update totals, status, etc.)
	// Very important step missing in original code!
	// ────────────────────────────────────────────────
	updatedBill, err := qtx.UpdateBillTotals(ctx, db.UpdateBillTotalsParams{
		ID:         bill.ID,
		GrandTotal: utils.FloatToNumeric(grandTotal),
	})
	if err != nil {
		return BillResponse{}, pkgError.SQLError[any](err, request)
	}

	// ────────────────────────────────────────────────
	// Commit only if everything succeeded
	// ────────────────────────────────────────────────
	if err = tx.Commit(ctx); err != nil {
		return BillResponse{}, pkgError.SQLError[any](
			fmt.Errorf("failed to commit transaction: %w", err), request,
		)
	}

	// Success path — err is still nil here
	return BillResponse{
		ID:            updatedBill.ID,
		ApplicationID: updatedBill.ApplicationID,
		TaxHeadID:     updatedBill.TaxHeadID,
		TaxHeadName:   taxHead.TaxHeadName,
		TaxHeadCode:   taxHead.TaxHeadCode,
		GrandTotal:    utils.NumericToFloat64(updatedBill.GrandTotal),
		Currency:      updatedBill.Currency,
		Items:         items,
		CreatedAt:     updatedBill.CreatedAt.Format(time.DateTime),
		UpdatedAt:     updatedBill.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) ensureBillIsCurrent(ctx context.Context, request httpRequests.PagedRequest, existingBill db.GetBillByTrackingNumberRow) (bool, BillResponse, pkgError.Error) {
	if existingBill.ApplicationStatus != utils.ApplicationStatusDraft &&
		existingBill.ApplicationStatus != utils.ApplicationStatusQueried &&
		existingBill.ApplicationStatus != utils.ApplicationStatusPaymentFailed {
		return false, BillResponse{}, nil
	}

	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return false, BillResponse{}, pkgError.ValidationError[any](err, request)
	}

	if app.Type != db.ApplicationTypeDOCUMENTCERTIFICATION {
		return false, BillResponse{}, nil
	}

	quantity, quantityErr := s.expectedDocumentCertificationQuantity(ctx, request.TrackingNumber)
	if quantityErr != nil {
		return false, BillResponse{}, quantityErr
	}

	items, err := s.db.GetBillItemsByBillID(ctx, existingBill.ID)
	if err != nil {
		return false, BillResponse{}, pkgError.SQLError[any](err, request)
	}

	if !needsRefresh(quantity, items) {
		return true, buildBillResponseFromExisting(existingBill, items), nil
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return false, BillResponse{}, pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	serviceCosts, err := qtx.GetServiceCostsByApplicationType(ctx, db.GetServiceCostsByApplicationTypeParams{
		ApplicationType: app.Type,
		HasSurcharge:    false,
	})
	if err != nil {
		return false, BillResponse{}, pkgError.SQLError[any](err, request)
	}

	if len(serviceCosts) == 0 {
		return false, BillResponse{}, pkgError.ValidationError[any](
			fmt.Errorf("no service costs defined for application type %v", app.Type),
			request,
		)
	}

	if err := qtx.DeleteBillItemsByBillID(ctx, existingBill.ID); err != nil {
		return false, BillResponse{}, pkgError.SQLError[any](err, request)
	}

	rebuiltItems := make([]BillItemResponse, len(serviceCosts))
	var grandTotal float64
	for i, sc := range serviceCosts {
		item, err := qtx.CreateBillItem(ctx, db.CreateBillItemParams{
			BillID:   existingBill.ID,
			Name:     sc.Name,
			Code:     sc.Code,
			Quantity: quantity,
			UnitCost: sc.Amount,
		})
		if err != nil {
			return false, BillResponse{}, pkgError.SQLError[any](err, request)
		}

		rebuiltItems[i] = BillItemResponse{
			ID:        item.ID,
			BillID:    item.BillID,
			Name:      item.Name,
			Code:      item.Code,
			Quantity:  item.Quantity,
			UnitCost:  utils.NumericToFloat64(item.UnitCost),
			Total:     utils.NumericToFloat64(item.Total),
			CreatedAt: item.CreatedAt.Format(time.DateTime),
			UpdatedAt: item.UpdatedAt.Format(time.DateTime),
		}

		grandTotal += float64(quantity) * utils.NumericToFloat64(sc.Amount)
	}

	updatedBill, err := qtx.UpdateBillTotals(ctx, db.UpdateBillTotalsParams{
		ID:         existingBill.ID,
		GrandTotal: utils.FloatToNumeric(grandTotal),
	})
	if err != nil {
		return false, BillResponse{}, pkgError.SQLError[any](err, request)
	}

	if commitErr := tx.Commit(ctx); commitErr != nil {
		return false, BillResponse{}, pkgError.SQLError[any](
			fmt.Errorf("failed to commit refreshed bill: %w", commitErr), request,
		)
	}
	tx = nil

	return true, BillResponse{
		ID:            updatedBill.ID,
		ApplicationID: updatedBill.ApplicationID,
		TaxHeadID:     existingBill.TaxHeadID,
		TaxHeadName:   existingBill.TaxHeadName,
		TaxHeadCode:   existingBill.TaxHeadCode,
		GrandTotal:    utils.NumericToFloat64(updatedBill.GrandTotal),
		Currency:      updatedBill.Currency,
		Items:         rebuiltItems,
		CreatedAt:     updatedBill.CreatedAt.Format(time.DateTime),
		UpdatedAt:     updatedBill.UpdatedAt.Format(time.DateTime),
	}, nil
}

func needsRefresh(quantity int64, items []db.BillItem) bool {
	if len(items) == 0 {
		return true
	}
	return items[0].Quantity != quantity
}

func (s service) expectedDocumentCertificationQuantity(ctx context.Context, trackingNumber string) (int64, pkgError.Error) {
	item, err := s.db.GetCertificationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
		return 0, pkgError.SQLError[any](err, nil)
	}

	if item.CertificationType != db.CertificationTypeEXTRACTFROMREGISTRY {
		return 1, nil
	}

	if len(item.Sections.Bytes) == 0 {
		return 0, nil
	}

	sections, err := utils.JSONBToStringSlice(utils.ByteArrayToJsonB(item.Sections.Bytes))
	if err != nil {
		return 0, pkgError.SQLError[any](err, nil)
	}
	return int64(len(sections)), nil
}

func buildBillResponseFromExisting(existingBill db.GetBillByTrackingNumberRow, items []db.BillItem) BillResponse {
	itemResponses := make([]BillItemResponse, len(items))
	for i, item := range items {
		itemResponses[i] = BillItemResponse{
			ID:        item.ID,
			BillID:    item.BillID,
			Name:      item.Name,
			Code:      item.Code,
			Quantity:  item.Quantity,
			UnitCost:  utils.NumericToFloat64(item.UnitCost),
			Total:     utils.NumericToFloat64(item.Total),
			CreatedAt: item.CreatedAt.Format(time.DateTime),
			UpdatedAt: item.UpdatedAt.Format(time.DateTime),
		}
	}

	return BillResponse{
		ID:            existingBill.ID,
		ApplicationID: existingBill.ApplicationID,
		TaxHeadID:     existingBill.TaxHeadID,
		TaxHeadName:   existingBill.TaxHeadName,
		TaxHeadCode:   existingBill.TaxHeadCode,
		GrandTotal:    utils.NumericToFloat64(existingBill.GrandTotal),
		Currency:      existingBill.Currency,
		Items:         itemResponses,
		CreatedAt:     existingBill.CreatedAt.Format(time.DateTime),
		UpdatedAt:     existingBill.UpdatedAt.Format(time.DateTime),
	}
}
