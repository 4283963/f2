package api

import (
	"f2-storage-gateway/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	storageService *service.StorageService
}

func NewHandler(storageService *service.StorageService) *Handler {
	return &Handler{storageService: storageService}
}

func SetupRouter(storageService *service.StorageService, reviewService *service.ReviewService) *gin.Engine {
	r := gin.Default()

	handler := NewHandler(storageService)
	chemicalHandler := NewChemicalHandler(reviewService)

	r.Static("/h5", "./web/h5")

	api := r.Group("/api/v1")
	{
		api.POST("/objects", handler.Upload)
		api.GET("/objects/:id", handler.Download)
		api.GET("/objects/:id/meta", handler.GetMetadata)
		api.GET("/objects", handler.List)
		api.DELETE("/objects/:id", handler.Delete)

		chemicalHandler.RegisterRoutes(api)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}

type UploadResponse struct {
	FileID string `json:"file_id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
}

func (h *Handler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get file: " + err.Error()})
		return
	}
	defer file.Close()

	filename := header.Filename
	size := header.Size
	contentType := header.Header.Get("Content-Type")

	meta, err := h.storageService.Upload(filename, file, size, contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, UploadResponse{
		FileID: meta.FileID,
		Name:   meta.Name,
		Size:   meta.Size,
	})
}

func (h *Handler) Download(c *gin.Context) {
	fileID := c.Param("id")

	reader, meta, err := h.storageService.Download(fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	defer reader.Close()

	c.Header("Content-Disposition", "attachment; filename=\""+meta.Name+"\"")
	c.Header("Content-Type", meta.ContentType)
	c.Header("Content-Length", strconv.FormatInt(meta.Size, 10))
	c.Header("X-Storage-Class", string(meta.StorageClass))

	c.DataFromReader(http.StatusOK, meta.Size, meta.ContentType, reader, nil)
}

func (h *Handler) GetMetadata(c *gin.Context) {
	fileID := c.Param("id")

	meta, err := h.storageService.GetFile(fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, meta)
}

type ListResponse struct {
	Total int64       `json:"total"`
	Items interface{} `json:"items"`
}

func (h *Handler) List(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	files, total, err := h.storageService.ListFiles(offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ListResponse{
		Total: total,
		Items: files,
	})
}

func (h *Handler) Delete(c *gin.Context) {
	fileID := c.Param("id")

	if err := h.storageService.DeleteFile(fileID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}
