package adminunitcache

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
)

func CacheAdminUnit(ctx context.Context, store *sql.SqlDB, cfg *config.Config, adminUnitId uuid.UUID) error {
	adminUnitsHttpClient := external.NewAdminUnitRemoteClient(cfg.App.AdminUnits)
	physicalAddressExists, err := store.ExistsAdminUnitById(ctx, adminUnitId)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if !physicalAddressExists {
		remotePhysicalAddress, err := adminUnitsHttpClient.GetVillageById(adminUnitId)
		if err != nil {
			return err
		}
		fmt.Println(remotePhysicalAddress)
		batch := []db.CreateAdminUnitBatchParams{
			{ID: remotePhysicalAddress.ID,
				Name:     remotePhysicalAddress.Name,
				Type:     remotePhysicalAddress.Type,
				ParentID: utils.NullUUID(utils.StringToUUID(remotePhysicalAddress.ParentID))},
		}
		for _, child := range remotePhysicalAddress.Children {
			batch = append(batch, db.CreateAdminUnitBatchParams{ID: child.ID,
				Name:     child.Name,
				Type:     child.Type,
				ParentID: utils.NullUUID(utils.StringToUUID(child.ParentID))})

		}
		if err != nil {
			return err
		}

		// Check for errors during batch execution
		batchResults := store.CreateAdminUnitBatch(ctx, batch)
		var hasError bool
		batchResults.Query(func(i int, actions []db.AdminUnit, err error) {
			if err != nil {
				hasError = true
			}
		})

		// Close and check for close errors
		if err := batchResults.Close(); err != nil {
			return fmt.Errorf("failed to close batch: %w", err)
		}

		if hasError {
			return fmt.Errorf("one or more batch operations failed")
		}

	}
	physicalAddressExists, err = store.ExistsAdminUnitById(ctx, adminUnitId)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if !physicalAddressExists {
		return errors.New("admin unit does not exist")
	}

	return nil
}
