package database

import (
	"fmt"

	"gin-api-service/core/entity"
	"gin-api-service/db/seeder"

	"gorm.io/gorm"
)

func DBMigrate(db *gorm.DB) {
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		fmt.Println("Failed to create uuid-ossp extension:", err)
		panic(err)
	}

	err := db.AutoMigrate(
		&entity.Album{},
	)

	if err != nil {
		fmt.Println("Failed to migrate database: ", err)
		panic(err)
	}
}

func DBSeed(db *gorm.DB) {

	if err := seeder.AlbumSeeder(db); err != nil {
		fmt.Println("Failed to seed albums: ", err)
		panic(err)
	}
}
