package payments

import (
	"context"
	sqlx "database/sql"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgtype"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgErrors "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

type PaymentServiceImpl interface {
	GeneratePRN(ctx context.Context, request PRNRequest) (external.PrnResponse, pkgErrors.Error)
	MakePayment(ctx context.Context, request PaymentRequest) (PaymentResponse, pkgErrors.Error)
	GetPaymentByTransactionID(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error)
	GetPaymentPRNDetails(ctx context.Context, request httpRequests.PagedRequest) (external.PrnResponse, pkgErrors.Error)
	ListPayments(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgErrors.Error)
	GetPaymentByApplicationId(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error)
	HandleFailedPayment(ctx context.Context, qtx *db.Queries, payment db.Payment, resp *external.CheckStatusResponse) error
	HandleSuccessfulPayment(ctx context.Context, qtx *db.Queries, payment db.Payment, resp *external.CheckStatusResponse) error
}

type serviceImpl struct {
	db         *sql.SqlDB
	config     *config.Config
	uraService external.URAService
	logger     *zap.Logger
}

func NewPaymentServiceImpl(db *sql.SqlDB, config *config.Config, uraService external.URAService, logger *zap.Logger) PaymentServiceImpl {
	return &serviceImpl{
		db:         db,
		config:     config,
		uraService: uraService,
		logger:     logger,
	}
}

func (s *serviceImpl) GetPaymentPRNDetails(ctx context.Context, request httpRequests.PagedRequest) (external.PrnResponse, pkgErrors.Error) {
	resp, err := s.uraService.GetPrnDetails(ctx, request.Query.(string))
	if err != nil {
		return external.PrnResponse{}, pkgErrors.InternalError[any](err, request)
	}
	return resp, nil
}

func (s *serviceImpl) GeneratePRN(ctx context.Context, request PRNRequest) (external.PrnResponse, pkgErrors.Error) {
	prnRequest := external.PrnRequest{}
	prnRequest.TaxHead = "URSB73"
	prnRequest.TaxPayerName = request.TaxPayerName
	prnRequest.ReferenceNo = request.TrackingNumber
	prnRequest.MobileNo = request.Msisdn
	prnRequest.AssessmentDate = time.Now().Format(time.RFC3339Nano)
	prnRequest.Email = request.Email
	prnRequest.PaymentMode = "ONLINE"
	prnRequest.SRCSystem = "URSB"
	prnRequest.PaymentType = "DT"
	prnRequest.Amount = strconv.FormatFloat(request.Amount, 'f', 0, 64)
	prnResponse, err := s.uraService.GeneratePRN(ctx, prnRequest)
	if err != nil {
		return external.PrnResponse{}, pkgErrors.ValidationError[any](errors.Errorf("Failed to generate PRN %w", err), request)
	}
	return prnResponse, nil
}

func (s *serviceImpl) MakePayment(ctx context.Context, request PaymentRequest) (PaymentResponse, pkgErrors.Error) {
	err := request.Validate()
	if err != nil {
		return PaymentResponse{}, pkgErrors.ValidationError[any](err, request)
	}
	exists, err := s.db.ExistsPaymentByPrn(ctx, request.Prns[0])
	if err != nil {
		return PaymentResponse{}, pkgErrors.SQLError[any](err, request)
	}
	if exists {
		return PaymentResponse{}, pkgErrors.ValidationError[any](errors.New("PRN is already applied"), request)
	}
	if err != nil {
		return PaymentResponse{}, pkgErrors.ValidationError[any](err, request)
	}
	amount := utils.FloatToNumeric(request.Amount)
	app, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return PaymentResponse{}, pkgErrors.SQLError[any](errors.New("Failed to find application"), request)
	}
	transactionId := strings.ToUpper(strings.Replace(uuid.New().String(), "-", "", -1))
	if request.PaymentMethod == "ALREADY_PAID_PRN" {

		details, err := s.uraService.GetPrnDetails(ctx, request.Prns[0])
		if err != nil {
			return PaymentResponse{}, pkgErrors.ValidationError[any](err, request)
		}
		if details.Status != "T" {
			return PaymentResponse{}, pkgErrors.ValidationError[any](errors.New("PRN NOT PAID"), request)
		}

		paymentRecord := db.CreatePaymentParams{
			ApplicationID:  app.ID,
			Msisdn:         request.Msisdn,
			Prn:            request.Prns[0],
			Amount:         amount,
			TransactionID:  transactionId,
			PaymentMethod:  request.PaymentMethod,
			Status:         "SUCCESS",
			TrackingNumber: request.TrackingNumber,
		}
		payment, err := s.db.CreatePayment(ctx, paymentRecord)
		if err != nil {
			return PaymentResponse{
				Prn: payment.Prn,
			}, pkgErrors.SQLError[PaymentRequest](err, request)
		}
		return PaymentResponse{
			Prn:           payment.Prn,
			TransactionId: transactionId,
		}, nil
	}

	if err != nil {
		return PaymentResponse{}, pkgErrors.ValidationError[any](errors.Errorf("Failed to generate PRN %w", err), request)
	}

	payment, err := s.db.CreatePayment(ctx, db.CreatePaymentParams{
		ApplicationID:  app.ID,
		Msisdn:         request.Msisdn,
		Prn:            request.Prns[0],
		Amount:         amount,
		TransactionID:  transactionId,
		PaymentMethod:  request.PaymentMethod,
		Status:         "INITIATED",
		TrackingNumber: request.TrackingNumber,
	})
	if err != nil {
		return PaymentResponse{}, pkgErrors.SQLError[PaymentRequest](err, request)
	}
	if request.PaymentMethod == "CARD" || request.PaymentMethod == "MOBILE_MONEY" {
		billio := external.NewBillioService(s.config, s.logger)
		resp, err := billio.MakeTransactionRequest(ctx, external.TransactionRequuest{
			CustomerRef:    request.Msisdn,
			PaymentRef:     request.Prns[0],
			Amount:         request.Amount,
			TransactionRef: transactionId,
			PaymentType:    request.PaymentMethod,
			RedirectURL:    request.RedirectURL,
		})
		if err != nil {
			if _, err := s.db.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				Reason: utils.StringToNullString(err.Error()),
				ID:     payment.ID,
			}); err != nil {
				return PaymentResponse{}, pkgErrors.SQLError[PaymentRequest](err, request)
			}
			return PaymentResponse{}, pkgErrors.InternalError[PaymentRequest](fmt.Errorf("failed to create payment link, please try again later:%w", err), request)
		}
		if _, err := s.db.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "SENT",
			ID:     payment.ID,
		}); err != nil {
			return PaymentResponse{}, pkgErrors.SQLError[PaymentRequest](err, request)
		}
		return PaymentResponse{
			Prn:           request.Prns[0],
			PaymentUrl:    resp.Data.URL,
			TransactionId: transactionId,
		}, nil
	}
	return PaymentResponse{
		Prn:           request.Prns[0],
		TransactionId: transactionId,
	}, nil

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

func (s *serviceImpl) HandleSuccessfulPayment(ctx context.Context, qtx *db.Queries, payment db.Payment, resp *external.CheckStatusResponse) error {
	// Update payment status in a single transaction
	if _, err := qtx.UpdatePaymentStatusAndMnoTx(ctx, db.UpdatePaymentStatusAndMnoTxParams{
		Status: "SUCCESS",
		MnoTransactionID: sqlx.NullString{
			String: resp.Data.ThirdPartyTransactionID.String,
			Valid:  resp.Data.ThirdPartyTransactionID.Valid,
		},
		ID: payment.ID,
	}); err != nil {
		return fmt.Errorf("failed updating payment to SUCCESS: %w", err)
	}

	// Get application
	app, err := qtx.FindApplicationByID(ctx, payment.ApplicationID)
	if err != nil {
		return fmt.Errorf("failed to find application: %w", err)
	}

	// Update application status
	if _, err := qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		Status: "SUBMITTED",
		ID:     app.ID,
	}); err != nil {
		return fmt.Errorf("failed updating application status: %w", err)
	}

	// Create application status
	var data pgtype.JSONB
	if err := data.Set(nil); err != nil {
		return fmt.Errorf("failed to set JSONB data: %w", err)
	}

	if _, err := qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusSubmitted,
		Type:          "USER",
		UserID:        app.UserID,
		Data:          data,
		Level:         1,
	}); err != nil {
		return fmt.Errorf("failed creating application status: %w", err)
	}

	// Create pending actions
	if err := s.createPendingActions(ctx, qtx, app.ID); err != nil {
		return fmt.Errorf("failed creating pending actions: %w", err)
	}

	return nil
}

func (s *serviceImpl) HandleFailedPayment(ctx context.Context, qtx *db.Queries, payment db.Payment, resp *external.CheckStatusResponse) error {
	if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
		Status: "FAILED",
		Reason: utils.StringToNullString(resp.Data.Message),
		ID:     payment.ID,
	}); err != nil {
		return fmt.Errorf("failed updating payment to FAILED: %w", err)
	}

	return nil
}

func (s *serviceImpl) createPendingActions(ctx context.Context, qtx *db.Queries, applicationID uuid.UUID) error {
	batch := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: applicationID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: applicationID, UserType: "LEGAL", ApprovalLevel: 1},
	})

	var batchErr error
	batch.Query(func(i int, actions []db.PendingAction, berr error) {
		if berr != nil {
			fmt.Println("failed batch operation",
				zap.Error(berr),
				zap.Int("batch_index", i))
			batchErr = berr
		}
	})

	if err := batch.Close(); err != nil {
		return fmt.Errorf("failed to close batch: %w", err)
	}

	if batchErr != nil {
		return fmt.Errorf("batch operation failed: %w", batchErr)
	}

	return nil
}
