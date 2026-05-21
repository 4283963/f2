package repository

import (
	"f2-storage-gateway/internal/model"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.FileMetadata{},
		&model.User{},
		&model.Chemical{},
		&model.ReviewRecord{},
	)
}

