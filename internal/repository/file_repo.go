package repository

import (
	"errors"
	"f2-storage-gateway/internal/model"
	"time"

	"gorm.io/gorm"
)

var ErrOptimisticLock = errors.New("optimistic lock conflict")
var ErrAlreadyMigrating = errors.New("file is already being migrated")

type FileRepository struct {
	db *gorm.DB
}

func NewFileRepository(db *gorm.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(meta *model.FileMetadata) error {
	meta.Version = 1
	return r.db.Create(meta).Error
}

func (r *FileRepository) GetByFileID(fileID string) (*model.FileMetadata, error) {
	var meta model.FileMetadata
	err := r.db.Where("file_id = ?", fileID).First(&meta).Error
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

func (r *FileRepository) Update(meta *model.FileMetadata) error {
	oldVersion := meta.Version
	meta.Version++
	meta.UpdatedAt = time.Now()

	result := r.db.Model(&model.FileMetadata{}).
		Where("file_id = ? AND version = ?", meta.FileID, oldVersion).
		Updates(meta)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		meta.Version = oldVersion
		return ErrOptimisticLock
	}
	return nil
}

func (r *FileRepository) IncrementAccess(fileID string) error {
	return r.db.Model(&model.FileMetadata{}).
		Where("file_id = ?", fileID).
		Updates(map[string]interface{}{
			"access_count":  gorm.Expr("access_count + 1"),
			"last_access_at": time.Now(),
		}).Error
}

func (r *FileRepository) TryMarkAsMigrating(fileID, nodeID string, uploadID string) (*model.FileMetadata, error) {
	now := time.Now()
	result := r.db.Model(&model.FileMetadata{}).
		Where("file_id = ? AND storage_class = ?", fileID, model.StorageClassHOT).
		Updates(map[string]interface{}{
			"storage_class":    model.StorageClassMIGRATING,
			"migration_start":  now,
			"migration_node":   nodeID,
			"migration_upload": uploadID,
			"version":          gorm.Expr("version + 1"),
			"updated_at":       now,
		})

	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrAlreadyMigrating
	}

	return r.GetByFileID(fileID)
}

func (r *FileRepository) MarkAsCold(fileID, remotePath string) error {
	now := time.Now()
	return r.db.Model(&model.FileMetadata{}).
		Where("file_id = ?", fileID).
		Updates(map[string]interface{}{
			"storage_class":    model.StorageClassCOLD,
			"remote_path":      remotePath,
			"migrated_at":      now,
			"migration_upload": "",
			"version":          gorm.Expr("version + 1"),
			"updated_at":       now,
		}).Error
}

func (r *FileRepository) RollbackFromMigrating(fileID string) error {
	now := time.Now()
	result := r.db.Model(&model.FileMetadata{}).
		Where("file_id = ? AND storage_class = ?", fileID, model.StorageClassMIGRATING).
		Updates(map[string]interface{}{
			"storage_class":    model.StorageClassHOT,
			"migration_start":  nil,
			"migration_node":   "",
			"migration_upload": "",
			"version":          gorm.Expr("version + 1"),
			"updated_at":       now,
		})
	return result.Error
}

func (r *FileRepository) FindMigratingFiles() ([]model.FileMetadata, error) {
	var files []model.FileMetadata
	err := r.db.Where("storage_class = ?", model.StorageClassMIGRATING).
		Find(&files).Error
	return files, err
}

func (r *FileRepository) FindStuckMigrations(timeout time.Duration) ([]model.FileMetadata, error) {
	var files []model.FileMetadata
	cutoff := time.Now().Add(-timeout)
	err := r.db.Where("storage_class = ? AND migration_start <= ?",
		model.StorageClassMIGRATING, cutoff).
		Find(&files).Error
	return files, err
}

func (r *FileRepository) FindCandidatesForMigration(coldDays int, limit int) ([]model.FileMetadata, error) {
	var files []model.FileMetadata
	cutoff := time.Now().AddDate(0, 0, -coldDays)
	err := r.db.Where("storage_class = ? AND (last_access_at IS NULL OR last_access_at <= ?)",
		model.StorageClassHOT, cutoff).
		Order("last_access_at ASC NULLS FIRST").
		Limit(limit).
		Find(&files).Error
	return files, err
}

func (r *FileRepository) FindOldestHotFiles(limit int) ([]model.FileMetadata, error) {
	var files []model.FileMetadata
	err := r.db.Where("storage_class = ?", model.StorageClassHOT).
		Order("last_access_at ASC NULLS FIRST, created_at ASC").
		Limit(limit).
		Find(&files).Error
	return files, err
}

func (r *FileRepository) List(offset, limit int) ([]model.FileMetadata, int64, error) {
	var files []model.FileMetadata
	var total int64
	if err := r.db.Model(&model.FileMetadata{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := r.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&files).Error
	return files, total, err
}

func (r *FileRepository) Delete(fileID string) error {
	return r.db.Where("file_id = ?", fileID).Delete(&model.FileMetadata{}).Error
}
