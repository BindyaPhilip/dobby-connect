package news

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/auth"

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
	GetArticles(ctx context.Context, request ArticlePagedRequest) (httpRequests.Pagination, pkgErrors.Error)

	SaveCategory(ctx context.Context, request CategoryRequest) (CategoryResponse, pkgErrors.Error)
	SaveArticle(ctx context.Context, request ArticleRequest) (ArticleResponse, pkgErrors.Error)
	GetPublicArticles(ctx context.Context, request ArticlePagedRequest) (httpRequests.Pagination, pkgErrors.Error)
	DeleteArticle(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgErrors.Error)
	DeleteCategory(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgErrors.Error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) GetPublicArticles(ctx context.Context, request ArticlePagedRequest) (httpRequests.Pagination, pkgErrors.Error) {
	return s.GetArticles(ctx, request)
}

func (s service) GetCategories(ctx context.Context, request httpRequests.PagedRequest) ([]CategoryResponse, pkgErrors.Error) {
	dbCategories, err := s.db.ListNewsCategories(ctx)
	if err != nil {
		return nil, pkgErrors.SQLError[any](err, request)
	}
	categories := make([]CategoryResponse, 0)
	for _, category := range dbCategories {
		categories = append(categories, CategoryResponse{
			Id:            category.ID,
			Name:          category.Name,
			ArticlesCount: category.ArticlesCount,
		})
	}
	return categories, nil

}

func (s service) GetArticles(ctx context.Context, request ArticlePagedRequest) (httpRequests.Pagination, pkgErrors.Error) {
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

	count, err := s.db.CountNewsArticles(ctx, db.CountNewsArticlesParams{
		HasSearch:     request.Search != "",
		Search:        request.Search,
		HasCategoryID: request.CategoryId != "",
		CategoryID:    utils.StringToUUID(request.CategoryId),
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListNewsArticles(ctx, db.ListNewsArticlesParams{
		HasSearch:     request.Search != "",
		Search:        request.Search,
		HasCategoryID: request.CategoryId != "",
		CategoryID:    utils.StringToUUID(request.CategoryId),
		Limit:         limit,
		Offset:        (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgErrors.SQLError[any](err, nil)
	}

	res := make([]ArticleResponse, 0)

	for _, item := range data {

		res = append(res, ArticleResponse{
			Id:               item.ID,
			Title:            item.Title,
			AuthorName:       item.AuthorName.String,
			FeaturedImage:    item.FeaturedImage,
			ShortDescription: item.ShortDescription,
			CategoryID:       item.CategoryID,
			Body:             item.Body,
			CreatedAt:        item.CreatedAt.Format(time.DateOnly),
			UpdatedAt:        item.UpdatedAt.Format(time.DateOnly),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SaveCategory(ctx context.Context, request CategoryRequest) (CategoryResponse, pkgErrors.Error) {
	var category db.NewsCategory
	var err error
	if request.Id == "" {
		category, err = s.db.CreateNewsCategory(ctx, request.Name)
	} else {
		category, err = s.db.UpdateNewsCategory(ctx, db.UpdateNewsCategoryParams{
			ID:   utils.StringToUUID(request.Id),
			Name: request.Name,
		})
	}
	if err != nil {
		return CategoryResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return CategoryResponse{
		Id:   category.ID,
		Name: category.Name,
	}, nil

}

func (s service) SaveArticle(ctx context.Context, request ArticleRequest) (ArticleResponse, pkgErrors.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return ArticleResponse{}, pkgErrors.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	var item db.NewsArticle
	var err error
	if request.Id == "" {
		item, err = s.db.CreateNewsArticle(ctx,
			db.CreateNewsArticleParams{
				CategoryID:       utils.StringToUUID(request.CategoryID),
				AuthorName:       utils.StringToNullString(request.AuthorName),
				FeaturedImage:    request.FeaturedImage,
				Title:            request.Title,
				ShortDescription: request.ShortDescription,
				Body:             request.Body,
			})
	} else {
		item, err = s.db.UpdateNewsArticle(ctx, db.UpdateNewsArticleParams{
			ID:               utils.StringToUUID(request.Id),
			CategoryID:       utils.StringToUUID(request.CategoryID),
			AuthorName:       utils.StringToNullString(request.AuthorName),
			FeaturedImage:    request.FeaturedImage,
			Title:            request.Title,
			ShortDescription: request.ShortDescription,
			Body:             request.Body,
		})
	}
	if err != nil {
		return ArticleResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return ArticleResponse{
		Id:               item.ID,
		Title:            item.Title,
		AuthorName:       item.AuthorName.String,
		FeaturedImage:    item.FeaturedImage,
		ShortDescription: item.ShortDescription,
		CategoryID:       item.CategoryID,
		Body:             item.Body,
		CreatedAt:        item.CreatedAt.Format(time.DateTime),
		UpdatedAt:        item.UpdatedAt.Format(time.DateTime),
	}, nil

}

func (s service) DeleteCategory(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgErrors.Error) {
	err := s.db.DeleteNewsCategory(ctx, utils.StringToUUID(request.Query.(string)))
	if err != nil {
		return false, pkgErrors.SQLError[any](err, request)
	}
	return true, nil
}

func (s service) DeleteArticle(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgErrors.Error) {
	err := s.db.DeleteArticle(ctx, utils.StringToUUID(request.Query.(string)))
	if err != nil {
		return false, pkgErrors.SQLError[any](err, request)
	}
	return true, nil
}

func NewNewsServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}
