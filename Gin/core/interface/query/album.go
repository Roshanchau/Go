package queryiface

import (
	"context"

	"gin-api-service/core/entity"
	"gin-api-service/core/helper/dto"
	"gin-api-service/support/base"
)

type AlbumQuery interface {
	GetAllAlbums(ctx context.Context, req dto.AlbumGetsRequest) ([]entity.Album, base.PaginationResponse, error)
	GetAlbumByID(ctx context.Context, id string) (entity.Album, error)
}
