package news

import (
	"context"
	stdsql "database/sql"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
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
	SetArticlePublication(ctx context.Context, request ArticlePublicationRequest) (ArticleResponse, pkgErrors.Error)
	PublishArticle(ctx context.Context, articleID string) (ArticleResponse, pkgErrors.Error)
	UnpublishArticle(ctx context.Context, articleID string) (ArticleResponse, pkgErrors.Error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) GetPublicArticles(ctx context.Context, request ArticlePagedRequest) (httpRequests.Pagination, pkgErrors.Error) {
	trueValue := true
	request.IsPublished = &trueValue
	return s.GetArticles(ctx, request)
}

func (s service) GetCategories(ctx context.Context, request httpRequests.PagedRequest) ([]CategoryResponse, pkgErrors.Error) {
	dbCategories, err := s.db.ListNewsCategories(ctx)
	if err != nil {
		return nil, pkgErrors.SQLError[any](err, request)
	}
	categories := make([]CategoryResponse, len(dbCategories))
	for i, category := range dbCategories {
		categories[i] = CategoryResponse{
			Id:            category.ID,
			Name:          category.Name,
			ArticlesCount: category.ArticlesCount,
		}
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

	hasPublishedFilter := request.IsPublished != nil
	selectedPublished := false
	if hasPublishedFilter {
		selectedPublished = *request.IsPublished
	}

	count, err := s.db.CountNewsArticles(ctx, db.CountNewsArticlesParams{
		HasSearch:     request.Search != "",
		Search:        request.Search,
		HasCategoryID: request.CategoryId != "",
		CategoryID:    utils.StringToUUID(request.CategoryId),
		HasIsPublished: hasPublishedFilter,
		IsPublished:    selectedPublished,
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
		HasIsPublished: hasPublishedFilter,
		IsPublished:    selectedPublished,
	})

	if err != nil {
		return pagination, pkgErrors.SQLError[any](err, nil)
	}

	res := make([]ArticleResponse, len(data))

	for i, item := range data {
		res[i] = s.mapNewsArticle(item)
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

	publishedAt := s.buildPublishedAt(request)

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
				IsPublished:      request.IsPublished,
				PublishedAt:      publishedAt,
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
			IsPublished:      request.IsPublished,
			PublishedAt:      publishedAt,
		})
	}
	if err != nil {
		return ArticleResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return s.mapNewsArticle(item), nil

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

func (s service) buildPublishedAt(request ArticleRequest) stdsql.NullTime {
	if !request.IsPublished {
		return stdsql.NullTime{}
	}
	if request.PublishedAt != nil {
		return stdsql.NullTime{Time: *request.PublishedAt, Valid: true}
	}
	return stdsql.NullTime{Time: time.Now(), Valid: true}
}

func (s service) mapNewsArticle(item db.NewsArticle) ArticleResponse {
	publishedAt := ""
	if item.PublishedAt.Valid {
		publishedAt = item.PublishedAt.Time.Format(time.RFC3339)
	}
	return ArticleResponse{
		Id:               item.ID,
		Title:            item.Title,
		AuthorName:       item.AuthorName.String,
		FeaturedImage:    item.FeaturedImage,
		ShortDescription: item.ShortDescription,
		CategoryID:       item.CategoryID,
		Body:             item.Body,
		IsPublished:      item.IsPublished,
		PublishedAt:      publishedAt,
		CreatedAt:        item.CreatedAt.Format(time.DateTime),
		UpdatedAt:        item.UpdatedAt.Format(time.DateTime),
	}
}

func (s service) PublishArticle(ctx context.Context,articleID string) (ArticleResponse, pkgErrors.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return ArticleResponse{}, pkgErrors.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	id, err := uuid.Parse(articleID)
	if err != nil {
		return ArticleResponse{},pkgErrors.InternalError[any](fmt.Errorf("invalid article id"), nil)
	}
	item, err := s.db.PublishNewsArticle(ctx, id)

	if err != nil {
		return ArticleResponse{}, pkgErrors.SQLError[any](err, nil)
	}

	return s.mapNewsArticle(item),nil
	
}

func (s service) UnpublishArticle(ctx context.Context,articleID string) (ArticleResponse, pkgErrors.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return ArticleResponse{}, pkgErrors.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	id, err := uuid.Parse(articleID)
	if err != nil {
		return ArticleResponse{},pkgErrors.InternalError[any](fmt.Errorf("invalid article id"), nil)
	}
	item, err := s.db.UnpublishNewsArticle(ctx, id)

	if err != nil {
		return ArticleResponse{}, pkgErrors.SQLError[any](err, nil)
	}

	return s.mapNewsArticle(item),nil
	
}


func (s service) SetArticlePublication(ctx context.Context, request ArticlePublicationRequest) (ArticleResponse, pkgErrors.Error) {
	if request.IsPublished {
		return s.PublishArticle(ctx, request.Id)
	}
	return s.UnpublishArticle(ctx, request.Id)
}



func NewNewsServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}

