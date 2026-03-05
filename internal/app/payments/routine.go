package payments

import (
	"context"
	"fmt"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"go.uber.org/zap"
)

type PaymentRoutine interface {
	StartRoutines()
	Stop() // Add stop method for graceful shutdown
}

type paymentRoutine struct {
	db             *sql.SqlDB
	config         *config.Config
	logger         *zap.Logger
	paymentService PaymentServiceImpl
	stopChan       chan struct{} // Channel for graceful shutdown
}

func NewPaymentRoutine(db *sql.SqlDB, config *config.Config, logger *zap.Logger, paymentService PaymentServiceImpl) PaymentRoutine {
	return &paymentRoutine{
		db:             db,
		config:         config,
		logger:         logger,
		paymentService: paymentService,
		stopChan:       make(chan struct{}),
	}
}

func (p *paymentRoutine) StartRoutines() {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.checkPaymentStatus()
		case <-p.stopChan:
			p.logger.Info("Payment routine stopped")
			return
		}
	}
}

func (p *paymentRoutine) Stop() {
	close(p.stopChan)
}

func (p *paymentRoutine) checkPaymentStatus() {
	// Add timeout context to prevent hanging operations
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	payments, err := p.db.FindPendingPayments(ctx, 20)
	if err != nil {
		p.logger.Error("Error fetching payments", zap.Error(err))
		return
	}

	// Process payments with timeout per payment
	for _, payment := range payments {
		// Check if routine should stop during processing
		select {
		case <-p.stopChan:
			p.logger.Info("Stopping payment processing due to shutdown")
			return
		default:
			// Continue processing
		}

		// Add per-payment timeout
		paymentCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := p.processSinglePayment(paymentCtx, payment)
		cancel()

		if err != nil {
			p.logger.Error("Failed to process payment",
				zap.String("payment_id", payment.ID.String()),
				zap.String("transaction_id", payment.TransactionID),
				zap.Error(err))
		}
	}
}

func (p *paymentRoutine) processSinglePayment(ctx context.Context, payment db.Payment) (err error) {
	tx, err := p.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			p.logger.Error("Panic recovered in payment processing",
				zap.Any("panic", r),
				zap.String("payment_id", payment.ID.String()))
			err = fmt.Errorf("panic recovered: %v", r)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := p.db.WithTx(tx)
	billio := external.NewBillioService(p.config, p.logger)

	currentPayment, err := qtx.FindPaymentByTransactionId(ctx, payment.TransactionID)
	if err != nil {
		return fmt.Errorf("failed to refresh payment: %w", err)
	}
	if currentPayment.Status == "CANCELLED" {
		return tx.Commit(ctx)
	}
	payment = currentPayment

	// Check context before making external call
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	resp, err := billio.CheckTransactionStatus(ctx, payment.TransactionID)
	if err != nil {
		p.logger.Error("Failed to check transaction status",
			zap.Error(err),
			zap.String("transaction_id", payment.TransactionID))
		return fmt.Errorf("transaction status check failed: %w", err)
	}

	app, err := qtx.FindApplicationByID(ctx, payment.ApplicationID)
	if err != nil {
		return fmt.Errorf("failed to find application: %w", err)
	}

	switch resp.Data.Status {
	case "SUCCESS":
		_, err = qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "SUCCESS",
			Reason: utils.StringToNullString(resp.Data.Message),
			ID:     payment.ID,
		})
		if err != nil {
			return fmt.Errorf("failed to update payment status: %w", err)
		}

		err = p.paymentService.HandleSuccessfulPayment(ctx, qtx, app)
		if err != nil {
			return fmt.Errorf("failed to handle successful payment: %w", err)
		}

	case "FAILED":
		_, err = qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "FAILED",
			Reason: utils.StringToNullString(resp.Data.Message),
			ID:     payment.ID,
		})
		if err != nil {
			return fmt.Errorf("failed to update payment status: %w", err)
		}

		err = p.paymentService.HandleFailedPayment(ctx, qtx, app)
		if err != nil {
			return fmt.Errorf("failed to handle failed payment: %w", err)
		}

	default:
		// For PENDING or other statuses, update and keep as PENDING
		_, err = qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "PENDING",
			Reason: utils.StringToNullString(resp.Data.Message),
			ID:     payment.ID,
		})
		if err != nil {
			return fmt.Errorf("failed to update payment with status %s: %w", resp.Data.Status, err)
		}
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
