package service

import (
	"errors"
	"f2-storage-gateway/internal/model"
	"f2-storage-gateway/internal/repository"
	"f2-storage-gateway/internal/storage"
	"f2-storage-gateway/pkg/logger"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StorageService struct {
	fileRepo    *repository.FileRepository
	localStore  *storage.LocalStorage
	minioClient *storage.MinIOClient
}

func NewStorageService(
	fileRepo *repository.FileRepository,
	localStore *storage.LocalStorage,
	minioClient *storage.MinIOClient,
) *StorageService {
	return &StorageService{
		fileRepo:    fileRepo,
		localStore:  localStore,
		minioClient: minioClient,
	}
}

func (s *StorageService) Upload(filename string, reader io.Reader, size int64, contentType string) (*model.FileMetadata, error) {
	fileID := uuid.New().String()

	filePath, err := s.localStore.Save(fileID, reader)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	meta := &model.FileMetadata{
		FileID:       fileID,
		Name:         filename,
		Size:         size,
		ContentType:  contentType,
		StorageClass: model.StorageClassHOT,
		LocalPath:    filePath,
		AccessCount:  0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.fileRepo.Create(meta); err != nil {
		_ = s.localStore.Delete(fileID)
		return nil, err
	}

	logger.Infof("File uploaded: fileID=%s, name=%s, size=%d", fileID, filename, size)
	return meta, nil
}

func (s *StorageService) Download(fileID string) (io.ReadCloser, *model.FileMetadata, error) {
	meta, err := s.fileRepo.GetByFileID(fileID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("file not found")
		}
		return nil, nil, err
	}

	if err := s.fileRepo.IncrementAccess(fileID); err != nil {
		logger.Warnf("Failed to increment access count: %v", err)
	}

	if meta.StorageClass == model.StorageClassHOT || meta.StorageClass == model.StorageClassMIGRATING {
		if s.localStore.Exists(fileID) {
			reader, err := s.localStore.Read(fileID)
			if err != nil {
				return nil, nil, err
			}
			return reader, meta, nil
		}
		logger.Warnf("%s file not found locally, falling back to remote: %s", meta.StorageClass, fileID)
	}

	if meta.RemotePath == "" {
		return nil, nil, errors.New("file not found in any storage")
	}

	reader, err := s.minioClient.Download(meta.RemotePath)
	if err != nil {
		return nil, nil, err
	}

	logger.Infof("File downloaded from COLD storage: fileID=%s", fileID)
	return reader, meta, nil
}

func (s *StorageService) GetFile(fileID string) (*model.FileMetadata, error) {
	meta, err := s.fileRepo.GetByFileID(fileID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("file not found")
		}
		return nil, err
	}
	return meta, nil
}

func (s *StorageService) ListFiles(offset, limit int) ([]model.FileMetadata, int64, error) {
	return s.fileRepo.List(offset, limit)
}

func (s *StorageService) DeleteFile(fileID string) error {
	meta, err := s.fileRepo.GetByFileID(fileID)
	if err != nil {
		return err
	}

	if s.localStore.Exists(fileID) {
		if err := s.localStore.Delete(fileID); err != nil {
			logger.Warnf("Failed to delete local file: %v", err)
		}
	}

	if meta.RemotePath != "" {
		if err := s.minioClient.Delete(meta.RemotePath); err != nil {
			logger.Warnf("Failed to delete remote file: %v", err)
		}
	}

	return s.fileRepo.Delete(fileID)
}

func (s *StorageService) EnsureLocalCache(fileID string) error {
	meta, err := s.fileRepo.GetByFileID(fileID)
	if err != nil {
		return err
	}

	if s.localStore.Exists(fileID) {
		return nil
	}

	if meta.RemotePath == "" {
		return errors.New("no remote copy available")
	}

	reader, err := s.minioClient.Download(meta.RemotePath)
	if err != nil {
		return err
	}
	defer reader.Close()

	filePath := s.localStore.GetFilePath(fileID)
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, reader)
	return err
}
