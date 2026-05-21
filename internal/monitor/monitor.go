package monitor

import (
	"f2-storage-gateway/internal/config"
	"f2-storage-gateway/internal/repository"
	"f2-storage-gateway/internal/storage"
	"f2-storage-gateway/pkg/logger"
	"os"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"
)

type Monitor struct {
	fileRepo   *repository.FileRepository
	localStore *storage.LocalStorage
	cron       *cron.Cron
}

func NewMonitor(
	fileRepo *repository.FileRepository,
	localStore *storage.LocalStorage,
) *Monitor {
	return &Monitor{
		fileRepo:   fileRepo,
		localStore: localStore,
		cron:       cron.New(),
	}
}

func (m *Monitor) Start() {
	_, err := m.cron.AddFunc(config.App.Monitor.Cron, m.scanAndReport)
	if err != nil {
		logger.Errorf("Failed to schedule monitor task: %v", err)
		return
	}
	m.cron.Start()
	logger.Info("Monitor started with cron: ", config.App.Monitor.Cron)

	go m.scanAndReport()
}

func (m *Monitor) Stop() {
	m.cron.Stop()
}

func (m *Monitor) scanAndReport() {
	logger.Info("Starting disk scan and report...")

	usage, used, total, err := m.localStore.GetDiskUsage()
	if err != nil {
		logger.Errorf("Failed to get disk usage: %v", err)
		return
	}

	logger.Infof("Disk usage: %.2f%% (%d / %d bytes)", usage, used, total)

	files, err := m.localStore.ListFiles()
	if err != nil {
		logger.Errorf("Failed to list local files: %v", err)
		return
	}

	var totalSize int64
	staleCount := 0
	coldThreshold := time.Now().AddDate(0, 0, -config.App.Migrator.ColdAccessDays)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		fileInfo, err := file.Info()
		if err != nil {
			continue
		}
		totalSize += fileInfo.Size()

		atime := getATime(fileInfo)
		if atime.Before(coldThreshold) {
			staleCount++
		}
	}

	logger.Infof("Local files: %d, total size: %d bytes, stale files (>%d days): %d",
		len(files), totalSize, config.App.Migrator.ColdAccessDays, staleCount)

	logger.Info("Disk scan completed")
}

func getATime(info os.FileInfo) time.Time {
	stat := info.Sys()
	if stat != nil {
		if st, ok := stat.(*syscall.Stat_t); ok {
			return time.Unix(st.Atimespec.Unix())
		}
	}
	return info.ModTime()
}
