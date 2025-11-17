package adminunitcache

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/jackc/pgx/v5"
)

func CacheAdminUnit(ctx context.Context, store *sql.SqlDB, cfg *config.Config, adminUnitId uuid.UUID) error {
	adminUnitsHttpClient := external.NewAdminUnitRemoteClient(cfg.AdminUnits)
	physicalAddressExists, err := store.ExistsAdminUnitById(ctx, adminUnitId)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if !physicalAddressExists {
		remotePhysicalAddress, err := adminUnitsHttpClient.GetVillageById(adminUnitId)
		if err != nil {
			return err
		}
		for _, child := range remotePhysicalAddress.Children {
			if child.Type == "PARISH" {
				ParishID = child.ID
				Parish = child.Name
			}
			if child.Type == "SUB_COUNTY" {
				SubcountyID = child.ID
				Subcounty = child.Name
			}
			if child.Type == "CONSTITUENCY" {
				ConstituencyID = child.ID
				Constituency = child.Name
			}
			if child.Type == "COUNTY" {
				CountyID = child.ID
				County = child.Name
			}
			if child.Type == "DISTRICT" {
				DistrictID = child.ID
				District = child.Name
			}
		}
		if err != nil {
			return err
		}
	}

	physicalAddressExists, err = store.AdminUnitExistsById(ctx, adminUnitId)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if !physicalAddressExists {
		return imserrors.ApiBadRequestError{
			Message: "admin unit does not exist",
		}
	}

	return nil
}
