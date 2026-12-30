// repositoryiface/album.go
package repositoryiface

import (
	"context"

	"gin-api-service/core/entity"

	"gorm.io/gorm"
)

type AlbumRepository interface {
	// db
	DB() *gorm.DB

	// functional
	CreateNewAlbum(ctx context.Context, tx *gorm.DB, album entity.Album) (entity.Album, error)
}
