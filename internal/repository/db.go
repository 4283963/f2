package repository

import (
	"fmt"
	"f2-storage-gateway/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDB() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.App.Database.Host,
		config.App.Database.Port,
		config.App.Database.User,
		config.App.Database.Password,
		config.App.Database.DBName,
		config.App.Database.SSLMode,
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
