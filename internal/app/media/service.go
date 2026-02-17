package media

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
	SaveCollection(ctx context.Context, request CollectionRequest) (CollectionResponse, pkgErrors.Error)
	DeleteCollection(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgErrors.Error)
	GetCollection(ctx context.Context, request httpRequests.PagedRequest) (CollectionResponse, pkgErrors.Error)
	GetCollections(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgErrors.Error)
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) SaveCollection(ctx context.Context, request CollectionRequest) (CollectionResponse, pkgErrors.Error) {
	var mediaCollection db.MediaCollection
	var err error
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())

	if err != nil {
		return CollectionResponse{}, pkgErrors.SQLError[any](errors.New("Unable to start transaction "), request)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			fmt.Println("Rolling back transaction:", err)
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	if request.Id == "" {
		mediaCollection, err = qtx.CreateMediaCollection(ctx, db.CreateMediaCollectionParams{
			Name:         request.Name,
			Caption:      request.Caption,
			FeatureImage: request.FeatureImage,
		})
		if err != nil {
			return CollectionResponse{}, pkgErrors.SQLError[any](err, request)
		}
	} else {
		mediaCollection, err = qtx.UpdateMediaCollection(ctx, db.UpdateMediaCollectionParams{
			ID:           utils.StringToUUID(request.Id),
			Name:         request.Name,
			Caption:      request.Caption,
			FeatureImage: request.FeatureImage,
		})
		if err != nil {
			return CollectionResponse{}, pkgErrors.SQLError[any](err, request)
		}

		err := qtx.DeleteMediaFilesByCollection(ctx, mediaCollection.ID)
		if err != nil {
			return CollectionResponse{}, pkgErrors.SQLError[any](err, request)
		}
	}
	for i, mc := range request.Files {
		err = qtx.AddMediaFile(ctx, db.AddMediaFileParams{
			CollectionID: mediaCollection.ID,
			FileName:     mc,
			Column3:      i,
		})

		if err != nil {
			return CollectionResponse{}, pkgErrors.SQLError[any](err, request)
		}
	}
	err = tx.Commit(ctx)
	if err != nil {
		return CollectionResponse{}, pkgErrors.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return CollectionResponse{
		Id:      mediaCollection.ID.String(),
		Name:    mediaCollection.Name,
		Caption: mediaCollection.Caption,
	}, nil
}

func (s service) DeleteCollection(ctx context.Context, request httpRequests.PagedRequest) (bool, pkgErrors.Error) {
	err := s.db.DeleteMediaCollection(ctx, utils.StringToUUID(request.Query.(string)))
	if err != nil {
		return false, pkgErrors.SQLError[any](err, request)
	}
	return true, nil
}

func (s service) GetCollection(ctx context.Context, request httpRequests.PagedRequest) (CollectionResponse, pkgErrors.Error) {
	collection, err := s.db.GetMediaCollectionByID(ctx, utils.StringToUUID(request.Query.(string)))
	if err != nil {
		return CollectionResponse{}, pkgErrors.SQLError[any](err, request)
	}

	dbFiles, err := s.db.ListMediaFilesByCollection(ctx, collection.ID)
	if err != nil {
		return CollectionResponse{}, pkgErrors.SQLError[any](err, request)
	}
	resp := CollectionResponse{
		Id:      collection.ID.String(),
		Name:    collection.Name,
		Caption: collection.Caption,
	}
	files := make([]string, len(dbFiles))

	for i, f := range dbFiles {
		files[i] = f.FileName
	}
	resp.Files = files
	return resp, nil
}

func (s service) GetCollections(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgErrors.Error) {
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

	count, err := s.db.CountMediaCollections(ctx, db.CountMediaCollectionsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListMediaCollections(ctx, db.ListMediaCollectionsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgErrors.SQLError[any](err, nil)
	}

	res := make([]CollectionRowResponse, len(data))

	for i, item := range data {

		res[i] = CollectionRowResponse{
			ID:           item.ID,
			Name:         item.Name,
			Caption:      item.Caption,
			FeatureImage: item.FeatureImage,
			CreatedAt:    item.CreatedAt.Format(time.DateOnly),
			UpdatedAt:    item.UpdatedAt.Format(time.DateOnly),
		}
	}

	pagination.Rows = res

	return pagination, nil
}

func NewMediaServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}
