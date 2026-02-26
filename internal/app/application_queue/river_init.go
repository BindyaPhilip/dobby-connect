package applicationqueue

import (
	"context"
	"fmt"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

func InitRiver(
	ctx context.Context,
	cfg *config.Config,
	appDB *internalSql.SqlDB,
	docfyService external.DocfyService,
	notificationClient external.NotificationClient,
	addressService addresses.AddressServiceImpl,
) (*river.Client[pgx.Tx], error) {
	// Open a pgx/v5 pool exclusively for River's schema tables.
	v5Pool, err := pgxpool.New(ctx, cfg.Storage.DSN)
	if err != nil {
		return nil, fmt.Errorf("river: open pgx/v5 pool: %w", err)
	}

	// Run River's own database migrations (creates river_job, river_leader, etc.).
	migrator, err := rivermigrate.New(riverpgxv5.New(v5Pool), nil)
	if err != nil {
		return nil, fmt.Errorf("river: create migrator: %w", err)
	}
	if _, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return nil, fmt.Errorf("river: run migrations: %w", err)
	}

	deps := workerDeps{
		db:                 appDB,
		config:             cfg,
		docfyService:       docfyService,
		notificationClient: notificationClient,
	}

	workers := river.NewWorkers()
	river.AddWorker(workers, &NotificationOnlyWorker{workerDeps: deps})
	river.AddWorker(workers, &BreachApprovalWorker{workerDeps: deps})
	river.AddWorker(workers, &ComplaintApprovalWorker{workerDeps: deps})
	river.AddWorker(workers, &ComplianceApprovalWorker{workerDeps: deps})
	river.AddWorker(workers, &DpiaApprovalWorker{workerDeps: deps})
	river.AddWorker(workers, &RegistrationApprovalWorker{workerDeps: deps})
	river.AddWorker(workers, &AdequacyAssessmentApprovalWorker{workerDeps: deps})
	river.AddWorker(workers, &DocumentCertificationApprovalWorker{
		workerDeps:     deps,
		addressService: addressService,
	})

	client, err := river.NewClient(riverpgxv5.New(v5Pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
		},
		Workers: workers,
	})
	fmt.Println(err)
	if err != nil {
		return nil, fmt.Errorf("river: create client: %w", err)
	}
	fmt.Println(client)
	if err = client.Start(ctx); err != nil {
		return nil, fmt.Errorf("river: start client: %w", err)
	}

	return client, nil
}
