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

func FullAdminUnitResponseFromRemote(remotePhysicalAddress external.AdminUnitHttpResponse) []db.CreateAdminUnitBatchParams {

	ParishID := uuid.Nil
	Parish := ""
	SubcountyID := uuid.Nil
	Subcounty := ""
	CountyID := uuid.Nil
	County := ""
	DistrictID := uuid.Nil
	District := ""
	CountryID := uuid.Nil
	Country := ""

	for _, child := range remotePhysicalAddress.Children {
		if child.Type == "PARISH" {
			ParishID = child.ID
			Parish = child.Name
		}
		if child.Type == "SUB-COUNTY" {
			SubcountyID = child.ID
			Subcounty = child.Name
		}
		if child.Type == "COUNTY" {
			CountyID = child.ID
			County = child.Name
		}
		if child.Type == "DISTRICT" {
			DistrictID = child.ID
			District = child.Name
		}
		if child.Type == "COUNTRY" {
			CountryID = child.ID
			Country = child.Name
		}
	}

	return []db.CreateAdminUnitBatchParams{
		{ID: CountryID, Name: Country, Type: "COUNTRY", ParentID: utils.NullUUID(uuid.Nil)},
		{ID: DistrictID, Name: District, Type: "DISTRICT", ParentID: utils.NullUUID(CountryID)},
		{ID: CountyID, Name: County, Type: "COUNTY", ParentID: utils.NullUUID(DistrictID)},
		{ID: SubcountyID, Name: Subcounty, Type: "SUB-COUNTY", ParentID: utils.NullUUID(CountyID)},
		{ID: ParishID, Name: Parish, Type: "PARISH", ParentID: utils.NullUUID(SubcountyID)},
		{ID: remotePhysicalAddress.ID, Name: remotePhysicalAddress.Name, Type: "VILLAGE", ParentID: utils.NullUUID(ParishID)},
	}

}

func CacheAdminUnit(ctx context.Context, store *sql.SqlDB, cfg *config.Config, adminUnitId uuid.UUID, unitType string) error {
	adminUnitsHttpClient := external.NewAdminUnitRemoteClient(cfg.App.AdminUnits)
	physicalAddressExists, err := store.ExistsAdminUnitById(ctx, adminUnitId)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if !physicalAddressExists {
		remotePhysicalAddress, err := adminUnitsHttpClient.GetAdminUnitById(adminUnitId, unitType)
		if err != nil {
			return err
		}
		batch := FullAdminUnitResponseFromRemote(remotePhysicalAddress)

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
