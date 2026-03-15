package payments

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	stdsql "database/sql"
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
	GeneratePRN(ctx context.Context, request PRNRequest) (GeneratePrnResponse, pkgErrors.Error)
	AlreadyPaidPrn(ctx context.Context, request AlreadyPaidPrnRequest) (AlreadyPaidPaymentResponse, pkgErrors.Error)
	MakePayment(ctx context.Context, request PaymentRequest) (PaymentResponse, pkgErrors.Error)
	CancelPayment(ctx context.Context, request CancelPaymentRequest) (CancelPaymentResponse, pkgErrors.Error)
	GetPaymentByTransactionID(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error)
	GetPaymentPRNDetails(ctx context.Context, request httpRequests.PagedRequest) (CheckPrnResponse, pkgErrors.Error)
	ListPayments(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgErrors.Error)
	GetPaymentByApplicationId(ctx context.Context, request httpRequests.PagedRequest) (interface{}, pkgErrors.Error)
	HandleSuccessfulPayment(ctx context.Context, qtx *db.Queries, app db.Application) error
	HandleFailedPayment(ctx context.Context, qtx *db.Queries, app db.Application) error
	StartBankPaymentCron(ctx context.Context, batchSize int, interval time.Duration)
}

type serviceImpl struct {
	db         *sql.SqlDB
	config     *config.Config
	uraService external.URA
	logger     *zap.Logger
}

type alreadyPaidPrnFailureDetails struct {
	Request        AlreadyPaidPrnRequest `json:"request"`
	Successful     []GeneratePrnResponse `json:"successful"`
	Failed         []GeneratePrnResponse `json:"failed"`
	TransactionId  string                `json:"transactionId"`
	RequiredAmount float64               `json:"requiredAmount"`
	ProvidedAmount float64               `json:"providedAmount"`
}

func NewPaymentServiceImpl(db *sql.SqlDB, config *config.Config, uraService external.URA, logger *zap.Logger) PaymentServiceImpl {
	return &serviceImpl{
		db:         db,
		config:     config,
		uraService: uraService,
		logger:     logger,
	}
}

func (s *serviceImpl) checkPRN(ctx context.Context, prn string) (CheckPrnResponse, error) {
	resp, err := s.uraService.GetPRNStatus(ctx, prn)
	if err != nil {
		return CheckPrnResponse{}, err
	}
	result := resp.Body.CheckPRNStatusResponse.CheckPRNStatusResult
	return CheckPrnResponse{
		Prn:               result.PRN,
		Amount:            result.AmountPaid,
		PaymentBank:       result.PaymentBank.Text,
		Status:            result.StatusCode,
		Error:             result.StatusDesc,
		TaxHeadCode:       result.TaxHeadCode,
		PaymentMode:       result.PaymentMode.Text,
		MobileNumber:      result.MobileNumber,
		TaxPayerName:      result.TaxPayerName,
		TaxPayerEmail:     result.TaxPayerEmail.Text,
		ReferenceNumber:   result.ReferenceNumber,
		TaxHeadName:       result.TaxHeadName,
		Currency:          result.Currency.Text,
		DatePaid:          result.DatePaid.Text,
		PaymentExpiryDate: result.PaymentExpiryDate,
		SearchCode:        result.SearchCode,
		StationName:       result.StationName,
		MDAName:           result.MDAName,
		VillageName:       result.VillageName.Text,
	}, nil
}
func (s *serviceImpl) GetPaymentPRNDetails(ctx context.Context, request httpRequests.PagedRequest) (CheckPrnResponse, pkgErrors.Error) {
	resp, err := s.checkPRN(ctx, request.Query.(string))
	if err != nil {
		return CheckPrnResponse{}, pkgErrors.ValidationError[any](err, request)
	}
	return resp, nil
}

func (s *serviceImpl) GeneratePRN(ctx context.Context, request PRNRequest) (GeneratePrnResponse, pkgErrors.Error) {
	bill, err := s.db.GetBillByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return GeneratePrnResponse{}, pkgErrors.SQLError[any](err, request)
	}

	prnRequest := external.PrnRequest{}
	prnRequest.TaxHead = bill.TaxHeadCode
	prnRequest.TaxPayerName = request.TaxPayerName
	prnRequest.ReferenceNo = request.TrackingNumber
	prnRequest.MobileNo = request.Msisdn
	prnRequest.AssessmentDate = time.Now().Format(time.RFC3339Nano)
	prnRequest.Email = request.Email
	prnRequest.PaymentMode = "ONLINE"
	prnRequest.SRCSystem = "URSB"
	prnRequest.PaymentType = "DT"
	prnRequest.Amount = strconv.FormatFloat(utils.NumericToFloat(bill.GrandTotal), 'f', 0, 64)
	prnResponse, err := s.uraService.GetPRN(ctx, prnRequest)
	if err != nil {
		return GeneratePrnResponse{}, pkgErrors.ValidationError[any](errors.Errorf("Failed to generate PRN %w", err), request)
	}
	return GeneratePrnResponse{
		Prn:     prnResponse.Body.GetPRNResponse.GetPRNResult.PRN,
		Message: "",
	}, nil

}

func (s *serviceImpl) AlreadyPaidPrn(ctx context.Context, request AlreadyPaidPrnRequest) (AlreadyPaidPaymentResponse, pkgErrors.Error) {
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return AlreadyPaidPaymentResponse{}, pkgErrors.SQLError[any](fmt.Errorf("failed to begin tx: %w", err), request)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		}
		err = tx.Commit(ctx)
	}()

	qtx := s.db.WithTx(tx)
	app, err := qtx.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return AlreadyPaidPaymentResponse{}, pkgErrors.SQLError[any](errors.New("Failed to find application"), request)
	}
	bill, err := qtx.GetBillByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return AlreadyPaidPaymentResponse{}, pkgErrors.SQLError[any](errors.New("Failed to find application"), request)
	}
	if bill.ApplicationStatus != utils.ApplicationStatusDraft && bill.ApplicationStatus != utils.ApplicationStatusPaymentFailed {
		return AlreadyPaidPaymentResponse{}, pkgErrors.ValidationError[any](errors.New("Application is already paid"), request)
	}
	billTotal := utils.NumericToFloat64(bill.GrandTotal)
	transactionId := strings.ToUpper(strings.Replace(uuid.New().String(), "-", "", -1))

	successful := make([]GeneratePrnResponse, 0)
	failed := make([]GeneratePrnResponse, 0)
	prnTotal := float64(0)
	for _, prn := range request.Prns {
		exists, err := qtx.ExistsPaymentByPrn(ctx, prn)
		if err != nil {
			failed = append(failed, GeneratePrnResponse{
				Prn:     prn,
				Message: err.Error(),
			})
			continue
		}
		if exists {
			failed = append(failed, GeneratePrnResponse{
				Prn:     prn,
				Message: "Prn already used",
			})
			continue
		}
		details, err := s.checkPRN(ctx, prn)
		if err != nil {
			failed = append(failed, GeneratePrnResponse{
				Prn:     prn,
				Message: "Failed to validate PRN from URA",
			})
			continue
		}

		if details.TaxHeadCode != bill.TaxHeadCode {
			failed = append(failed, GeneratePrnResponse{
				Prn:     prn,
				Message: "PRN " + prn + ": tax head code does not match application tax head code",
			})
			continue
		}
		if details.Status != "T" {
			failed = append(failed, GeneratePrnResponse{
				Prn:     prn,
				Message: "Prn is invalid, make sure it has been paid",
			})
			continue
		}

		amount, err := strconv.ParseFloat(details.Amount, 64)
		if err != nil {
			failed = append(failed, GeneratePrnResponse{
				Prn:     prn,
				Message: "Invalid PRN amount",
			})
			continue
		}
		prnTotal += amount
		_, err = qtx.CreatePayment(ctx, db.CreatePaymentParams{
			ApplicationID: bill.ApplicationID,
			Msisdn:        prn,
			Prn:           prn,
			Amount:        utils.FloatToNumeric(amount),
			TransactionID: transactionId,
			PaymentMethod: "ALREADY_PAID_PRN",
			Status:        "SUCCESS",
		})
		if err != nil {
			failed = append(failed, GeneratePrnResponse{
				Prn:     prn,
				Message: "Error creating payment",
			})
			continue
		}
		successful = append(successful, GeneratePrnResponse{
			Prn:     prn,
			Message: "Prn successful",
		})
	}
	if len(successful) == 0 && len(failed) > 0 {
		failurePayload := alreadyPaidPrnFailureDetails{
			Request:        request,
			Successful:     successful,
			Failed:         failed,
			TransactionId:  transactionId,
			RequiredAmount: billTotal,
			ProvidedAmount: prnTotal,
		}
		return AlreadyPaidPaymentResponse{
			Successful: successful,
			Failed:     failed,
		}, pkgErrors.ValidationError[any](
			fmt.Errorf("all PRNs failed validation, see failed list for details"),
			failurePayload,
		)
	}

	if prnTotal < billTotal {
		shortfall := billTotal - prnTotal
		failurePayload := alreadyPaidPrnFailureDetails{
			Request:        request,
			Successful:     successful,
			Failed:         failed,
			TransactionId:  transactionId,
			RequiredAmount: billTotal,
			ProvidedAmount: prnTotal,
		}
		return AlreadyPaidPaymentResponse{
			Successful: successful,
			Failed:     failed,
		}, pkgErrors.ValidationError[any](
			fmt.Errorf("the total amount paid (UGX %.0f) is less than the bill amount (UGX %.0f). You are short by UGX %.0f. Please provide additional PRNs to cover the remaining balance",
				prnTotal,
				billTotal,
				shortfall,
			), failurePayload,
		)
	}
	err = s.HandleSuccessfulPayment(ctx, qtx, app)
	if err != nil {
		return AlreadyPaidPaymentResponse{}, pkgErrors.SQLError[any](err, request)
	}

	return AlreadyPaidPaymentResponse{
		Successful:    successful,
		Failed:        failed,
		TransactionId: transactionId,
	}, nil
}

func (s *serviceImpl) MakePayment(ctx context.Context, request PaymentRequest) (PaymentResponse, pkgErrors.Error) {
	err := request.Validate()
	if err != nil {
		return PaymentResponse{}, pkgErrors.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return PaymentResponse{}, pkgErrors.SQLError[any](fmt.Errorf("failed to begin tx: %w", err), request)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		}
		err = tx.Commit(ctx)
	}()

	qtx := s.db.WithTx(tx)
	bill, err := qtx.GetBillByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		return PaymentResponse{}, pkgErrors.SQLError[any](errors.New("Failed to obtain bill for tracking number, first generate one"), request)
	}
	if bill.ApplicationStatus != utils.ApplicationStatusDraft && bill.ApplicationStatus != utils.ApplicationStatusPaymentFailed {
		return PaymentResponse{}, pkgErrors.ValidationError[any](errors.New("Application payment is already finalized"), request)
	}
	transactionId := strings.ToUpper(strings.Replace(uuid.New().String(), "-", "", -1))
	msisdn := request.Msisdn
	status := "INITIATED"
	if request.PaymentMethod == "MOBILE_MONEY" {
		msisdn = utils.FormatUgandanNumber(msisdn)
	}
	if request.PaymentMethod == "BANK" {
		status = "PENDING"
	}
	payment, err := qtx.CreatePayment(ctx, db.CreatePaymentParams{
		ApplicationID: bill.ApplicationID,
		Msisdn:        msisdn,
		Prn:           request.Prn,
		Amount:        bill.GrandTotal,
		TransactionID: transactionId,
		PaymentMethod: request.PaymentMethod,
		Status:        status,
	})

	if err != nil {
		return PaymentResponse{}, pkgErrors.SQLError[PaymentRequest](err, request)
	}

	if request.PaymentMethod == "BANK" {
		if _, err := qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			Status: utils.ApplicationStatusPaymentPending,
			ID:     bill.ApplicationID,
		}); err != nil {
			return PaymentResponse{}, pkgErrors.SQLError[PaymentRequest](err, request)
		}
	}

	if request.PaymentMethod == "CARD" || request.PaymentMethod == "MOBILE_MONEY" {

		billio := external.NewBillioService(s.config, s.logger)
		resp, err := billio.MakeTransactionRequest(ctx, external.TransactionRequuest{
			CustomerRef:    msisdn,
			PaymentRef:     request.Prn,
			Amount:         request.Amount,
			TransactionRef: transactionId,
			PaymentType:    request.PaymentMethod,
			RedirectURL:    request.RedirectURL,
		})
		if err != nil {
			if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				Reason: utils.StringToNullString(err.Error()),
				ID:     payment.ID,
			}); err != nil {
				return PaymentResponse{}, pkgErrors.SQLError[PaymentRequest](err, request)
			}
			return PaymentResponse{}, pkgErrors.InternalError[PaymentRequest](fmt.Errorf("failed to create payment, please try again later:%w", err), request)
		}
		if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "SENT",
			ID:     payment.ID,
		}); err != nil {
			return PaymentResponse{}, pkgErrors.SQLError[PaymentRequest](err, request)
		}

		return PaymentResponse{
			Prn:           request.Prn,
			PaymentUrl:    resp.Data.URL,
			TransactionId: transactionId,
		}, nil
	}
	return PaymentResponse{
		Prn:           request.Prn,
		TransactionId: transactionId,
	}, nil

}

func (s *serviceImpl) CancelPayment(ctx context.Context, request CancelPaymentRequest) (CancelPaymentResponse, pkgErrors.Error) {
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return CancelPaymentResponse{}, pkgErrors.SQLError[any](fmt.Errorf("failed to begin tx: %w", err), request)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		}
		err = tx.Commit(ctx)
	}()

	qtx := s.db.WithTx(tx)
	payment, err := qtx.FindPaymentByTransactionId(ctx, request.TransactionId)
	if err != nil {
		return CancelPaymentResponse{}, pkgErrors.SQLError[CancelPaymentRequest](err, request)
	}

	switch payment.Status {
	case "SUCCESS":
		return CancelPaymentResponse{}, pkgErrors.ValidationError[CancelPaymentRequest](errors.New("payment already completed"), request)
	case "FAILED":
		return CancelPaymentResponse{}, pkgErrors.ValidationError[CancelPaymentRequest](errors.New("payment already failed"), request)
	case "CANCELLED":
		return CancelPaymentResponse{
			TransactionId: request.TransactionId,
			Status:        "CANCELLED",
			Message:       "payment already cancelled",
		}, nil
	}

	if payment.Status != "INITIATED" && payment.Status != "PENDING" && payment.Status != "SENT" {
		return CancelPaymentResponse{}, pkgErrors.ValidationError[CancelPaymentRequest](errors.Errorf("payment cannot be cancelled in status %s", payment.Status), request)
	}

	if _, err = qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
		Status: "CANCELLED",
		ID:     payment.ID,
	}); err != nil {
		return CancelPaymentResponse{}, pkgErrors.SQLError[CancelPaymentRequest](err, request)
	}

	return CancelPaymentResponse{
		TransactionId: request.TransactionId,
		Status:        "CANCELLED",
		Message:       "payment cancelled successfully",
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
		"paymentMethod":    payment.PaymentMethod,
		"reason":           reason,
	}
	return result, nil
}

func (s *serviceImpl) ListPayments(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgErrors.Error) {
	pagination := httpRequests.Pagination{}

	limit := request.Limit
	page := request.Page
	if page < 1 {
		return pagination, pkgErrors.ValidationError[any](errors.New("Page should be 1 and above "), request)
	}

	if limit < 1 {
		return pagination, pkgErrors.ValidationError[any](errors.New("Limit should be 1 and above "), request)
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

	count, err := s.db.CountPayments(ctx, db.CountPaymentsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return pagination, pkgErrors.SQLError[any](err, nil)
	}

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListPayments(ctx, db.ListPaymentsParams{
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
		return pagination, pkgErrors.SQLError[any](err, nil)
	}

	res := make([]PaymentRowResponse, len(data))

	for i, item := range data {
		res[i] = PaymentRowResponse{
			Id:               item.ID,
			TrackingNumber:   item.TrackingNumber,
			ApplicationId:    item.ApplicationID,
			Msisdn:           item.Msisdn,
			Prn:              item.Prn,
			Amount:           utils.NumericToFloat(item.Amount),
			TransactionId:    item.TransactionID,
			MnoTransactionId: utils.SQLNullStringToString(item.MnoTransactionID),
			Status:           item.Status,
			PaymentMethod:    item.PaymentMethod,
			Reason:           utils.SQLNullStringToString(item.Reason),
			CreatedAt:        item.CreatedAt.Format(time.DateTime),
			UpdatedAt:        item.UpdatedAt.Format(time.DateTime),
		}
	}

	pagination.Rows = res

	return pagination, nil
}

func (s *serviceImpl) HandleSuccessfulPayment(ctx context.Context, qtx *db.Queries, app db.Application) error {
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
	if err := s.createPendingActions(ctx, qtx, app); err != nil {
		return fmt.Errorf("failed creating pending actions: %w", err)
	}

	if !app.UserID.Valid {
		return nil
	}

	userAccount, err := s.db.GetAccountByUserID(ctx, app.UserID.UUID)
	if err != nil {
		fmt.Println(fmt.Sprintf("failed getting account by user id: %s %v", app.UserID.UUID, err))
		return nil
	}

	notificationPayload := external.NotificationPayload{
		Template:  external.TemplateApplicationSubmitted,
		MessageID: nil,
		Recipients: []external.Recipient{{
			Email: userAccount.Email,
			Phone: utils.FormatUgandanNumber(userAccount.Phone),
			Name:  userAccount.Name.String,
		}},
		Data: map[string]any{
			"name":           userAccount.Name.String,
			"trackingNumber": app.TrackingNumber,
		},
	}

	notificationClient := external.NewNotificationClient(s.config.App.Notify.BaseUrl)
	notificationClient.AttemptSendingLater(notificationPayload)

	return nil
}

func (s *serviceImpl) HandleFailedPayment(ctx context.Context, qtx *db.Queries, app db.Application) error {
	if _, err := qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		Status: "PAYMENT_FAILED",
		ID:     app.ID,
	}); err != nil {
		return fmt.Errorf("failed updating application status: %w", err)
	}
	return nil
}

func (s *serviceImpl) createPendingActions(ctx context.Context, qtx *db.Queries, app db.Application) error {
	actions := []db.CreatePendingActionsBatchParams{
		{ApplicationID: app.ID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: app.ID, UserType: "LEGAL", ApprovalLevel: 1},
	}
	if app.Type == db.ApplicationTypeDOCUMENTCERTIFICATION {
		actions = []db.CreatePendingActionsBatchParams{
			{ApplicationID: app.ID, UserType: "LEGAL", ApprovalLevel: 2},
		}
	} else if app.Type == db.ApplicationTypeCOMPLIANCE {
		actions = []db.CreatePendingActionsBatchParams{
			{ApplicationID: app.ID, UserType: "TECHNICAL", ApprovalLevel: 1},
			{ApplicationID: app.ID, UserType: "LEGAL", ApprovalLevel: 1},
			{ApplicationID: app.ID, UserType: "COMPLIANCE", ApprovalLevel: 1},
		}
	}

	batch := qtx.CreatePendingActionsBatch(ctx, actions)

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


func (s *serviceImpl) handlePendingBankPayment(ctx context.Context, payment db.Payment) error {
    tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
    if err != nil {
        return err
    }
    defer func() {
        if err != nil {
            _ = tx.Rollback(ctx)
            return
        }
        err = tx.Commit(ctx)
    }()

    qtx := s.db.WithTx(tx)
    app, err := qtx.FindApplicationByID(ctx, payment.ApplicationID)
    if err != nil {
        return err
    }

    prnDetails, err := s.checkPRN(ctx, payment.Prn)
    if err != nil {
        return err
    }

    var (
        newStatus string
        reason    stdsql.NullString
    )
	switch prnDetails.Status {
	case "T":
		newStatus = "SUCCESS"
	case "F", "X":
		newStatus = "FAILED"
		reason = utils.StringToNullString("PRN status " + prnDetails.Status)
	default:
		// still pending; leave status untouched and just return so it’s retried later
		return nil
	}


    if _, err := qtx.UpdatePendingStatusIfPending(ctx, db.UpdatePendingStatusIfPendingParams{
        Status: newStatus,
        Reason: reason,
        ID:     payment.ID,
    }); err != nil {
        return err
    }

    if newStatus == "SUCCESS" {
        return s.HandleSuccessfulPayment(ctx, qtx, app)
    }
    return s.HandleFailedPayment(ctx, qtx, app)
}


func (s *serviceImpl) processPendingBankPayments(ctx context.Context, batchSize int) error {
    offset := int32(0)
    for {
        rows, err := s.db.ListPendingBankPayments(ctx, db.ListPendingBankPaymentsParams{
            Limit:  int32(batchSize),
            Offset: offset,
        })
        if err != nil {
            return fmt.Errorf("listing pending bank payments: %w", err)
        }
        if len(rows) == 0 {
            return nil
        }

        for _, row := range rows {
            payment := db.Payment{
                ID:            row.ID,
                ApplicationID: row.ApplicationID,
                Msisdn:        row.Msisdn,
                Prn:           row.Prn,
                Amount:        row.Amount,
                TransactionID: row.TransactionID,
                PaymentMethod: row.PaymentMethod,
                Status:        row.Status,
                CreatedAt:     row.CreatedAt,
            }
            if err := s.handlePendingBankPayment(ctx, payment); err != nil {
                s.logger.Error("pending bank payment failed", zap.Error(err), zap.String("payment_id", payment.ID.String()))
            }
        }

        offset += int32(len(rows))
    }
}

func (s *serviceImpl) StartBankPaymentCron(ctx context.Context, batchSize int, interval time.Duration) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            if err := s.processPendingBankPayments(ctx, batchSize); err != nil {
                s.logger.Error("bank payment cron failed", zap.Error(err))
            }
        }
    }
}



