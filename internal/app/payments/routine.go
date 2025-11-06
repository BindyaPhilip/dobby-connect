package payments

import (
	"context"
	sqlx "database/sql"
	"log"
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
		p.processPayments()
		p.checkPaymentStatus()
	}
}

func (p *paymentRoutine) processPayments() {
	ctx := context.Background()
	payments, err := p.db.FindPaymentsByStatus(ctx, db.FindPaymentsByStatusParams{
		Status: "PENDING",
		Limit:  20,
	})
	if err != nil {
		return
	}
	for _, payment := range payments {
		if payment.PaymentMethod == "CARD" {
			continue
		}
		billio := external.NewBillioService(p.config, p.logger)
		amount, err := utils.NumericToFloat64(payment.Amount)
		if err != nil {
			if _, err := p.db.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				Reason: sqlx.NullString{
					String: err.Error(),
					Valid:  true,
				},
				ID: payment.ID,
			}); err != nil {
				log.Print(err.Error())
				p.logger.Error("Error updating payment", zap.Any("Error", err))
				continue
			}
			continue
		}
		_, err = billio.MakeTransactionRequest(ctx, external.TransactionRequuest{
			Amount:         amount,
			CustomerRef:    payment.Msisdn,
			PaymentType:    payment.PaymentMethod,
			TransactionRef: payment.TransactionID,
			PaymentRef:     payment.Prn,
		})
		if err != nil {
			if _, err := p.db.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				Reason: sqlx.NullString{
					String: err.Error(),
					Valid:  true,
				},
				ID: payment.ID,
			}); err != nil {
				p.logger.Error("Error updating payment", zap.Any("Error", err))
				continue
			}
			continue
		}
		if _, err := p.db.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "SENT",
			ID:     payment.ID,
		}); err != nil {
			p.logger.Error("Error updating booking invoice", zap.Any("Error", err))
			continue
		}
		continue
	}
}

func (p *paymentRoutine) checkPaymentStatus() {
	ctx := context.Background()
	payments, err := p.db.FindPaymentsByStatus(ctx, db.FindPaymentsByStatusParams{
		Status: "SENT",
		Limit:  20,
	})
	if err != nil {
		return
	}
	for _, payment := range payments {
		tx, err := p.db.DB.BeginTx(ctx, utils.TxOptions())
		if err != nil {
			continue
		}

		qtx := p.db.WithTx(tx)
		billio := external.NewBillioService(p.config, p.logger)
		resp, err := billio.CheckTransactionStatus(ctx, payment.TransactionID)
		if err != nil {
			if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				Reason: sqlx.NullString{
					String: err.Error(),
					Valid:  true,
				},
				ID: payment.ID,
			}); err != nil {
				p.logger.Error("Error updating payment record", zap.Any("Error", err))
				continue
			}
			if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				ID:     payment.ID,
			}); err != nil {
				tx.Rollback(ctx)
				p.logger.Error("Error updating payment record", zap.Any("Error", err))
				continue
			}
			continue
		}
		if resp.Data.Status == "SUCCESS" {
			if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "SUCCESS",
				ID:     payment.ID,
			}); err != nil {
				tx.Rollback(ctx)
				p.logger.Error("Error updating payment record", zap.Any("Error", err))
				continue
			}
			if _, err := qtx.UpdatePaymentMnoTransaction(ctx, db.UpdatePaymentMnoTransactionParams{
				MnoTransactionID: sqlx.NullString{
					String: resp.Data.ThirdPartyTransactionID.String,
					Valid:  true,
				},
				ID: payment.ID,
			}); err != nil {
				tx.Rollback(ctx)
				p.logger.Error("Error updating payment record", zap.Any("Error", err))
				continue
			}
			if _, err := qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
				Status: "SUBMITTED",
				ID:     payment.ApplicationID,
			}); err != nil {
				tx.Rollback(ctx)
				p.logger.Error("Error updating payment record", zap.Any("Error", err))
				continue
			}

			var batchParams = []db.CreatePendingActionsBatchParams{
				{ApplicationID: payment.ApplicationID,
					UserType:      "TECHNICAL",
					ApprovalLevel: 1},
				{ApplicationID: payment.ApplicationID,
					UserType:      "TECHNICAL",
					ApprovalLevel: 2},
				{ApplicationID: payment.ApplicationID,
					UserType:      "LEGAL",
					ApprovalLevel: 1},
				{ApplicationID: payment.ApplicationID,
					UserType:      "LEGAL",
					ApprovalLevel: 2},
				{
					ApplicationID: payment.ApplicationID,
					UserType:      "DIRECTOR",
					ApprovalLevel: 1},
			}

			// Execute batch
			results := qtx.CreatePendingActionsBatch(ctx, batchParams)
			if results != nil {
				tx.Rollback(ctx)
				continue
			}
		} else if resp.Data.Status == "FAILED" {
			if _, err := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
				Status: "FAILED",
				Reason: sqlx.NullString{
					String: resp.Data.Message,
					Valid:  true,
				},
				ID: payment.ID,
			}); err != nil {
				tx.Rollback(ctx)
				p.logger.Error("Error updating payment record", zap.Any("Error", err))
				continue
			}
		}
		err = tx.Commit(ctx)
		if err != nil {
			continue
		}
	}
}
