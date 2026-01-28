package payments

import (
	"context"
	sqlx "database/sql"
	"fmt"
	"strings"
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
}

type paymentRoutine struct {
	db             *sql.SqlDB
	config         *config.Config
	logger         *zap.Logger
	paymentService PaymentServiceImpl
}

func NewPaymentRoutine(db *sql.SqlDB, config *config.Config, logger *zap.Logger, paymentService PaymentServiceImpl) PaymentRoutine {
	return &paymentRoutine{
		db:             db,
		config:         config,
		logger:         logger,
		paymentService: paymentService,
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
		err = p.paymentService.HandleSuccessfulPayment(ctx, qtx, payment, resp)
		if err != nil {
			fmt.Println(err.Error())
			return err
		}
	case "FAILED":
		err = p.paymentService.HandleFailedPayment(ctx, qtx, payment, resp)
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
	err = tx.Commit(ctx)
	if err != nil {
		return err
	}
	return nil
}
