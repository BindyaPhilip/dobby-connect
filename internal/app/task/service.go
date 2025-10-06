package task

import (
	"context"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
)

type service struct {
	db     *internalSql.SqlDB
	config *config.Config
}

func (s service) PickTask(ctx context.Context, applicationId string) pkgError.Error {
	//TODO implement me
	panic("implement me")
}

type TaskService interface {
	PickTask(ctx context.Context, request string) pkgError.Error
}

func NewTaskServiceImpl(db *internalSql.SqlDB, config *config.Config) TaskService {
	return &service{
		db:     db,
		config: config,
	}
}
