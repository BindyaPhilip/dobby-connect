package application

import (
	"context"

	"github.com/google/uuid"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
	"github.com/pkg/errors"
)

type ApplicationServiceImpl interface {
	CreateApplication(ctx context.Context, userId uuid.NullUUID, appType db.ApplicationType, prefix string) (db.Application, error)
}

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func NewApplicationServiceImpl(db *internalSql.SqlDB, config *config.Config) ApplicationServiceImpl {
	return &service{
		db:     db,
		config: config,
	}
}

func (s *service) CreateApplication(ctx context.Context, userId uuid.NullUUID, appType db.ApplicationType, prefix string) (db.Application, error) {

	app, err := s.db.GetApplicationByUserIdStatusAndType(ctx, db.GetApplicationByUserIdStatusAndTypeParams{
		UserID: userId,
		Status: utils.ApplicationStatusDraft,
		Type:   appType,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			app, err = s.db.CreateApplication(ctx, db.CreateApplicationParams{
				Prefix: prefix,
				Type:   appType,
				Status: utils.ApplicationStatusDraft,
				UserID: userId,
			})
			if err != nil {
				return db.Application{}, err
			}
		}
	}
	return app, nil
}
