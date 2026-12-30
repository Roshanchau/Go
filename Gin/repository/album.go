package repository

import (
	"context"
	"gin-api-service/core/entity"

	"gorm.io/gorm"
)

type albumRepository struct {
	db *gorm.DB
}

func NewAlbumRepository(db *gorm.DB) *albumRepository {
	return &albumRepository{db: db}
}

func (rp *albumRepository) DB() *gorm.DB {
	return rp.db
}

func (ar *albumRepository) CreateNewAlbum(ctx context.Context, tx *gorm.DB, album entity.Album) (entity.Album, error) {
	return Create(ctx, tx, ar.DB(), album)
}
