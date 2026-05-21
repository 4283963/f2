package model

import (
	"time"
)

type StorageClass string

const (
	StorageClassHOT       StorageClass = "HOT"
	StorageClassMIGRATING StorageClass = "MIGRATING"
	StorageClassCOLD      StorageClass = "COLD"
)

type FileMetadata struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	FileID          string         `gorm:"uniqueIndex;size:64;not null" json:"file_id"`
	Name            string         `gorm:"size:255;not null" json:"name"`
	Size            int64          `gorm:"not null" json:"size"`
	ContentType     string         `gorm:"size:128" json:"content_type"`
	StorageClass    StorageClass   `gorm:"size:10;default:HOT;not null" json:"storage_class"`
	LocalPath       string         `gorm:"size:512" json:"local_path"`
	RemotePath      string         `gorm:"size:512" json:"remote_path"`
	AccessCount     int64          `gorm:"default:0;not null" json:"access_count"`
	LastAccessAt    *time.Time     `json:"last_access_at"`
	MigrationStart  *time.Time     `json:"migration_start"`
	MigrationNode   string         `gorm:"size:128" json:"migration_node"`
	MigrationUpload string         `gorm:"size:256" json:"migration_upload"`
	MigratedAt      *time.Time     `json:"migrated_at"`
	CreatedAt       time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"not null" json:"updated_at"`
	Version         int64          `gorm:"default:1;not null" json:"version"`
}

func (FileMetadata) TableName() string {
	return "file_metadata"
}
