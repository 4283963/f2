package model

import (
	"time"
)

type ChecksumStage string
type ChecksumAlgorithm string

const (
	StageUpload    ChecksumStage = "UPLOAD"
	StageMigration ChecksumStage = "MIGRATION"
	StageDownload  ChecksumStage = "DOWNLOAD"

	AlgoMD5    ChecksumAlgorithm = "MD5"
	AlgoSHA256 ChecksumAlgorithm = "SHA256"
)

type ChecksumLog struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	LogID       string            `gorm:"uniqueIndex;size:64;not null" json:"log_id"`
	FileID      string            `gorm:"index;size:64;not null" json:"file_id"`
	Stage       ChecksumStage     `gorm:"size:32;not null" json:"stage"`
	Algorithm   ChecksumAlgorithm `gorm:"size:16;not null" json:"algorithm"`
	ChunkSize   int64             `gorm:"not null" json:"chunk_size"`
	TotalChunks int               `gorm:"not null" json:"total_chunks"`
	ChunkIndex  int               `gorm:"not null" json:"chunk_index"`
	Checksum    string            `gorm:"size:128;not null" json:"checksum"`
	Offset      int64             `gorm:"not null" json:"offset"`
	Length      int64             `gorm:"not null" json:"length"`
	StorageFrom string            `gorm:"size:16" json:"storage_from"`
	StorageTo   string            `gorm:"size:16" json:"storage_to"`
	Operator    string            `gorm:"size:64" json:"operator"`
	CreatedAt   time.Time         `gorm:"not null" json:"created_at"`
}

func (ChecksumLog) TableName() string {
	return "checksum_logs"
}
