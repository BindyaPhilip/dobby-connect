package payments

import (
	"context"
	sqlx "database/sql"
	"fmt"
	"github.com/google/uuid"
	"strings"
	"time"

	"github.com/jackc/pgtype"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"go.uber.org/zap"
)

type PaymentRoutine interface {
	StartRoutines()
}

type paymentRoutine struct {
	db     *sql.SqlDB
	config *config.Config
	logger *zap.Logger
}

func NewPaymentRoutine(db *sql.SqlDB, config *config.Config, logger *zap.Logger) PaymentRoutine {
	return &paymentRoutine{
		db:     db,
		config: config,
		logger: logger,
	}
}

func (p *paymentRoutine) StartRoutines() {
	for {
		time.Sleep(20 * time.Second)
		p.checkPaymentStatus()
	}
}

func (p *paymentRoutine) checkPaymentStatus() {
	ctx := context.Background()

	payments, err := p.db.FindPaymentsByStatus(ctx, db.FindPaymentsByStatusParams{
		Status: "SENT",
		Limit:  20,
	})
	if err != nil {
		p.logger.Error("Error fetching payments", zap.Error(err))
		return
	}

	for _, payment := range payments {

		err := p.processSinglePayment(ctx, payment)
		if err != nil {
			p.logger.Error("Failed to process payment",
				zap.String("payment_id", payment.ID.String()),
				zap.String("transaction_id", payment.TransactionID))
		}
	}
}
func (p *paymentRoutine) processSinglePayment(ctx context.Context, payment db.Payment) (err error) {
	tx, err := p.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-panic after rollback
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := p.db.WithTx(tx)
	billio := external.NewBillioService(p.config, p.logger)

	resp, err := billio.CheckTransactionStatus(ctx, payment.TransactionID)
	if err != nil {
		// Log the error but don't fail the payment - it will be retried
		p.logger.Error("failed to check transaction status",
			zap.Error(err),
			zap.String("transaction_id", payment.TransactionID))

		// Don't update status to PENDING if it's already PENDING
		if payment.Status != "PENDING" {
			_, uerr := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "PENDING",
				Reason: sqlx.NullString{String: fmt.Sprintf("Status check failed: %v", err), Valid: true},
				ID:     payment.ID,
			})
			if uerr != nil {
				return fmt.Errorf("failed to update payment status after check error: %w", uerr)
			}
		}
		return nil // Return nil so transaction commits
	}

	switch resp.Data.Status {
	case "SUCCESS":
		fmt.Println("HANDLING SUCCESSFUL PAYMENTS")
		err = p.handleSuccessfulPayment(ctx, qtx, payment, resp)
		if err != nil {
			fmt.Println(err.Error())
			return err
		}
	case "FAILED":
		fmt.Println("Handling failed payments")
		err = p.handleFailedPayment(ctx, qtx, payment, resp)
		if err != nil {
			return err
		}
	default:
		_, uerr := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: strings.ToUpper(resp.Data.Status),
			Reason: utils.StringToNullString(resp.Data.Message),
			ID:     payment.ID,
		})
		if uerr != nil {
			return fmt.Errorf("failed to update payment with status %s: %w", resp.Data.Status, uerr)
		}
	}
	fmt.Println("Commiting payment transactions")
	err = tx.Commit(ctx)
	if err != nil {
		fmt.Println("FAILED TO COMMIT TRANSACTION " + err.Error())
		return err
	}
	return nil
}

func (p *paymentRoutine) handleSuccessfulPayment(ctx context.Context, qtx *db.Queries, payment db.Payment, resp *external.CheckStatusResponse) error {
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
		UserID:        app.UserID.UUID,
		Data:          data,
		Level:         1,
	}); err != nil {
		return fmt.Errorf("failed creating application status: %w", err)
	}

	// Create pending actions
	if err := p.createPendingActions(ctx, qtx, app.ID); err != nil {
		return fmt.Errorf("failed creating pending actions: %w", err)
	}

	return nil
}

func (p *paymentRoutine) handleFailedPayment(ctx context.Context, qtx *db.Queries, payment db.Payment, resp *external.CheckStatusResponse) error {
	if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
		Status: "FAILED",
		Reason: utils.StringToNullString(resp.Data.Message),
		ID:     payment.ID,
	}); err != nil {
		return fmt.Errorf("failed updating payment to FAILED: %w", err)
	}

	return nil
}

func (p *paymentRoutine) createPendingActions(ctx context.Context, qtx *db.Queries, applicationID uuid.UUID) error {
	batch := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: applicationID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: applicationID, UserType: "LEGAL", ApprovalLevel: 1},
	})

	var batchErr error
	batch.Query(func(i int, actions []db.PendingAction, berr error) {
		if berr != nil {
			p.logger.Error("failed batch operation",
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
