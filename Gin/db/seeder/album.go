package seeder

import (
	"errors"
	"gin-api-service/core/entity"

	"gorm.io/gorm"
)

func AlbumSeeder(db *gorm.DB) error {
	var dummyAlbums = []entity.Album{
		{
			Title:  "Blue Train",
			Artist: "John Coltrane",
			Price:  56.99,
		},
		{
			Title:  "Jeru",
			Artist: "Gerry Mulligan",
			Price:  17.99,
		},
		{
			Title:  "Sarah Vaughan and Clifford Brown",
			Artist: "Sarah Vaughan",
			Price:  39.99,
		},
	}

	hasTable := db.Migrator().HasTable(&entity.Album{})
	if !hasTable {
		if err := db.Migrator().CreateTable(&entity.Album{}); err != nil {
			return err
		}
	}

	for _, data := range dummyAlbums {
		var album entity.Album
		err := db.Unscoped().
			Where(&entity.Album{Title: data.Title, Artist: data.Artist}).
			First(&album).Error
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			if err := db.Create(&data).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
