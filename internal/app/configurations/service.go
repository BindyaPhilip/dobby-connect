package configurations

import (
	"context"
	sql2 "database/sql"
	errors2 "errors"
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
		if errors2.Is(err, sql2.ErrNoRows) {
			return make([]ClassificationResponse, 0), nil
		}
		return nil, errors.SQLError[any](err, nil)
	}

	response := make([]ClassificationResponse, 0)

	for _, d := range data {
		row := ClassificationResponse{
			Description: d.Description,
			Id:          d.ID,
			ParentId:    d.ParentID,
		}

		if d.ParentID.Valid {
			parent, err := s.resolveParent(ctx, d.ParentID.UUID)
			if err == nil {
				row.ParentDescription = &parent.Description
			} else {
				fmt.Println(err.Error())
			}
		}

		response = append(response, row)
	}

	return response, nil
}

func (s service) Regulators(ctx context.Context, request httpRequests.PagedRequest) ([]RegulatorResponse, errors.Error) {
	data, err := s.db.ListRegulators(ctx)
	if err != nil {
		if errors2.Is(err, sql2.ErrNoRows) {
			return make([]RegulatorResponse, 0), nil
		}
		return nil, errors.SQLError[any](err, nil)
	}

	response := make([]RegulatorResponse, 0)
	for _, d := range data {
		response = append(response, RegulatorResponse{
			Id:   d.ID,
			Name: d.Name,
		})
	}

	return response, nil
}

func (s service) NatureOfBusiness(ctx context.Context, request httpRequests.PagedRequest) ([]NatureOfBusinessResponse, errors.Error) {
	data, err := s.db.ListNatureOfBusinesses(ctx)
	if err != nil {
		if errors2.Is(err, sql2.ErrNoRows) {
			return make([]NatureOfBusinessResponse, 0), nil
		}

		return nil, errors.SQLError[any](err, nil)
	}

	response := make([]NatureOfBusinessResponse, 0)
	for _, d := range data {
		response = append(response, NatureOfBusinessResponse{
			Id:   d.ID,
			Name: d.Name,
		})
	}

	return response, nil
}

func (s service) resolveParent(ctx context.Context, id uuid.UUID) (ClassificationResponse, error) {
	data, err := s.db.GetClassificationById(ctx, id)
	if err != nil {
		return ClassificationResponse{}, errors.SQLError[any](err, nil)
	}

	return ClassificationResponse{
		Description: data.Description,
		Id:          data.ID,
	}, nil
}

func NewConfigurationsServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}
