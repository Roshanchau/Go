package entity

import (
	"strings"

	"gin-api-service/support/base"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Album struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Title  string    `json:"title" gorm:"not null"`
	Artist string    `json:"artist" gorm:"not null"`
	Price  float64   `json:"price" gorm:"type:numeric(10,2);not null;check:price >= 0"`
	base.Model
}

func (a *Album) BeforeCreate(tx *gorm.DB) error {
	a.trimFields()
	return nil
}

func (a *Album) BeforeUpdate(tx *gorm.DB) error {
	a.trimFields()
	return nil
}

func (a *Album) trimFields() {
	a.Title = strings.TrimSpace(a.Title)
	a.Artist = strings.TrimSpace(a.Artist)
}
