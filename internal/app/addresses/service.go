package addresses

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
)

type AddressServiceImpl interface {
	GetAddressFromVillageID(ctx context.Context, villageID uuid.UUID) (AddressResponse, pkgError.Error)
	GetAddressStringFromVillageID(ctx context.Context, villageID uuid.UUID) (string, pkgError.Error)
}

func NewAddressServiceImpl(db *internalSql.SqlDB, config *config.Config) AddressServiceImpl {

	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) GetAddressFromVillageID(ctx context.Context, villageID uuid.UUID) (AddressResponse, pkgError.Error) {
	vID := villageID
	address := AddressResponse{}

	for {
		au, err := s.db.GetAdminUnitByID(ctx, vID)
		if err != nil {
			return AddressResponse{}, pkgError.ValidationError[any](err, nil)
		}
		if au.Type == "VILLAGE" {
			address.VillageId = au.ID.String()
			address.Village = au.Name
		}
		if au.Type == "PARISH" {
			address.ParishId = au.ID.String()
			address.Parish = au.Name
		}
		if au.Type == "SUB-COUNTY" {
			address.SubCountyId = au.ID.String()
			address.SubCounty = au.Name
		}
		if au.Type == "COUNTY" {
			address.CountyId = au.ID.String()
			address.County = au.Name
		}
		if au.Type == "DISTRICT" {
			address.DistrictId = au.ID.String()
			address.District = au.Name
		}
		if au.Type == "COUNTRY" {
			address.CountryId = au.ID.String()
			address.Country = au.Name
		}
		if !au.ParentID.Valid {
			break
		}
		vID = au.ParentID.UUID
	}
	return address, nil
}

func (s service) GetAddressStringFromVillageID(ctx context.Context, villageID uuid.UUID) (string, pkgError.Error) {
	vID := villageID
	address := make([]string, 0)

	for {
		au, err := s.db.GetAdminUnitByID(ctx, vID)
		if err != nil {
			return "", pkgError.ValidationError[any](err, nil)
		}
		address = append(address, au.Name)

		if !au.ParentID.Valid {
			break
		}
		vID = au.ParentID.UUID
	}
	return strings.Join(address, ", "), nil
}
