package query

import (
	"context"
	"errors"

	"gin-api-service/core/entity"
	"gin-api-service/core/helper/dto"
	errs "gin-api-service/core/helper/errors"
	queryiface "gin-api-service/core/interface/query"
	"gin-api-service/support/base"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var albumAllowedSorts = []string{"created_at", "id", "title", "artist", "price", "updated_at"}
var albumAllowedIncludes = []string{}

// compile-time check: fails to build if albumQuery doesn't match the interface
var _ queryiface.AlbumQuery = (*albumQuery)(nil)

type albumQuery struct {
	db *gorm.DB
}

func NewAlbumQuery(db *gorm.DB) *albumQuery {
	return &albumQuery{db: db}
}

func (qr *albumQuery) GetAllAlbums(ctx context.Context, req dto.AlbumGetsRequest,
) ([]entity.Album, base.PaginationResponse, error) {
	stmt := qr.db.WithContext(ctx).Debug().Model(&entity.Album{})

	if req.Artist != "" {
		stmt = stmt.Where("artist = ?", req.Artist)
	}

	if req.Search != "" {
		search := "%" + req.Search + "%"
		stmt = stmt.Where("(title ILIKE ? OR artist ILIKE ?)", search, search)
	}

	albums, pageResp, err := GetWithPagination[entity.Album](stmt,
		req.PaginationRequest, albumAllowedSorts, albumAllowedIncludes)
	if err != nil {
		return nil, pageResp, err
	}
	return albums, pageResp, nil
}

func (qr *albumQuery) GetAlbumByID(ctx context.Context, id string) (entity.Album, error) {
	// an invalid UUID can't match any album, so treat it as "not found"
	if _, err := uuid.Parse(id); err != nil {
		return entity.Album{}, errs.ErrAlbumNotFound
	}

	var album entity.Album
	err := qr.db.WithContext(ctx).Where("id = ?", id).First(&album).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Album{}, errs.ErrAlbumNotFound
		}
		return entity.Album{}, err
	}

	return album, nil
}
