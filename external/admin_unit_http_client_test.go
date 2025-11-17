package external_test

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/govnet-trade/ims/config"
	"github.com/govnet-trade/ims/external/clients"

	_ "github.com/joho/godotenv/autoload"
)

func TestCanFetchAddressViaHttp(t *testing.T) {

	if os.Getenv("ADMIN_UNIT_SERVICE_BASE_URL") == "" {
		t.Skip("skipping test, missing ADMIN_UNIT_BASE_URL")
		return
	}
	cfg := config.AdminUnitClientConfig{
		BaseUrl: os.Getenv("ADMIN_UNIT_SERVICE_BASE_URL"),
		ApiKey:  os.Getenv("ADMIN_UNIT_SERVICE_API_KEY"),
	}

	if cfg.BaseUrl == "" {
		t.Skip("skipping test, missing ADMIN_UNIT_BASE_URL")
		return
	}

	client := clients.NewAdminUnitRemoteClient(cfg)

	id := uuid.MustParse("7e7ea91c-e7b9-421f-b8ce-cbd4c1f45967")

	res, err := client.GetVillageById(id)
	if err != nil {
		t.Errorf("error : %v", err)
	}
	if res.Name == "" {
		t.Errorf("admin unit name is empty")
	}

}
