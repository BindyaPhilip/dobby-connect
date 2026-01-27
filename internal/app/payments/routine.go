package payments

import (
	"context"
	sqlx "database/sql"
	"fmt"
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
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		}
		err = tx.Commit(ctx)
	}()

	qtx := p.db.WithTx(tx)
	billio := external.NewBillioService(p.config, p.logger)

	resp, err := billio.CheckTransactionStatus(ctx, payment.TransactionID)
	fmt.Println(resp)
	if err != nil {
		_, uerr := qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "FAILED",
			Reason: sqlx.NullString{String: err.Error(), Valid: true},
			ID:     payment.ID,
		})
		if uerr != nil {
			fmt.Println("FAILED TO UPDATE PAYMENT STATUS")
			return fmt.Errorf("failed to update FAILED status: %w", uerr)
		}
		return nil // commit handled in defer
	}
	fmt.Println("PAYMENT STATUS IS " + resp.Data.Status)
	fmt.Println(resp.Data)

	switch resp.Data.Status {
	case "SUCCESS":
		// update payment status
		if _, err = qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "SUCCESS",
			ID:     payment.ID,
		}); err != nil {
			fmt.Println("Failed to update payment successful")
			return fmt.Errorf("failed updating payment status: %w", err)
		}

		// update mno tx
		if _, err = qtx.UpdatePaymentMnoTransaction(ctx, db.UpdatePaymentMnoTransactionParams{
			MnoTransactionID: sqlx.NullString{
				String: resp.Data.ThirdPartyTransactionID.String,
				Valid:  true,
			},
			ID: payment.ID,
		}); err != nil {
			fmt.Println("FAILED TO UPDATE PAYMENT third party transaction id")
			return fmt.Errorf("failed updating mno tx: %w", err)
		}
		app, err := qtx.FindApplicationByID(ctx, payment.ApplicationID)
		if err != nil {
			return fmt.Errorf("failed updating app status: %w", err)
		}
		// update application
		if _, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			Status: "SUBMITTED",
			ID:     app.ID,
		}); err != nil {
			fmt.Println("FAILED TO UPDATE PAYMENT SUBMITTED application id")
			return fmt.Errorf("failed updating app status: %w", err)
		}

		var data pgtype.JSONB
		data.Set(nil)

		if _, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
			ApplicationID: app.ID,
			Status:        utils.ApplicationStatusSubmitted,
			Type:          "USER",
			UserID:        app.UserID.UUID,
			Data:          data,
			Level:         1,
		}); err != nil {
			return fmt.Errorf("creating application status error: %w", err)
		}

		// batch
		batch := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
			{ApplicationID: app.ID, UserType: "TECHNICAL", ApprovalLevel: 1},
			{ApplicationID: app.ID, UserType: "LEGAL", ApprovalLevel: 1},
		})

		errFound := false
		batch.Query(func(i int, actions []db.PendingAction, berr error) {
			if berr != nil {
				errFound = true
				p.logger.Error("failed batch", zap.Error(berr), zap.Int("batch_index", i))
			}
		})
		if cerr := batch.Close(); cerr != nil {
			return fmt.Errorf("failed to close batch: %w", cerr)
		}
		if errFound {
			return fmt.Errorf("one or more batch operations failed")
		}

	case "FAILED":
		if _, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			Status: "FAILED",
			ID:     payment.ApplicationID,
		}); err != nil {
			return fmt.Errorf("failed updating app status: %w", err)
		}

		if _, err = qtx.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
			Status: "FAILED",
			Reason: sqlx.NullString{String: resp.Data.Message, Valid: true},
			ID:     payment.ID,
		}); err != nil {
			fmt.Println("FAILED TO UPDATE PAYMENT FAILED")
			return fmt.Errorf("failed updating FAILED status: %w", err)
		}
	}

	return nil // commit handled in defer
}
