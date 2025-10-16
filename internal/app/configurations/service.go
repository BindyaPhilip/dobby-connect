package configurations

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgErrors "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
	errors2 "github.com/pkg/errors"
)

type ServiceImp interface {
	Classifications(ctx context.Context, request httpRequests.PagedRequest) ([]ClassificationResponse, pkgErrors.Error)
	Regulators(ctx context.Context, request httpRequests.PagedRequest) ([]RegulatorResponse, pkgErrors.Error)
	NatureOfBusiness(ctx context.Context, request httpRequests.PagedRequest) ([]NatureOfBusinessResponse, pkgErrors.Error)
	DpoTitles(ctx context.Context, request httpRequests.PagedRequest) ([]DpoTitleResponse, pkgErrors.Error)
	ProfessionalQualifications(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalQualificationResponse, pkgErrors.Error)
	ProfessionalCertifications(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalCertificationResponse, pkgErrors.Error)
	ProfessionalMemberships(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalMembershipResponse, pkgErrors.Error)
	DataCollections(ctx context.Context, request httpRequests.PagedRequest) ([]DataToBeCollectedResponse, pkgErrors.Error)
	LawsForDataCollection(ctx context.Context, request httpRequests.PagedRequest) ([]LawsForDataCollectionResponse, pkgErrors.Error)
	DataDisclosurePersonBodies(ctx context.Context, request httpRequests.PagedRequest) ([]DataDisclosurePersonBodyResponse, pkgErrors.Error)
	DataDisclosurePurposes(ctx context.Context, request httpRequests.PagedRequest) ([]DataDisclosurePurposeResponse, pkgErrors.Error)

	AddClassifications(ctx context.Context, request ClassificationsRequest) (ClassificationResponse, pkgErrors.Error)
	AddRegulators(ctx context.Context, request RegulatorRequest) (RegulatorResponse, pkgErrors.Error)
	AddNatureOfBusiness(ctx context.Context, request NatureOfBusinessRequest) (NatureOfBusinessResponse, pkgErrors.Error)
	AddDpoTitles(ctx context.Context, request DpoTitleRequest) (DpoTitleResponse, pkgErrors.Error)
	AddProfessionalQualifications(ctx context.Context, request ProfessionalQualificationRequest) (ProfessionalQualificationResponse, pkgErrors.Error)
	AddProfessionalCertifications(ctx context.Context, request ProfessionalCertificationRequest) (ProfessionalCertificationResponse, pkgErrors.Error)
	AddProfessionalMemberships(ctx context.Context, request ProfessionalMembershipRequest) (ProfessionalMembershipResponse, pkgErrors.Error)
	AddDataCollections(ctx context.Context, request DataToBeCollectedRequest) (DataToBeCollectedResponse, pkgErrors.Error)
	AddDataDisclosurePersonBodies(ctx context.Context, request DataDisclosurePersonBodyRequest) (DataDisclosurePersonBodyResponse, pkgErrors.Error)
	AddLawsForDataCollection(ctx context.Context, request LawsForDataCollectionRequest) (LawsForDataCollectionResponse, pkgErrors.Error)
	AddDataDisclosurePurposes(ctx context.Context, request DataDisclosurePurposeRequest) (DataDisclosurePurposeResponse, pkgErrors.Error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) AddClassifications(ctx context.Context, request ClassificationsRequest) (ClassificationResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddRegulators(ctx context.Context, request RegulatorRequest) (RegulatorResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddNatureOfBusiness(ctx context.Context, request NatureOfBusinessRequest) (NatureOfBusinessResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddDpoTitles(ctx context.Context, request DpoTitleRequest) (DpoTitleResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddProfessionalQualifications(ctx context.Context, request ProfessionalQualificationRequest) (ProfessionalQualificationResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddProfessionalCertifications(ctx context.Context, request ProfessionalCertificationRequest) (ProfessionalCertificationResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddProfessionalMemberships(ctx context.Context, request ProfessionalMembershipRequest) (ProfessionalMembershipResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddDataCollections(ctx context.Context, request DataToBeCollectedRequest) (DataToBeCollectedResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddDataDisclosurePersonBodies(ctx context.Context, request DataDisclosurePersonBodyRequest) (DataDisclosurePersonBodyResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddLawsForDataCollection(ctx context.Context, request LawsForDataCollectionRequest) (LawsForDataCollectionResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) AddDataDisclosurePurposes(ctx context.Context, request DataDisclosurePurposeRequest) (DataDisclosurePurposeResponse, pkgErrors.Error) {
	//TODO implement me
	panic("implement me")
}

func (s service) LawsForDataCollection(ctx context.Context, request httpRequests.PagedRequest) ([]LawsForDataCollectionResponse, pkgErrors.Error) {
	status := request.Status
	if status == "" {
		status = utils.StatusActive
	}

	data, err := s.db.ListLawForDataCollection(ctx, db.ListLawForDataCollectionParams{
		Column1: request.Search,
		Column2: status,
	})

	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return []LawsForDataCollectionResponse{}, nil
		}
	}

	response := make([]LawsForDataCollectionResponse, 0)

	for _, i := range data {

		var desc *string
		if i.Description.Valid {
			desc = &i.Description.String
		}

		response = append(response, LawsForDataCollectionResponse{
			Id:          i.ID,
			Name:        i.Name,
			Status:      i.Status,
			Description: desc,
		})
	}

	return response, nil
}

func (s service) DataCollections(ctx context.Context, request httpRequests.PagedRequest) ([]DataToBeCollectedResponse, pkgErrors.Error) {

	userType := request.Type
	if userType == "" {
		userType = "ALL"
	}

	data, err := s.db.ListDataCollections(ctx, db.ListDataCollectionsParams{
		Column1: request.Search,
		Column2: utils.StatusActive,
		Column3: userType,
	})

	response := make([]DataToBeCollectedResponse, 0)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response, nil
		}
		return response, pkgErrors.SQLError[any](err, request)
	}
	for _, item := range data {

		var desc *string
		if item.Description.Valid {
			desc = &item.Description.String
		}

		response = append(response, DataToBeCollectedResponse{
			Id:            item.ID,
			Name:          item.Name,
			SelectionType: item.SelectionType,
			Options:       item.Options,
			Description:   desc,
		})
	}

	return response, nil
}

func (s service) ProfessionalMemberships(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalMembershipResponse, pkgErrors.Error) {
	data, err := s.db.ListProfessionalMemberships(ctx, db.ListProfessionalMembershipsParams{
		Column1: request.Search,
		Column2: request.Status,
	})
	response := make([]ProfessionalMembershipResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {

		var description *string
		if item.Description.Valid {
			description = &item.Description.String
		}

		response = append(response, ProfessionalMembershipResponse{
			Id:          item.ID,
			Name:        item.Name,
			Description: description,
			Status:      item.Status,
		})
	}

	return response, nil
}

func (s service) ProfessionalCertifications(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalCertificationResponse, pkgErrors.Error) {
	data, err := s.db.ListProfessionalCertifications(ctx, db.ListProfessionalCertificationsParams{
		Column1: request.Search,
		Column2: request.Status,
	})
	response := make([]ProfessionalCertificationResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {

		var description *string
		if item.Description.Valid {
			description = &item.Description.String
		}

		response = append(response, ProfessionalCertificationResponse{
			Id:          item.ID,
			Name:        item.Name,
			Description: description,
			Status:      item.Status,
		})
	}

	return response, nil
}

func (s service) ProfessionalQualifications(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalQualificationResponse, pkgErrors.Error) {
	data, err := s.db.ListProfessionalQualifications(ctx, db.ListProfessionalQualificationsParams{
		Column1: request.Search,
		Column2: request.Status,
	})
	response := make([]ProfessionalQualificationResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {

		var description *string
		if item.Description.Valid {
			description = &item.Description.String
		}

		response = append(response, ProfessionalQualificationResponse{
			Id:          item.ID,
			Name:        item.Name,
			Description: description,
			Status:      item.Status,
		})
	}

	return response, nil
}

func (s service) DpoTitles(ctx context.Context, request httpRequests.PagedRequest) ([]DpoTitleResponse, pkgErrors.Error) {
	data, err := s.db.ListPdpoDpoTitles(ctx, request.Search)
	response := make([]DpoTitleResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {

		var description *string
		if item.Description.Valid {
			description = &item.Description.String
		}

		response = append(response, DpoTitleResponse{
			Id:          item.ID,
			Name:        item.Name,
			Description: description,
			Status:      item.Status,
		})
	}

	return response, nil
}

func (s service) Classifications(ctx context.Context, request httpRequests.PagedRequest) ([]ClassificationResponse, pkgErrors.Error) {
	data, err := s.db.ListClassifications(ctx, utils.StringToUUID(request.ParentId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]ClassificationResponse, 0), nil
		}
		return nil, pkgErrors.SQLError[any](err, nil)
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

func (s service) Regulators(ctx context.Context, request httpRequests.PagedRequest) ([]RegulatorResponse, pkgErrors.Error) {
	data, err := s.db.ListRegulators(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]RegulatorResponse, 0), nil
		}
		return nil, pkgErrors.SQLError[any](err, nil)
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

func (s service) NatureOfBusiness(ctx context.Context, request httpRequests.PagedRequest) ([]NatureOfBusinessResponse, pkgErrors.Error) {
	data, err := s.db.ListNatureOfBusinesses(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]NatureOfBusinessResponse, 0), nil
		}

		return nil, pkgErrors.SQLError[any](err, nil)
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

func (s service) DataDisclosurePersonBodies(ctx context.Context, request httpRequests.PagedRequest) ([]DataDisclosurePersonBodyResponse, pkgErrors.Error) {
	data, err := s.db.ListDataDisclosurePersonBodies(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]DataDisclosurePersonBodyResponse, 0), nil
		}

		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]DataDisclosurePersonBodyResponse, 0)
	for _, d := range data {
		response = append(response, DataDisclosurePersonBodyResponse{
			Id:   d.ID,
			Name: d.Name,
		})
	}

	return response, nil
}

func (s service) DataDisclosurePurposes(ctx context.Context, request httpRequests.PagedRequest) ([]DataDisclosurePurposeResponse, pkgErrors.Error) {
	data, err := s.db.ListDataDisclosurePurposes(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]DataDisclosurePurposeResponse, 0), nil
		}

		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]DataDisclosurePurposeResponse, 0)
	for _, d := range data {
		response = append(response, DataDisclosurePurposeResponse{
			Id:   d.ID,
			Name: d.Name,
		})
	}

	return response, nil
}

func (s service) resolveParent(ctx context.Context, id uuid.UUID) (ClassificationResponse, error) {
	data, err := s.db.GetClassificationById(ctx, id)
	if err != nil {
		return ClassificationResponse{}, pkgErrors.SQLError[any](err, nil)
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
