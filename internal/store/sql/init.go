package sql

import (
	"context"

	"github.com/jackc/pgx/v4"
	"github.com/pkg/errors"

	conf "github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/logger"
	"github.com/jackc/pgx/v4/pgxpool"
	"go.uber.org/zap"
)

//type Queries struct{ *db.Queries }

type SqlDB struct {
	DB     *pgxpool.Pool
	config *conf.Config
	log    *zap.Logger
	*db.Queries
}

func InitSQL(ctx context.Context, config *conf.Config, log *zap.Logger) (out *SqlDB, err error) {
	out = &SqlDB{config: config, log: log}
	dbConfig, err := pgxpool.ParseConfig(config.Storage.DSN)
	if err != nil {
		return nil, err
	}
	if dbConfig, err = pgxpool.ParseConfig(config.Storage.DSN); err != nil {
		return
	}
	dbConfig.ConnConfig.Logger = logger.NewZapLoggerAdapter(log)
	out.DB, err = pgxpool.ConnectConfig(ctx, dbConfig)
	_, err = out.DB.Exec(ctx, "DROP SCHEMA public;")
	if err != nil {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	out.Queries = db.New(out.DB)

	return out, nil
}

func (db *SqlDB) Transaction(ctx context.Context, fn func(*SqlDB) error) (err error) {
	var tx pgx.Tx
	if tx, err = db.DB.Begin(ctx); err != nil {
		return errors.Wrap(err, "error initialising transaction")
	}
	defer tx.Rollback(ctx)
	if err = fn(SqlTxCopy(db, tx)); err != nil {
		return errors.Wrap(err, "error executing transaction")
	} else if err = tx.Commit(ctx); err != nil {
		return errors.Wrap(err, "error committing transaction")
	}
	return
}

func SqlTxCopy(_db *SqlDB, tx pgx.Tx) *SqlDB {
	return &SqlDB{Queries: _db.WithTx(tx), DB: _db.DB, config: _db.config}
}
