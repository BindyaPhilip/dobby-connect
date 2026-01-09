package payments

import (
	"context"
	sqlDb "database/sql"
	"fmt"
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgErrors "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"go.uber.org/zap"
	"math"
	"strconv"
	"strings"
	"time"
)

type PaymentServiceImpl interface {
	GeneratePaymentPRN(ctx context.Context, request PRNRequest) (interface{}, pkgErrors.Error)
	MakePayment(ctx context.Context, request PaymentRequest) (interface{}, pkgErrors.Error)
	GetPaymentByTransactionID(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error)
	GetPaymentPRNStatus(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error)
	ListPayments(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgErrors.Error)
	GetPaymentByApplicationId(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error)
}

type serviceImpl struct {
	db     *sql.SqlDB
	config *config.Config
	logger *zap.Logger
}

func NewPaymentServiceImpl(db *sql.SqlDB, config *config.Config, logger *zap.Logger) PaymentServiceImpl {
	return &serviceImpl{
		db:     db,
		config: config,
		logger: logger,
	}
}

func (s *serviceImpl) GeneratePaymentPRN(ctx context.Context, request PRNRequest) (interface{}, pkgErrors.Error) {
	uraService := external.NewURAClient(s.config, s.logger)
	transactionId := uuid.New().String()
	amt := strconv.FormatFloat(request.Amount, 'f', -1, 64)
	resp, err := uraService.GetPRN(request.TaxHead, amt, transactionId, request.Msisdn)
	if err != nil {
		return nil, pkgErrors.InternalError[PRNRequest](err, request)
	}
	return map[string]interface{}{
		"prn": resp.Body.GetPRNResponse.GetPRNResult.PRN,
	}, nil
}

func (s *serviceImpl) GetPaymentPRNStatus(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error) {
	uraService := external.NewURAClient(s.config, s.logger)
	resp, err := uraService.GetPRNStatus(request.Query.(string))
	if err != nil {
		return nil, pkgErrors.InternalError[PRNRequest](err, request)
	}
	return resp, nil
}

func (s *serviceImpl) MakePayment(ctx context.Context, request PaymentRequest) (interface{}, pkgErrors.Error) {
	applicationId, err := uuid.Parse(request.ApplicationID)
	if err != nil {
		return nil, pkgErrors.InternalError[PaymentRequest](err, request)
	}
	if request.PaymentMethod == "VISA" || request.PaymentMethod == "MASTERCARD" {
		if len(request.RedirectURL) <= 0 {
			return nil, pkgErrors.ValidationError[PaymentRequest](fmt.Errorf("missing required redirect url"), request)
		}
		amount := utils.FloatToNumeric(request.Amount)
		transactionId := strings.ToUpper(strings.Replace(uuid.New().String(), "-", "", -1))
		paymentRecord := db.CreatePaymentParams{
			ApplicationID:  applicationId,
			Msisdn:         request.Msisdn,
			Prn:            request.PRN,
			Amount:         amount,
			TransactionID:  transactionId,
			PaymentMethod:  "CARD",
			Status:         "PENDING",
			TrackingNumber: request.TrackingNumber,
		}
		payment, err := s.db.CreatePayment(ctx, paymentRecord)
		if err != nil {
			return nil, pkgErrors.SQLError[PaymentRequest](err, request)
		}
		billio := external.NewBillioService(s.config, s.logger)
		resp, err := billio.MakeTransactionRequest(ctx, external.TransactionRequuest{
			CustomerRef:    request.Msisdn,
			PaymentRef:     request.PRN,
			Amount:         request.Amount,
			TransactionRef: transactionId,
			PaymentType:    "CARD",
			RedirectURL:    request.RedirectURL,
		})
		if err != nil {
			if _, err := s.db.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				Reason: sqlDb.NullString{
					String: err.Error(),
					Valid:  true,
				},
				ID: payment.ID,
			}); err != nil {
				return nil, pkgErrors.SQLError[PaymentRequest](err, request)
			}
			return nil, pkgErrors.InternalError[PaymentRequest](fmt.Errorf("failed to create payment link, please try again later:%w", err), request)
		}
		if _, err := s.db.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			Status: "PENDING",
			ID:     payment.ApplicationID,
		}); err != nil {
			return nil, pkgErrors.InternalError[PaymentRequest](fmt.Errorf("error updating payment record"), request)
		}
		if _, err := s.db.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "SENT",
			ID:     payment.ID,
		}); err != nil {
			return nil, pkgErrors.SQLError[PaymentRequest](err, request)
		}
		return map[string]interface{}{
			"paymentURL": resp.Data.URL,
		}, nil
	}
	amount := utils.FloatToNumeric(request.Amount)
	transactionId := fmt.Sprintf("TX%s", strconv.Itoa(int(time.Now().Unix())))
	paymentRecord := db.CreatePaymentParams{
		ApplicationID:  applicationId,
		Msisdn:         request.Msisdn,
		Prn:            request.PRN,
		Amount:         amount,
		TransactionID:  transactionId,
		PaymentMethod:  request.PaymentMethod,
		Status:         "PENDING",
		TrackingNumber: request.TrackingNumber,
	}
	if _, err := s.db.CreatePayment(ctx, paymentRecord); err != nil {
		return nil, pkgErrors.SQLError[PaymentRequest](err, request)
	}
	if _, err := s.db.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		Status: "PENDING",
		ID:     paymentRecord.ApplicationID,
	}); err != nil {
		return nil, pkgErrors.InternalError[PaymentRequest](fmt.Errorf("error updating payment record"), request)
	}
	return paymentRecord, nil
}

func (s *serviceImpl) GetPaymentByTransactionID(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error) {
	payment, err := s.db.FindPaymentByTransactionId(ctx, request.Query.(string))
	if err != nil {
		return nil, pkgErrors.SQLError[PaymentRequest](err, request)
	}
	amount := utils.NumericToFloat(payment.Amount)
	reason := payment.Reason.String
	mnoTransactionId := payment.MnoTransactionID.String
	result := map[string]interface{}{
		"id":               payment.ID,
		"applicationId":    payment.ApplicationID,
		"msisdn":           payment.Msisdn,
		"prn":              payment.Prn,
		"amount":           amount,
		"transactionId":    payment.TransactionID,
		"mnoTransactionId": mnoTransactionId,
		"status":           payment.Status,
		"createdAt":        payment.CreatedAt,
		"updatedAt":        payment.UpdatedAt,
		"trackingNumber":   payment.TrackingNumber,
		"paymentMethod":    payment.PaymentMethod,
		"reason":           reason,
	}
	return result, nil
}

func (s *serviceImpl) GetPaymentByApplicationId(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error) {
	applicationId, _ := uuid.Parse(request.Query.(string))
	payment, err := s.db.FindPaymentByApplicationId(ctx, applicationId)
	if err != nil {
		return nil, pkgErrors.SQLError[PaymentRequest](err, request)
	}
	amount := utils.NumericToFloat(payment.Amount)
	reason := payment.Reason.String
	mnoTransactionId := payment.MnoTransactionID.String
	result := map[string]interface{}{
		"id":               payment.ID,
		"applicationId":    payment.ApplicationID,
		"msisdn":           payment.Msisdn,
		"prn":              payment.Prn,
		"amount":           amount,
		"transactionId":    payment.TransactionID,
		"mnoTransactionId": mnoTransactionId,
		"status":           payment.Status,
		"createdAt":        payment.CreatedAt,
		"updatedAt":        payment.UpdatedAt,
		"trackingNumber":   payment.TrackingNumber,
		"paymentMethod":    payment.PaymentMethod,
		"reason":           reason,
	}
	return result, nil
}

func (s *serviceImpl) ListPayments(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgErrors.Error) {
	var totalRows int64
	//var nextPage int32
	var limit int32
	var offset int32
	var pagination httpRequests.Pagination

	if request.Limit <= 0 {
		limit = 15
	} else {
		limit = request.Limit
	}
	offset = (request.Page - 1) * limit
	payments, err := s.db.ListPayments(ctx, db.ListPaymentsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return pagination, pkgErrors.SQLError[httpRequests.PagedRequest](err, request)
	}
	totalRows = int64(len(payments))

	totalPages := int(math.Ceil(float64(totalRows) / float64(limit)))
	//if totalPages > int(request.Page) {
	//	nextPage = request.Page + 1
	//}
	var results []map[string]interface{}
	for _, payment := range payments {
		amount := utils.NumericToFloat(payment.Amount)
		reason := payment.Reason.String
		mnoTransactionId := payment.MnoTransactionID.String
		results = append(results, map[string]interface{}{
			"id":               payment.ID,
			"applicationId":    payment.ApplicationID,
			"msisdn":           payment.Msisdn,
			"prn":              payment.Prn,
			"amount":           amount,
			"transactionId":    payment.TransactionID,
			"mnoTransactionId": mnoTransactionId,
			"status":           payment.Status,
			"createdAt":        payment.CreatedAt,
			"updatedAt":        payment.UpdatedAt,
			"trackingNumber":   payment.TrackingNumber,
			"paymentMethod":    payment.PaymentMethod,
			"reason":           reason,
		})
	}
	pagination.Rows = results
	pagination.Limit = int(limit)
	pagination.TotalRows = totalRows
	pagination.TotalPages = totalPages
	pagination.Page = int(request.Page)

	return pagination, nil
}
