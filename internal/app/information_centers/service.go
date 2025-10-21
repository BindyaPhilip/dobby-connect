package information_centers

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgErrors "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/pkg/errors"
)

type ServiceImp interface {
	GetCategories(ctx context.Context, request httpRequests.PagedRequest) ([]CategoryResponse, pkgErrors.Error)
	GetResources(ctx context.Context, request ResourcePagedRequest) (httpRequests.Pagination, pkgErrors.Error)

	SaveCategory(ctx context.Context, request CategoryRequest) (CategoryResponse, pkgErrors.Error)
	SaveResource(ctx context.Context, request ResourceRequest) (ResourceResponse, pkgErrors.Error)
	GetPublicResources(ctx context.Context, req ResourcePagedRequest) (httpRequests.Pagination, pkgErrors.Error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) GetPublicResources(ctx context.Context, req ResourcePagedRequest) (httpRequests.Pagination, pkgErrors.Error) {
	req.IsPublished = true
	return s.GetResources(ctx, req)
}

func (s service) GetCategories(ctx context.Context, request httpRequests.PagedRequest) ([]CategoryResponse, pkgErrors.Error) {
	dbCategories, err := s.db.ListInformationCenterCategories(ctx)
	if err != nil {
		return nil, pkgErrors.SQLError[any](err, request)
	}
	categories := make([]CategoryResponse, 0)
	for _, category := range dbCategories {
		categories = append(categories, CategoryResponse{
			Id:            category.ID,
			Name:          category.Name,
			Icon:          category.Icon,
			ResourceCount: category.ResourceCount,
		})
	}
	return categories, nil

}

func (s service) GetResources(ctx context.Context, request ResourcePagedRequest) (httpRequests.Pagination, pkgErrors.Error) {

	pagination := httpRequests.Pagination{}

	limit := request.Limit
	page := request.Page
	if page < 1 {
		return pagination, pkgErrors.ValidationError[any](errors.New("Page should be 1 and above "), request)
	}

	if limit < 1 {
		return pagination, pkgErrors.ValidationError[any](errors.New("Limit should be 1 and above "), request)
	}

	pagination.Page = int(page)
	pagination.Limit = int(limit)
	hasType := request.Type != ""
	var resourceType db.InformationCenterResourceType
	if hasType {
		resourceType = db.InformationCenterResourceType(request.Type)
	} else {
		// Use any valid value as placeholder when not filtering by type
		// This value won't be used since hasType=false
		resourceType = db.InformationCenterResourceTypePDF
	}

	count, err := s.db.CountInformationCenterResources(ctx, db.CountInformationCenterResourcesParams{
		HasSearch:     request.Search != "",
		Search:        request.Search,
		HasType:       hasType,
		Type:          resourceType,
		HasCategoryID: request.CategoryId != "",
		CategoryID:    utils.StringToUUID(request.CategoryId),
		//IsPublished:   request.IsPublished,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	fmt.Println(db.ListInformationCenterResourcesParams{
		HasSearch:     request.Search != "",
		Search:        request.Search,
		HasType:       hasType,
		Type:          resourceType,
		HasCategoryID: request.CategoryId != "",
		CategoryID:    utils.StringToUUID(request.CategoryId),
		//IsPublished:   request.IsPublished,
		Limit:  limit,
		Offset: (page - 1) * limit,
	})

	data, err := s.db.ListInformationCenterResources(ctx, db.ListInformationCenterResourcesParams{
		HasSearch:     request.Search != "",
		Search:        request.Search,
		HasType:       hasType,
		Type:          resourceType,
		HasCategoryID: request.CategoryId != "",
		CategoryID:    utils.StringToUUID(request.CategoryId),
		//IsPublished:   request.IsPublished,
		Limit:  limit,
		Offset: (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgErrors.SQLError[any](err, nil)
	}

	res := make([]ResourceResponse, 0)

	for _, item := range data {

		res = append(res, ResourceResponse{
			Id:          item.ID,
			Title:       item.Title,
			Description: item.Description,
			CategoryID:  item.CategoryID,
			Type:        item.Type,
			Filename:    item.Filename.String,
			CreatedAt:   item.CreatedAt.Format(time.DateOnly),
			UpdatedAt:   item.UpdatedAt.Format(time.DateOnly),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SaveCategory(ctx context.Context, request CategoryRequest) (CategoryResponse, pkgErrors.Error) {
	var category db.InformationCenterCategory
	var err error
	if request.Id == "" {
		category, err = s.db.CreateInformationCenterCategory(ctx, db.CreateInformationCenterCategoryParams{
			Name: request.Name,
			Icon: request.Icon,
		})
	} else {
		category, err = s.db.UpdateInformationCenterCategory(ctx, db.UpdateInformationCenterCategoryParams{
			ID:   utils.StringToUUID(request.Id),
			Name: request.Name,
			Icon: request.Icon,
		})
	}
	if err != nil {
		return CategoryResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return CategoryResponse{
		Id:   category.ID,
		Name: category.Name,
		Icon: category.Icon,
	}, nil

}

func (s service) SaveResource(ctx context.Context, request ResourceRequest) (ResourceResponse, pkgErrors.Error) {
	var category db.InformationCenterResource
	var err error
	if request.Id == "" {
		category, err = s.db.CreateInformationCenterResource(ctx,
			db.CreateInformationCenterResourceParams{
				Title:       request.Title,
				Description: request.Description,
				CategoryID:  utils.StringToUUID(request.CategoryID),
				Type:        request.Type,
				Filename:    utils.StringToNullString(request.Filename),
			})
	} else {
		category, err = s.db.UpdateInformationCenterResource(ctx, db.UpdateInformationCenterResourceParams{
			ID:          utils.StringToUUID(request.Id),
			Title:       request.Title,
			Description: request.Description,
			Type:        request.Type,
			Filename:    utils.StringToNullString(request.Filename),
		})
	}
	if err != nil {
		return ResourceResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return ResourceResponse{
		Id:          category.ID,
		Title:       category.Title,
		Type:        category.Type,
		CategoryID:  category.ID,
		Description: category.Description,
		Filename:    category.Filename.String,
		CreatedAt:   category.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   category.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil

}

func NewInformationCentersServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}
