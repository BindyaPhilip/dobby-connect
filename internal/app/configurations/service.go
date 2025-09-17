package configurations

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
)

type ServiceImp interface {
	Classifications(ctx context.Context, request httpRequests.PagedRequest) ([]ClassificationResponse, errors.Error)
	Regulators(ctx context.Context, request httpRequests.PagedRequest) ([]RegulatorResponse, errors.Error)
	NatureOfBusiness(ctx context.Context, request httpRequests.PagedRequest) ([]NatureOfBusinessResponse, errors.Error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) Classifications(ctx context.Context, request httpRequests.PagedRequest) ([]ClassificationResponse, errors.Error) {
	data, err := s.db.ListClassifications(ctx, uuid.UUID{})
	if err != nil {
		fmt.Println(err.Error())
		return nil, errors.SQLError[any](err, nil)
	}

	response := make([]ClassificationResponse, 0)

	for _, d := range data {
		response = append(response, ClassificationResponse{
			Description: d.Description,
			Id:          d.ID,
			ParentId:    d.ParentID,
		})
	}

	return response, nil
}

func (s service) Regulators(ctx context.Context, request httpRequests.PagedRequest) ([]RegulatorResponse, errors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) NatureOfBusiness(ctx context.Context, request httpRequests.PagedRequest) ([]NatureOfBusinessResponse, errors.Error) {
	//TODO implement me
	panic("implement me")
}

func NewConfigurationsServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}
