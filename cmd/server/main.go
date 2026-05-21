package main

import (
	"f2-storage-gateway/internal/api"
	"f2-storage-gateway/internal/config"
	"f2-storage-gateway/internal/migrator"
	"f2-storage-gateway/internal/monitor"
	"f2-storage-gateway/internal/repository"
	"f2-storage-gateway/internal/service"
	"f2-storage-gateway/internal/storage"
	"f2-storage-gateway/pkg/logger"
)

func main() {
	if err := config.Load(); err != nil {
		logger.Fatalf("Failed to load config: %v", err)
	}

	db, err := repository.NewDB()
	if err != nil {
		logger.Fatalf("Failed to connect database: %v", err)
	}

	if err := repository.AutoMigrate(db); err != nil {
		logger.Fatalf("Failed to migrate database: %v", err)
	}

	fileRepo := repository.NewFileRepository(db)
	userRepo := repository.NewUserRepository(db)
	chemicalRepo := repository.NewChemicalRepository(db)
	reviewRepo := repository.NewReviewRecordRepository(db)

	minioClient, err := storage.NewMinIOClient()
	if err != nil {
		logger.Fatalf("Failed to connect MinIO: %v", err)
	}

	if err := minioClient.EnsureBucket(); err != nil {
		logger.Fatalf("Failed to ensure MinIO bucket: %v", err)
	}

	localStorage := storage.NewLocalStorage()

	storageService := service.NewStorageService(fileRepo, localStorage, minioClient)
	reviewService := service.NewReviewService(userRepo, chemicalRepo, reviewRepo)

	monitorInstance := monitor.NewMonitor(fileRepo, localStorage)
	monitorInstance.Start()

	migratorInstance := migrator.NewMigrator(fileRepo, localStorage, minioClient)
	migratorInstance.Start()

	router := api.SetupRouter(storageService, reviewService)

	addr := config.App.Server.Host + ":" + config.App.Server.Port
	logger.Infof("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}
