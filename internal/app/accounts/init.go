package accounts

import (
	"context"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/config"
	"github.com/pkg/errors"
)

var (
	env                     = config.Env.Helper("REGISTRATION")
	BUSINESS_ACCOUNT_REALM  = env.GetString("BUSINESS_ACCOUNT_REALM", "BUSINESS")
	BUSINESS_ACCOUNT_ENTITY = env.GetString("BUSINESS_ACCOUNT_ENTITY", "ORGANISATION")
	BUSINESS_ACCOUNT_NAME   = env.GetString("BUSINESS_ACCOUNT_NAME", "Business")
	BUSINESS_ACCOUNT_ID     = env.Get("BUSINESS_ACCOUNT_ID", uuid.Nil).UUID()
)

func initBusinessAccount(dbx *db.Queries, ctx context.Context) (err error) {
	var ids []uuid.UUID
	if BUSINESS_ACCOUNT_ID != uuid.Nil {
		return
	} else if ids, err = dbx.FindAuthAccountID(ctx, db.FindAuthAccountIDParams{
		Realm: BUSINESS_ACCOUNT_REALM, Entity: utils.StringToNullString(BUSINESS_ACCOUNT_ENTITY), Name: BUSINESS_ACCOUNT_NAME,
	}); err != nil || len(ids) == 0 {
		return errors.Wrapf(err, "failed to fetch business auth account")
	} else if len(ids) > 1 {
		return errors.Errorf("the parameters matched several business accounts")
	}
	BUSINESS_ACCOUNT_ID = ids[0]
	return
}
