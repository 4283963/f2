package storage

import (
	"f2-storage-gateway/internal/config"
	"f2-storage-gateway/pkg/logger"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type LocalStorage struct {
	basePath string
}

func NewLocalStorage() *LocalStorage {
	basePath := config.App.Storage.LocalPath
	_ = os.MkdirAll(basePath, 0755)
	return &LocalStorage{basePath: basePath}
}

func (l *LocalStorage) Save(fileID string, reader io.Reader) (string, error) {
	filePath := filepath.Join(l.basePath, fileID)
	file, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	_, err = io.Copy(file, reader)
	if err != nil {
		os.Remove(filePath)
		return "", err
	}
	return filePath, nil
}

func (l *LocalStorage) Read(fileID string) (io.ReadCloser, error) {
	filePath := filepath.Join(l.basePath, fileID)
	return os.Open(filePath)
}

func (l *LocalStorage) Delete(fileID string) error {
	filePath := filepath.Join(l.basePath, fileID)
	return os.Remove(filePath)
}

func (l *LocalStorage) Exists(fileID string) bool {
	filePath := filepath.Join(l.basePath, fileID)
	_, err := os.Stat(filePath)
	return err == nil
}

func (l *LocalStorage) GetSize(fileID string) (int64, error) {
	filePath := filepath.Join(l.basePath, fileID)
	info, err := os.Stat(filePath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (l *LocalStorage) GetDiskUsage() (float64, int64, int64, error) {
	fs := syscall.Statfs_t{}
	err := syscall.Statfs(l.basePath, &fs)
	if err != nil {
		return 0, 0, 0, err
	}
	total := int64(fs.Blocks) * int64(fs.Bsize)
	free := int64(fs.Bavail) * int64(fs.Bsize)
	used := total - free
	usage := float64(used) / float64(total) * 100
	return usage, used, total, nil
}

func (l *LocalStorage) GetFilePath(fileID string) string {
	return filepath.Join(l.basePath, fileID)
}

func (l *LocalStorage) ListFiles() ([]os.DirEntry, error) {
	return os.ReadDir(l.basePath)
}

func (l *LocalStorage) CleanupTempFiles(maxAge time.Duration) (int64, int, error) {
	files, err := os.ReadDir(l.basePath)
	if err != nil {
		return 0, 0, err
	}

	var totalFreed int64
	var cleanedCount int
	cutoff := time.Now().Add(-maxAge)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		if !strings.HasSuffix(name, ".tmp") && !strings.HasSuffix(name, ".part") {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			filePath := filepath.Join(l.basePath, name)
			size := info.Size()
			if err := os.Remove(filePath); err != nil {
				logger.Warnf("Failed to remove temp file %s: %v", filePath, err)
				continue
			}
			totalFreed += size
			cleanedCount++
			logger.Infof("Cleaned up temp file: %s (%d bytes)", name, size)
		}
	}

	return totalFreed, cleanedCount, nil
}
