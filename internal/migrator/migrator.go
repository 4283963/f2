package migrator

import (
	"context"
	"errors"
	"f2-storage-gateway/internal/config"
	"f2-storage-gateway/internal/model"
	"f2-storage-gateway/internal/repository"
	"f2-storage-gateway/internal/storage"
	"f2-storage-gateway/pkg/logger"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

const (
	defaultPartSize    = 64 * 1024 * 1024
	defaultConcurrency = 2
	migrationTimeout   = 12 * time.Hour
)

type Migrator struct {
	fileRepo    *repository.FileRepository
	localStore  *storage.LocalStorage
	minioClient *storage.MinIOClient
	cron        *cron.Cron
	sem         chan struct{}
	nodeID      string
}

func NewMigrator(
	fileRepo *repository.FileRepository,
	localStore *storage.LocalStorage,
	minioClient *storage.MinIOClient,
) *Migrator {
	return &Migrator{
		fileRepo:    fileRepo,
		localStore:  localStore,
		minioClient: minioClient,
		cron:        cron.New(),
		sem:         make(chan struct{}, defaultConcurrency),
		nodeID:      uuid.New().String(),
	}
}

func (m *Migrator) Start() {
	go m.recoverStuckMigrations()

	_, err := m.cron.AddFunc(config.App.Migrator.Cron, m.runMigration)
	if err != nil {
		logger.Errorf("Failed to schedule migrator task: %v", err)
		return
	}
	m.cron.Start()
	logger.Infof("Migrator started with cron: %s, nodeID: %s", config.App.Migrator.Cron, m.nodeID)
}

func (m *Migrator) Stop() {
	m.cron.Stop()
}

func (m *Migrator) recoverStuckMigrations() {
	logger.Info("Starting recovery of stuck migrations...")

	if freed, count, err := m.localStore.CleanupTempFiles(24 * time.Hour); err != nil {
		logger.Warnf("Failed to cleanup temp files: %v", err)
	} else if count > 0 {
		logger.Infof("Cleaned up %d temp files, freed %d bytes", count, freed)
	}

	stuckFiles, err := m.fileRepo.FindStuckMigrations(2 * migrationTimeout)
	if err != nil {
		logger.Errorf("Failed to find stuck migrations: %v", err)
		return
	}

	logger.Infof("Found %d stuck migration files", len(stuckFiles))

	for _, file := range stuckFiles {
		if file.MigrationUpload != "" {
			if err := m.minioClient.AbortUploadByID(file.FileID, file.MigrationUpload); err != nil {
				logger.Warnf("Failed to abort upload for %s: %v", file.FileID, err)
			} else {
				logger.Infof("Aborted stuck upload for file: %s", file.FileID)
			}
		}

		if err := m.fileRepo.RollbackFromMigrating(file.FileID); err != nil {
			logger.Errorf("Failed to rollback file %s: %v", file.FileID, err)
			continue
		}
		logger.Infof("Rolled back stuck migration for file: %s", file.FileID)
	}

	if err := m.cleanupOrphanedUploads(); err != nil {
		logger.Warnf("Failed to cleanup orphaned uploads: %v", err)
	}

	logger.Info("Stuck migration recovery completed")
}

func (m *Migrator) cleanupOrphanedUploads() error {
	uploads, err := m.minioClient.ListIncompleteUploads()
	if err != nil {
		return err
	}

	cutoff := time.Now().Add(-migrationTimeout)
	for _, upload := range uploads {
		if upload.Initiated.Before(cutoff) {
			logger.Infof("Cleaning orphaned upload: %s (initiated: %s)", upload.ObjectName, upload.Initiated)
			if err := m.minioClient.AbortUploadByID(upload.ObjectName, upload.UploadID); err != nil {
				logger.Warnf("Failed to abort orphaned upload %s: %v", upload.UploadID, err)
			}
		}
	}

	return nil
}

func (m *Migrator) runMigration() {
	logger.Info("Starting migration cycle...")

	if freed, count, err := m.localStore.CleanupTempFiles(1 * time.Hour); err != nil {
		logger.Warnf("Failed to cleanup temp files: %v", err)
	} else if count > 0 {
		logger.Infof("Cleaned up %d temp files, freed %d bytes", count, freed)
	}

	usage, _, _, err := m.localStore.GetDiskUsage()
	if err != nil {
		logger.Errorf("Failed to get disk usage: %v", err)
		return
	}

	logger.Infof("Current disk usage: %.2f%% (threshold: %.2f%%)",
		usage, config.App.Migrator.DiskUsageThreshold)

	var wg sync.WaitGroup

	if usage >= config.App.Migrator.DiskUsageThreshold {
		logger.Warnf("Disk usage exceeds threshold, starting emergency migration")
		m.migrateOldestFiles(10, &wg)
	}

	m.migrateColdFiles(&wg)

	wg.Wait()
	logger.Info("Migration cycle completed")
}

func (m *Migrator) migrateColdFiles(wg *sync.WaitGroup) {
	candidates, err := m.fileRepo.FindCandidatesForMigration(
		config.App.Migrator.ColdAccessDays,
		100,
	)
	if err != nil {
		logger.Errorf("Failed to find migration candidates: %v", err)
		return
	}

	logger.Infof("Found %d cold file candidates for migration", len(candidates))

	for i := range candidates {
		wg.Add(1)
		go func(file model.FileMetadata) {
			defer wg.Done()
			m.sem <- struct{}{}
			defer func() { <-m.sem }()

			if err := m.migrateFileSafe(&file); err != nil {
				if !errors.Is(err, repository.ErrAlreadyMigrating) {
					logger.Errorf("Failed to migrate file %s: %v", file.FileID, err)
				}
			}
		}(candidates[i])
	}
}

func (m *Migrator) migrateOldestFiles(count int, wg *sync.WaitGroup) {
	candidates, err := m.fileRepo.FindOldestHotFiles(count)
	if err != nil {
		logger.Errorf("Failed to find oldest hot files: %v", err)
		return
	}

	logger.Infof("Found %d oldest hot files for emergency migration", len(candidates))

	for i := range candidates {
		wg.Add(1)
		go func(file model.FileMetadata) {
			defer wg.Done()
			m.sem <- struct{}{}
			defer func() { <-m.sem }()

			usage, _, _, _ := m.localStore.GetDiskUsage()
			if usage < config.App.Migrator.DiskUsageThreshold-5 {
				logger.Infof("Disk usage dropped to %.2f%%, stopping emergency migration", usage)
				return
			}

			if err := m.migrateFileSafe(&file); err != nil {
				if !errors.Is(err, repository.ErrAlreadyMigrating) {
					logger.Errorf("Failed to migrate file %s: %v", file.FileID, err)
				}
			}
		}(candidates[i])
	}
}

func (m *Migrator) migrateFileSafe(file *model.FileMetadata) error {
	if file.StorageClass != model.StorageClassHOT {
		return nil
	}

	if !m.localStore.Exists(file.FileID) {
		logger.Warnf("Local file not found, marking as cold if remote exists: %s", file.FileID)
		if file.RemotePath != "" {
			return m.fileRepo.MarkAsCold(file.FileID, file.RemotePath)
		}
		return errors.New("local file missing and no remote path")
	}

	logger.Infof("Migrating file: fileID=%s, name=%s, size=%d",
		file.FileID, file.Name, file.Size)

	_, err := m.fileRepo.TryMarkAsMigrating(file.FileID, m.nodeID, "")
	if err != nil {
		return err
	}

	if err := m.performMigration(file); err != nil {
		logger.Errorf("Migration failed for %s, rolling back: %v", file.FileID, err)
		rollbackErr := m.fileRepo.RollbackFromMigrating(file.FileID)
		if rollbackErr != nil {
			logger.Errorf("CRITICAL: Failed to rollback %s: %v", file.FileID, rollbackErr)
		}
		return err
	}

	logger.Infof("File migrated successfully: fileID=%s", file.FileID)
	return nil
}

func (m *Migrator) performMigration(file *model.FileMetadata) error {
	ctx, cancel := context.WithTimeout(context.Background(), migrationTimeout)
	defer cancel()

	remotePath := file.FileID

	var upload *storage.MultipartUpload
	var err error

	if file.Size > defaultPartSize {
		upload, err = m.minioClient.CreateMultipartUpload(remotePath, file.ContentType)
		if err != nil {
			return fmt.Errorf("failed to create multipart upload: %w", err)
		}

		if _, err := m.fileRepo.TryMarkAsMigrating(file.FileID, m.nodeID, upload.UploadID); err != nil {
			_ = m.minioClient.AbortMultipartUpload(upload)
			return err
		}

		parts, err := m.uploadParts(ctx, file, upload)
		if err != nil {
			_ = m.minioClient.AbortMultipartUpload(upload)
			return fmt.Errorf("failed to upload parts: %w", err)
		}

		if err := m.minioClient.CompleteMultipartUpload(upload, parts); err != nil {
			_ = m.minioClient.AbortMultipartUpload(upload)
			return fmt.Errorf("failed to complete upload: %w", err)
		}
	} else {
		reader, err := m.localStore.Read(file.FileID)
		if err != nil {
			return fmt.Errorf("failed to read local file: %w", err)
		}
		defer reader.Close()

		if err := m.minioClient.Upload(remotePath, reader, file.Size, file.ContentType); err != nil {
			return fmt.Errorf("failed to upload file: %w", err)
		}
	}

	if err := m.fileRepo.MarkAsCold(file.FileID, remotePath); err != nil {
		_ = m.minioClient.Delete(remotePath)
		return fmt.Errorf("failed to mark as cold: %w", err)
	}

	if err := m.localStore.Delete(file.FileID); err != nil {
		logger.Warnf("Failed to delete local file after migration: %v", err)
	}

	return nil
}

func (m *Migrator) uploadParts(ctx context.Context, file *model.FileMetadata, upload *storage.MultipartUpload) ([]storage.CompletedPart, error) {
	f, err := os.Open(m.localStore.GetFilePath(file.FileID))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var parts []storage.CompletedPart
	partNum := 1
	offset := int64(0)

	for offset < file.Size {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		remaining := file.Size - offset
		partSize := int64(defaultPartSize)
		if remaining < partSize {
			partSize = remaining
		}

		partReader := io.NewSectionReader(f, offset, partSize)
		part, err := m.minioClient.UploadPart(upload, partNum, partReader, partSize)
		if err != nil {
			return nil, fmt.Errorf("failed to upload part %d: %w", partNum, err)
		}

		parts = append(parts, *part)
		offset += partSize
		partNum++

		logger.Infof("Uploaded part %d/%d for file %s (%.2f%%)",
			partNum-1,
			(file.Size+defaultPartSize-1)/defaultPartSize,
			file.FileID,
			float64(offset)/float64(file.Size)*100)
	}

	return parts, nil
}

func (m *Migrator) MigrateFileByID(fileID string) error {
	file, err := m.fileRepo.GetByFileID(fileID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("file not found")
		}
		return err
	}

	m.sem <- struct{}{}
	defer func() { <-m.sem }()

	return m.migrateFileSafe(file)
}

func (m *Migrator) RestoreFile(fileID string) error {
	file, err := m.fileRepo.GetByFileID(fileID)
	if err != nil {
		return err
	}

	if file.StorageClass != model.StorageClassCOLD {
		return nil
	}

	if m.localStore.Exists(fileID) {
		return nil
	}

	reader, err := m.minioClient.Download(file.RemotePath)
	if err != nil {
		return err
	}
	defer reader.Close()

	tempPath := m.localStore.GetFilePath(fileID) + ".tmp"
	tempFile, err := os.Create(tempPath)
	if err != nil {
		return err
	}

	_, err = io.Copy(tempFile, reader)
	tempFile.Close()
	if err != nil {
		os.Remove(tempPath)
		return err
	}

	finalPath := m.localStore.GetFilePath(fileID)
	if err := os.Rename(tempPath, finalPath); err != nil {
		os.Remove(tempPath)
		return err
	}

	now := time.Now()
	file.StorageClass = model.StorageClassHOT
	file.LastAccessAt = &now
	file.LocalPath = finalPath
	file.UpdatedAt = now

	return m.fileRepo.Update(file)
}
